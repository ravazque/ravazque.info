package web

import (
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ravazque.info/server/api42"

	"ravazque.info/awards/internal/store"
)

var t0 = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

// fake42 answers the token exchange, /v2/me (the user named by the code), the voters' cursus_users, a user by login
// with a photo, and the photo on its CDN (/cdn/).
func fake42(t *testing.T, me map[string]map[string]any) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			r.ParseForm()
			json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-" + r.PostForm.Get("code"), "expires_in": 7200})
		case "/v2/me":
			u := me[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer tok-")]
			if u == nil {
				w.WriteHeader(401)
				return
			}
			json.NewEncoder(w).Encode(u)
		case "/cdn/small/ana.jpg":
			w.Write([]byte("\xff\xd8\xff\xe0 a jpeg"))
		case "/v2/users/ana", "/v2/users/bob":
			l := strings.TrimPrefix(r.URL.Path, "/v2/users/")
			img := map[string]any{"link": nil, "versions": map[string]any{"small": nil}}
			if l == "ana" {
				img = map[string]any{"link": "http://" + r.Host + "/cdn/ana.jpg", "versions": map[string]any{"small": "http://" + r.Host + "/cdn/small/ana.jpg"}}
			}
			json.NewEncoder(w).Encode(map[string]any{"login": l, "displayname": l + " Name", "image": img})
		case "/v2/campus/22/users": // filter[staff?]=true: staff only, active or not
			old := maps.Clone(me["old"]) // a former staff member's photo, on the CDN
			old["image"] = map[string]any{"link": "http://" + r.Host + "/cdn/ana.jpg", "versions": map[string]any{"small": "http://" + r.Host + "/cdn/small/ana.jpg"}}
			json.NewEncoder(w).Encode([]any{me["sam"], old})
		case "/v2/cursus/21/cursus_users":
			// every voter asked for is now blackholed: the Cursus ended and the account closed
			var out []any
			for _, id := range strings.Split(r.URL.Query().Get("filter[user_id]"), ",") {
				for _, u := range me {
					if fmtID(u["id"]) == id {
						out = append(out, map[string]any{"cursus_id": 21, "begin_at": "2024-10-01T08:00:00.000Z", "end_at": "2026-12-01T00:00:00.000Z",
							"grade": "Learner", "user": map[string]any{"id": u["id"], "login": u["login"], "staff?": false, "alumni?": false, "active?": false}})
					}
				}
			}
			json.NewEncoder(w).Encode(out)
		default:
			if u := me[strings.TrimPrefix(r.URL.Path, "/v2/users/")]; u != nil && strings.HasPrefix(r.URL.Path, "/v2/users/") {
				json.NewEncoder(w).Encode(u) // a user read with the app's token (a staff invitation)
				return
			}
			if strings.HasPrefix(r.URL.Path, "/v2/users/") {
				w.WriteHeader(404) // no such login
				return
			}
			t.Errorf("unexpected 42 request %s", r.URL)
			w.WriteHeader(404)
		}
	}))
}

func fmtID(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func person(id int, login string, staff bool, campus int) map[string]any {
	return map[string]any{"id": id, "login": login, "displayname": login + " Name", "staff?": staff, "alumni?": false, "active?": true,
		"email":        "x@example.invalid",
		"campus_users": []any{map[string]any{"campus_id": campus, "is_primary": true}},
		"cursus_users": []any{map[string]any{"cursus_id": 21, "grade": "Learner", "begin_at": "2024-10-01T08:00:00.000Z", "end_at": nil}}}
}

func inactive(u map[string]any) map[string]any { u["active?"] = false; return u }

type env struct {
	srv   *Server
	ts    *httptest.Server
	db    *store.Store
	clock *atomic.Int64 // the server's now, in Unix nanoseconds: tests move it between requests
}

func setup(t *testing.T) *env { return setupWith(t, false) }

func setupDev(t *testing.T) *env { return setupWith(t, true) }

func (e *env) client() *http.Client {
	jar, _ := cookiejar.New(nil)
	c := new(http.Client)
	*c = *e.ts.Client()
	c.Jar = jar
	return c
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }

func setupWith(t *testing.T, dev bool) *env {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	api42srv := fake42(t, map[string]map[string]any{
		"ana": person(900001, "ana", false, 22), "bob": person(900002, "bob", false, 22), "sam": person(900003, "sam", true, 22),
		"far": person(900004, "far", false, 1), "boss": person(900005, "boss", false, 22), "old": inactive(person(900006, "old", true, 22)),
	})
	t.Cleanup(api42srv.Close)
	api := api42.New([]api42.App{{UID: "u", Secret: "s"}}, "https://awards.test/auth/callback", testLimiter{}, nil)
	api.Base, api.CDN = api42srv.URL, api42srv.URL+"/cdn/"
	srv, err := New(Config{Name: "Los X", BaseURL: "https://awards.test", ClientID: "u", Admins: map[string]bool{"boss": true},
		ControllerName: "C", ContactEmail: "c@example.invalid", RetentionDays: 30, Dev: dev}, db, api)
	if err != nil {
		t.Fatal(err)
	}
	clock := new(atomic.Int64)
	clock.Store(t0.UnixNano())
	if dev {
		clock.Store(time.Now().UnixNano()) // New seeded the dev data on the real clock
	}
	srv.now = func() time.Time { return time.Unix(0, clock.Load()).UTC() }
	ts := httptest.NewTLSServer(srv)
	t.Cleanup(ts.Close)
	ts.Client().Transport = english{ts.Client().Transport}
	return &env{srv, ts, db, clock}
}

// english: the tests read the English texts; the site defaults to Spanish, so every request without the switch's
// cookie carries lang=en.
type english struct{ http.RoundTripper }

func (e english) RoundTrip(r *http.Request) (*http.Response, error) {
	if _, err := r.Cookie(langCookie); err != nil {
		r = r.Clone(r.Context())
		r.AddCookie(&http.Cookie{Name: langCookie, Value: "en"})
	}
	return e.RoundTripper.RoundTrip(r)
}

// client signs in as login through the real login and callback handlers; it returns the client and the last response URL.
func (e *env) signIn(t *testing.T, login string) (*http.Client, string) {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := new(http.Client)
	*c = *e.ts.Client() // ts.Client() is one shared client: each person needs their own jar
	c.Jar = jar
	c.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if !strings.HasPrefix(r.URL.String(), e.ts.URL) {
			return http.ErrUseLastResponse // the 42 authorise page: stop there
		}
		return nil
	}
	r, err := c.Get(e.ts.URL + "/auth/login?accept=1")
	if err != nil {
		t.Fatal(err)
	}
	loc, _ := url.Parse(r.Header.Get("Location"))
	state := loc.Query().Get("state")
	if state == "" || loc.Query().Get("redirect_uri") != "https://awards.test/auth/callback" {
		t.Fatalf("authorize redirect %s", loc)
	}
	r, err = c.Get(e.ts.URL + "/auth/callback?code=" + login + "&state=" + state)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	return c, r.Request.URL.Path + "?" + r.Request.URL.RawQuery
}

type testLimiter struct{}

func (testLimiter) Acquire(ctx context.Context, app int) (int, error) { return max(app, 0), nil }
func (testLimiter) Record(http.Header, int)                           {}
func (testLimiter) BudgetOK() bool                                    { return true }

func TestSignIn(t *testing.T) {
	e := setup(t)
	if _, at := e.signIn(t, "ana"); !strings.HasPrefix(at, "/?error=soon") {
		t.Fatalf("site not open yet: %s", at)
	}
	if _, err := e.db.User("ana"); err == nil {
		t.Fatal("nothing is stored while no opening date is set")
	}
	if _, at := e.signIn(t, "boss"); at != "/vote?" {
		t.Fatalf("admins sign in before opening: %s", at)
	}
	// an opening date set: students sign in (and are nominees) before it comes (owner, 2026-12-12)
	e.db.SetSetting("open_at", t0.Add(time.Hour).Format(time.RFC3339))
	if _, at := e.signIn(t, "ana"); at != "/vote?" {
		t.Fatalf("student before the opening: %s", at)
	}
	if _, err := e.db.User("ana"); err != nil {
		t.Fatal("a student who signs in before the opening is kept", err)
	}
	e.db.SetSetting("open_at", t0.Add(-time.Hour).Format(time.RFC3339))
	if _, at := e.signIn(t, "far"); at != "/refused?reason=campus" {
		t.Fatalf("other campus: %s", at)
	}
	if _, at := e.signIn(t, "ana"); at != "/vote?" {
		t.Fatalf("student: %s", at)
	}
	u, err := e.db.User("ana")
	if err != nil || u.Kind != "student" || u.ConsentVersion != PolicyVersion {
		t.Fatalf("user row %+v %v", u, err)
	}
	// no consent box, no sign-in
	c := new(http.Client)
	*c = *e.ts.Client()
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	r, _ := c.Get(e.ts.URL + "/auth/login")
	if r.Header.Get("Location") != "/?error=consent" {
		t.Fatal("login without accept", r.Header.Get("Location"))
	}
	// a forged state
	r, _ = c.Get(e.ts.URL + "/auth/callback?code=ana&state=x")
	if r.StatusCode != 400 {
		t.Fatal("forged state", r.StatusCode)
	}
}

var csrfField = regexp.MustCompile(`name="csrf" value="([^"]+)"`)

func get(t *testing.T, c *http.Client, u string) (int, string) {
	t.Helper()
	r, err := c.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := r.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return r.StatusCode, b.String()
}

func TestVoteFlow(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-time.Hour).Format(time.RFC3339))
	sec := &store.Section{TitleEN: "Main", TitleES: "Principal"}
	e.db.SaveSection(sec)
	cat := &store.Category{SectionID: sec.ID, TitleEN: "Best peer", TitleES: "Mejor compañero", DescEN: "Kind.", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)}
	e.db.SaveCategory(cat)
	e.signIn(t, "bob") // bob joins the pool
	ana, _ := e.signIn(t, "ana")
	sam, _ := e.signIn(t, "sam")

	code, body := get(t, ana, e.ts.URL+"/vote/1")
	if code != 200 || !strings.Contains(body, `value="bob"`) || strings.Contains(body, `value="ana"`) || !strings.Contains(body, `value="sam"`) {
		t.Fatalf("picker: bob and sam (staff too), not herself: %d", code)
	}
	csrf := csrfField.FindStringSubmatch(body)[1]
	post := func(c *http.Client, path string, v url.Values) *http.Response {
		r, err := c.PostForm(e.ts.URL+path, v)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r
	}
	if r := post(ana, "/vote/1", url.Values{"nominee": {"bob"}}); r.StatusCode != 403 {
		t.Fatal("no CSRF token", r.StatusCode)
	}
	if r := post(ana, "/vote/1", url.Values{"nominee": {"bob"}, "csrf": {csrf}}); r.Request.URL.Path != "/vote" || r.Request.URL.RawQuery != "ok=1" {
		t.Fatal("a vote leaves the category for the list", r.Request.URL)
	}
	if _, body := get(t, ana, e.ts.URL+"/vote?ok=1"); !strings.Contains(body, `<p class="note ok flash" role="status">Your vote is saved.</p>`) {
		t.Fatal("the list says the vote is saved")
	} else if !strings.Contains(body, `<summary><span class="m-more">&#43; More</span><span class="m-less">− Less</span></summary>`) {
		t.Fatal("the description's button reads Less while open", body)
	}
	if r := post(ana, "/vote/1", url.Values{"nominee": {"bob"}, "csrf": {csrf}}); r.Request.URL.RawQuery != "err=locked" {
		t.Fatal("second vote", r.Request.URL)
	}
	_, body = get(t, sam, e.ts.URL+"/vote/1")
	samCSRF := csrfField.FindStringSubmatch(body)[1]
	if r := post(sam, "/vote/1", url.Values{"nominee": {"bob"}, "csrf": {samCSRF}}); r.Request.URL.Path != "/vote" {
		t.Fatal("staff vote too", r.StatusCode, r.Request.URL)
	}
	// results hidden until released; admin pages hidden from non-admins
	if _, body := get(t, ana, e.ts.URL+"/results"); strings.Contains(body, "bob Name") {
		t.Fatal("results before release")
	}
	if code, _ := get(t, ana, e.ts.URL+"/admin"); code != 404 {
		t.Fatal("admin for a student", code)
	}
	// the admin cannot release while voting is open; once it closes, the ranking goes out
	boss, _ := e.signIn(t, "boss")
	code, body = get(t, boss, e.ts.URL+"/admin")
	if code != 200 {
		t.Fatal("admin page", code)
	}
	bc := csrfField.FindStringSubmatch(body)[1]
	if r := post(boss, "/admin/categories/1/release", url.Values{"csrf": {bc}, "released": {"1"}}); r.Request.URL.RawQuery != "msg=not_closed" {
		t.Fatal("release while open", r.Request.URL)
	}
	if got, _ := e.db.Category(cat.ID); got.Released {
		t.Fatal("released while open")
	}
	e.clock.Store(t0.Add(2 * time.Hour).UnixNano())
	if r := post(boss, "/admin/categories/1/release", url.Values{"csrf": {bc}, "released": {"1"}, "names": {"1"}}); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("release once closed", r.Request.URL)
	}
	if _, body := get(t, ana, e.ts.URL+"/results"); !strings.Contains(body, "bob Name") || strings.Contains(body, "%") && strings.Contains(body, "<progress") {
		t.Fatal("released ranking without percentages")
	}
	// reopened by moving its dates: the released results hide again until it closes
	cat.To = t0.Add(3 * time.Hour)
	e.db.SaveCategory(cat)
	if _, body := get(t, ana, e.ts.URL+"/results"); strings.Contains(body, "bob Name") {
		t.Fatal("results shown while voting reopened")
	}
	// the admin's check: ana voted, and the fake 42 says she is in the black hole now
	if r := post(boss, "/admin/check", url.Values{"csrf": {bc}}); r.Request.URL.RawQuery != "msg=checked" {
		t.Fatal("check", r.Request.URL)
	}
	rows, _ := e.db.VoterStates(0)
	if len(rows) != 2 || rows[1].Then != "student" || rows[1].Now != "blackholed" || rows[0].Then != "staff" { // sam votes too
		t.Fatalf("states %+v", rows)
	}
	// every admin page renders
	for _, p := range []string{"/admin", "/admin/categories/1", "/admin/export.csv", "/me", "/vote", "/results", "/privacy", "/"} {
		if code, _ := get(t, boss, e.ts.URL+p); code != 200 {
			t.Errorf("%s: %d", p, code)
		}
	}
}

// Every text key a template names exists (the loader already checks en and es hold the same keys).
func TestTemplateKeys(t *testing.T) {
	texts, err := loadTexts()
	if err != nil {
		t.Fatal(err)
	}
	key := regexp.MustCompile(`\.T "([a-z0-9_.]+)"`)
	names, _ := fs.Glob(files, "templates/*.html")
	for _, n := range names {
		b, _ := files.ReadFile(n)
		for _, m := range key.FindAllStringSubmatch(string(b), -1) {
			if _, ok := texts["en"][m[1]]; !ok {
				t.Errorf("%s: missing text %q", n, m[1])
			}
		}
	}
	// keys built at run time
	for _, k := range []string{"phase.soon", "phase.open", "phase.closed", "kind.student", "kind.transcender", "kind.alumni",
		"kind.blackholed", "kind.frozen", "kind.staff", "kind.unknown", "kind.", "landing.err.consent", "landing.err.signin",
		"landing.err.soon", "refused.campus.title", "refused.piscine.body", "refused.other.title", "err.internal.body",
		"err.notfound.title", "cat.err.closed", "cat.err.self", "cat.err.locked", "cat.err.nominee", "link.github", "link.linkedin", "link.instagram", "link.x", "link.42", "link.web"} {
		if _, ok := texts["en"][k]; !ok {
			t.Errorf("missing text %q", k)
		}
	}
	for _, k := range []string{"saved", "deleted", "checked", "bad_date", "no_title", "bad_section", "bad_login", "not_signed_in", "not_eligible", "check_failed", "no_name", "bad_url", "bad_role", "bad_image", "scheduled", "scheduled_held"} {
		if _, ok := texts["en"]["adm.msg."+k]; !ok {
			t.Errorf("missing text adm.msg.%s", k)
		}
	}
}

func TestPageHelpers(t *testing.T) {
	en, es := page{L: "en", Path: "/vote/3"}, page{L: "es"}
	if en.Pct(1, 3) != "33.3" || es.Pct(1, 3) != "33,3" || es.Pct(0, 0) != "0" {
		t.Fatal(en.Pct(1, 3), es.Pct(1, 3), es.Pct(0, 0))
	}
	if !en.Under("/vote") || en.Under("/vo") || (page{Path: "/voters"}).Under("/vote") || !(page{Path: "/admin"}).Under("/admin") {
		t.Fatal("Under")
	}
}

func TestNotFoundPage(t *testing.T) {
	e := setup(t)
	code, body := get(t, e.client(), e.ts.URL+"/nope")
	if code != 404 || !strings.Contains(body, "Not found") || !strings.Contains(body, "/static/site.css") {
		t.Fatal("unknown paths get the site's own 404 page", code)
	}
}

func TestHSTS(t *testing.T) {
	e := setup(t)
	r, err := e.client().Get(e.ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.Header.Get("Strict-Transport-Security") != "max-age=31536000" {
		t.Fatal("an https site keeps browsers on https", r.Header.Get("Strict-Transport-Security"))
	}
}

func TestFormActionAllowsOAuth(t *testing.T) {
	e := setup(t)
	r, err := e.client().Get(e.ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	// browsers apply form-action to the redirect after the sign-in form: /auth/login → 42's authorise page
	if !strings.Contains(r.Header.Get("Content-Security-Policy"), "form-action 'self' https://*.42.fr") {
		t.Fatal("the sign-in form's redirect to 42 must be allowed", r.Header.Get("Content-Security-Policy"))
	}
}

// Everyone's photo is kept, staff's too, from the full-size link when 42 sends no small version.
func TestTakePhotoEveryone(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-time.Hour).Format(time.RFC3339))
	e.signIn(t, "sam") // staff
	me := map[string]any{"image": map[string]any{"link": e.srv.API.CDN + "small/ana.jpg", "versions": map[string]any{"small": nil}}}
	e.srv.takePhoto(me, "sam", t0)
	for i := 0; e.db.ImageAt(store.UserPhoto("sam")) == 0; i++ {
		if i > 200 {
			t.Fatal("no photo for staff")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A category that has not opened yet already shows who could be voted for, without letting anyone vote.
func TestSoonCategoryShowsNominees(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-time.Hour).Format(time.RFC3339))
	sec := &store.Section{TitleEN: "Main", TitleES: "Principal"}
	e.db.SaveSection(sec)
	e.db.SaveCategory(&store.Category{SectionID: sec.ID, TitleEN: "Later", TitleES: "Luego", From: t0.Add(time.Hour), To: t0.Add(2 * time.Hour)})
	e.signIn(t, "bob")
	ana, _ := e.signIn(t, "ana")
	_, body := get(t, ana, e.ts.URL+"/vote/1")
	if !contains(body, `value="bob"`) || !contains(body, "disabled>") || contains(body, `class="vote-bar"`) {
		t.Fatal("soon: the nominees, disabled, no vote bar", body)
	}
}
