package site

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testServer(t *testing.T, dev bool) *Server {
	t.Helper()
	s, err := New(Config{BaseURL: "https://memoriam.test", ClientID: "u", Key: []byte("k"), DataDir: t.TempDir(), Dev: dev, Contact: "c@example.invalid", Controller: "Test Controller"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return now }
	s.set([]Person{{Login: "gone", Name: "Ana Pérez", Photo: "https://cdn.test/a.jpg", Kickoff: "2024-10-07", Fell: "2026-03-01"}}, now)
	return s
}

func do(s *Server, method, path, cookie string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestPages(t *testing.T) {
	s := testServer(t, false)
	if w := do(s, "GET", "/", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `href="/auth/login"`) || strings.Contains(w.Body.String(), "gone") {
		t.Fatal("signed out: the landing, nobody listed", w.Code, w.Body.String())
	}
	in := sign(s.C.Key, "ana", now.Add(time.Hour))
	w := do(s, "GET", "/", in)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"login":"gone"`) || !strings.Contains(w.Body.String(), `"name":"Ana Pérez"`) || strings.Contains(w.Body.String(), "cdn.test") {
		t.Fatal("signed in: the list, without the CDN's URLs", w.Body.String())
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self'") || w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal("headers", w.Header())
	}
	if w := do(s, "GET", "/photo/gone", ""); w.Code != http.StatusUnauthorized {
		t.Fatal("photos only signed in", w.Code)
	}
	if w := do(s, "GET", "/photo/nobody", in); w.Code != 404 {
		t.Fatal("only the listed", w.Code)
	}
	if w := do(s, "GET", "/dev/login", ""); w.Code != 404 {
		t.Fatal("no dev sign-in outside dev", w.Code)
	}
	if w := do(s, "GET", "/auth/callback?code=x&state=y", ""); w.Code != 400 {
		t.Fatal("a callback without its state cookie", w.Code)
	}
	if w := do(s, "GET", "/static/favicon-32.png", ""); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatal("the favicon", w.Code)
	}
	if w := do(s, "GET", "/", ""); !strings.Contains(w.Body.String(), `<link rel="icon" href="/static/favicon-32.png?v=`+assetV+`" sizes="32x32" type="image/png">`) ||
		!strings.Contains(w.Body.String(), `/static/memoriam.css?v=`+assetV) || len(assetV) != 10 {
		t.Fatal("every page links it, versioned by content")
	}
	if w := do(s, "GET", "/static/memoriam.css?v="+assetV, ""); !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Fatal("a versioned file is kept", w.Header().Get("Cache-Control"))
	}
	if w := do(s, "GET", "/privacy", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "c@example.invalid") {
		t.Fatal("the privacy page names the contact", w.Code)
	}
	if w := do(s, "POST", "/logout", in); w.Code != 303 || !strings.Contains(w.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatal("sign out", w.Code, w.Header())
	}
}

func TestDevLogin(t *testing.T) {
	s := testServer(t, true)
	w := do(s, "GET", "/dev/login", "")
	if w.Code != 303 || !strings.Contains(w.Header().Get("Set-Cookie"), sessionCookie+"=dev|") {
		t.Fatal("dev signs in without 42", w.Code, w.Header())
	}
}

func TestLang(t *testing.T) {
	s := testServer(t, false)
	if w := do(s, "GET", "/", ""); !strings.Contains(w.Body.String(), `<html lang="es">`) || !strings.Contains(w.Body.String(), "Entrar con 42") {
		t.Fatal("Spanish by default")
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: langCookie, Value: "en"})
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if !strings.Contains(w.Body.String(), `<html lang="en">`) || !strings.Contains(w.Body.String(), "Sign in with 42") {
		t.Fatal("English by the switch's cookie", w.Body.String())
	}
	if w := do(s, "GET", "/lang/en", ""); w.Code != 303 || !strings.Contains(w.Header().Get("Set-Cookie"), langCookie+"=en") {
		t.Fatal("the switch", w.Code, w.Header())
	}
}

// Photos are read with the list, one at a time, once each: a stored photo or a recent failure is not asked again.
func TestPhotosDue(t *testing.T) {
	s := testServer(t, false)
	s.set([]Person{{Login: "a", Photo: "u"}, {Login: "b", Photo: "u"}, {Login: "c", Photo: "u"}, {Login: "d"}}, now)
	os.WriteFile(filepath.Join(s.C.DataDir, "photos", "a"), []byte("x"), 0o600)
	os.WriteFile(filepath.Join(s.C.DataDir, "photos", "b.none"), nil, 0o600)
	if got := s.photosDue(); len(got) != 1 || got[0].Login != "c" {
		t.Fatalf("only c: %+v", got)
	}
}

// The policy says who answers for the data, on what basis, for how long and where to complain, in both languages.
func TestPrivacyPage(t *testing.T) {
	s := testServer(t, false)
	for l, want := range map[string][]string{"es": {"responsable", "interés legítimo", "aepd.es", "Cloudflare"}, "en": {"controller", "legitimate interest", "aepd.es", "Cloudflare"}} {
		r := httptest.NewRequest("GET", "/privacy", nil)
		r.AddCookie(&http.Cookie{Name: langCookie, Value: l})
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		for _, x := range append(want, "Test Controller", "mailto:c@example.invalid") {
			if !strings.Contains(w.Body.String(), x) {
				t.Errorf("%s: %q missing", l, x)
			}
		}
		if strings.Contains(w.Body.String(), "%s") {
			t.Errorf("%s: a placeholder left", l)
		}
	}
}

// A photo is kept only while its owner is on the list.
func TestPhotosLeaveWithTheList(t *testing.T) {
	s := testServer(t, false)
	for _, n := range []string{"gone", "back", "back.none"} {
		os.WriteFile(s.photoPath(n), []byte("x"), 0o600)
	}
	s.dropPhotos()
	left, _ := os.ReadDir(filepath.Join(s.C.DataDir, "photos"))
	if len(left) != 1 || left[0].Name() != "gone" {
		t.Fatal("only the listed keep theirs", left)
	}
	s.set(nil, now)
	s.dropPhotos() // an empty list is a failed read, not everyone leaving
	if _, err := os.Stat(s.photoPath("gone")); err != nil {
		t.Fatal("an empty list dropped every photo")
	}
}

// Changing the language returns to the page it was asked from, and only to this site.
func TestLangStaysHere(t *testing.T) {
	s := testServer(t, false)
	for ref, want := range map[string]string{s.C.BaseURL + "/privacy": "/privacy", s.C.BaseURL + "//evil.test/x": "/evil.test/x", "https://evil.test/": "/", "": "/"} {
		r := httptest.NewRequest("GET", "/lang/en", nil)
		r.Header.Set("Referer", ref)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if got := w.Header().Get("Location"); got != want {
			t.Errorf("from %q to %q, not %q", ref, got, want)
		}
	}
}
