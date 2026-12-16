package site

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testServer(t *testing.T, dev bool) *Server {
	t.Helper()
	s, err := New(Config{BaseURL: "https://memoriam.test", ClientID: "u", Key: []byte("k"), DataDir: t.TempDir(), Dev: dev, Contact: "c@example.invalid"}, nil)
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
