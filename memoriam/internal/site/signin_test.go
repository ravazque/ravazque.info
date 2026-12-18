package site

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"ravazque.info/server/api42"
)

type noLimit struct{}

func (noLimit) Acquire(context.Context, int) (int, error) { return 0, nil }
func (noLimit) Record(http.Header, int)                   {}
func (noLimit) BudgetOK() bool                            { return true }

// with42 is a server whose 42 answers: a token per code, /v2/me by that code, the Cursus's rows and a photo.
func with42(t *testing.T, me map[string]map[string]any, rows *[]any) *Server {
	t.Helper()
	f := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			r.ParseForm()
			json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-" + r.PostForm.Get("code"), "expires_in": 7200})
		case "/v2/me":
			u := me[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer tok-")]
			if u == nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			json.NewEncoder(w).Encode(u)
		case "/v2/cursus/21/cursus_users":
			if r.URL.Query().Get("filter[campus_id]") != "22" {
				t.Errorf("only 42 Madrid is read: %s", r.URL)
			}
			if rows == nil || *rows == nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			json.NewEncoder(w).Encode(*rows)
		case "/cdn/small.png":
			w.Write([]byte("\x89PNG\r\n\x1a\n a png"))
		default:
			t.Errorf("unexpected 42 request %s", r.URL)
		}
	}))
	t.Cleanup(f.Close)
	s := testServer(t, false)
	s.API = api42.New([]api42.App{{UID: "u", Secret: "s"}}, s.C.BaseURL+"/auth/callback", noLimit{}, f.Client())
	s.API.Base, s.API.CDN = f.URL, f.URL+"/cdn/"
	return s
}

// student is a /v2/me answer: in 42 Madrid's Cursus, active, unless edit says otherwise.
func student(login string, edit func(u, cu map[string]any)) map[string]any {
	cu := map[string]any{"cursus_id": 21, "grade": "Learner", "begin_at": "2025-10-06T07:00:00.000Z", "end_at": nil, "cursus": map[string]any{"id": 21, "slug": "42cursus"}}
	u := map[string]any{"id": 900001, "login": login, "staff?": false, "alumni?": false, "active?": true,
		"campus_users": []any{map[string]any{"campus_id": 22, "is_primary": true}}, "cursus_users": []any{cu}}
	if edit != nil {
		edit(u, cu)
	}
	return u
}

// Who gets in: ravazque.info's rule, decided by 42's answer about the one signing in, and only with their own state cookie.
func TestSignIn(t *testing.T) {
	s := with42(t, map[string]map[string]any{
		"ok":     student("peer01", nil),
		"alumni": student("peer02", func(u, cu map[string]any) { u["alumni?"] = true }),
		"campus": student("peer03", func(u, cu map[string]any) {
			u["campus_users"] = []any{map[string]any{"campus_id": 1, "is_primary": true}}
		}),
		"staff":     student("peer04", func(u, cu map[string]any) { u["staff?"] = true }),
		"blackhole": student("peer05", func(u, cu map[string]any) { u["active?"], cu["end_at"] = false, "2026-03-01T10:00:00.000Z" }),
		"piscine": student("peer06", func(u, cu map[string]any) {
			cu["cursus_id"] = 9
			cu["cursus"] = map[string]any{"id": 9, "slug": "c-piscine"}
		}),
	}, nil)

	w := do(s, "GET", "/auth/login", "")
	to := w.Header().Get("Location")
	if !strings.HasPrefix(to, s.API.Base+"/oauth/authorize?") || !strings.Contains(to, "scope=public") || !strings.Contains(to, "client_id=u") {
		t.Fatal("the sign-in goes to 42 with the public scope", to)
	}
	var state string
	for _, c := range w.Result().Cookies() {
		if c.Name == stateCookie && c.HttpOnly && c.Secure {
			state = c.Value
		}
	}
	if state == "" || !strings.Contains(to, "state="+state) {
		t.Fatal("the state goes in the address and in a closed cookie")
	}

	back := func(code, cookie string) (*httptest.ResponseRecorder, string) {
		r := httptest.NewRequest("GET", "/auth/callback?code="+code+"&state="+state, nil)
		r.AddCookie(&http.Cookie{Name: stateCookie, Value: cookie})
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		for _, c := range w.Result().Cookies() {
			if c.Name == sessionCookie {
				return w, c.Value
			}
		}
		return w, ""
	}
	if w, in := back("ok", "another"); w.Code != http.StatusBadRequest || in != "" {
		t.Fatal("another browser's state", w.Code)
	}
	for code, login := range map[string]string{"ok": "peer01", "alumni": "peer02"} {
		w, in := back(code, state)
		if l, ok := verify(s.C.Key, in, now); w.Header().Get("Location") != "/" || !ok || l != login {
			t.Errorf("%s gets in as themself: %q to %s", code, l, w.Header().Get("Location"))
		}
		if _, ok := verify(s.C.Key, in, now.Add(sessionTTL+time.Minute)); ok {
			t.Errorf("%s: the session ends after seven days", code)
		}
	}
	for code, where := range map[string]string{"campus": "/?e=refused", "staff": "/?e=refused", "blackhole": "/?e=refused", "piscine": "/?e=refused", "nobody": "/?e=signin"} {
		if w, in := back(code, state); w.Header().Get("Location") != where || in != "" {
			t.Errorf("%s must stay out: to %s, session %t", code, w.Header().Get("Location"), in != "")
		}
	}
}

// The daily read: who fell is kept on disk for the next start, whoever asked out is dropped even from the saved list,
// and a failed read leaves the last one in place.
func TestRefreshKeepsTheList(t *testing.T) {
	rows := []any{row("gone", nil), row("quiet", nil), row("here", func(cu, u map[string]any) { cu["end_at"], u["active?"] = nil, true })}
	s := with42(t, nil, &rows)
	logins := func(s *Server) (out []string) {
		for _, p := range s.list {
			out = append(out, p.Login)
		}
		slices.Sort(out)
		return
	}
	if err := s.Refresh(context.Background()); err != nil || !slices.Equal(logins(s), []string{"gone", "quiet"}) {
		t.Fatal("who fell in the black hole", err, logins(s))
	}
	if st, err := os.Stat(s.file()); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatal("the list on disk is private", err)
	}

	c := s.C
	c.OptOut = map[string]bool{"quiet": true}
	again, err := New(c, nil)
	if err != nil || !slices.Equal(logins(again), []string{"gone"}) || again.by["gone"].Photo == "" {
		t.Fatal("after a restart: the same list with its photos, without whoever asked out", err, logins(again))
	}

	rows = nil // 42 answers with an error
	if err := s.Refresh(context.Background()); err == nil || len(s.list) != 2 {
		t.Fatal("a failed read keeps the last list", err, logins(s))
	}
}

// A photo is read once from 42's CDN, kept, and asked again only a day after a failure.
func TestPhotoIsReadOnce(t *testing.T) {
	s := with42(t, nil, nil)
	s.set([]Person{{Login: "gone", Photo: s.API.CDN + "small.png"}, {Login: "away", Photo: "https://elsewhere.test/x.png"}}, now)
	s.now = time.Now
	in := sign(s.C.Key, "ana", time.Now().Add(time.Hour))
	if w := do(s, "GET", "/photo/gone", in); w.Code != 200 || !strings.HasPrefix(w.Body.String(), "\x89PNG") {
		t.Fatal("the photo", w.Code)
	}
	s.API = nil // from disk from now on
	if w := do(s, "GET", "/photo/gone", in); w.Code != 200 {
		t.Fatal("the kept photo", w.Code)
	}
	s.API = with42(t, nil, nil).API
	if w := do(s, "GET", "/photo/away", in); w.Code != 404 || s.photoDue(s.by["away"]) {
		t.Fatal("outside 42's CDN: never asked, and not again today", w.Code)
	}
}
