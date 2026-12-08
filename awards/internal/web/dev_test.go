package web

import (
	"net/http"
	"testing"
)

func TestDevLogin(t *testing.T) {
	e := setup(t)
	c := new(http.Client)
	*c = *e.ts.Client()
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if r, _ := c.Get(e.ts.URL + "/dev/login?as=dev-admin"); r.StatusCode != 404 {
		t.Fatal("no dev sign-in outside dev mode", r.StatusCode)
	}

	e = setupDev(t)
	for _, as := range []string{"dev-admin", "dev-student", "dev-staff"} {
		cl := e.client()
		code, body := get(t, cl, e.ts.URL+"/dev/login?as="+as)
		if code != 200 || !contains(body, as) {
			t.Fatalf("%s: %d", as, code)
		}
	}
	if code, _ := get(t, e.client(), e.ts.URL+"/dev/login?as=peer01"); code != 404 {
		t.Fatal("only the three dev profiles", code)
	}
	admin := e.client()
	get(t, admin, e.ts.URL+"/dev/login?as=dev-admin")
	if code, body := get(t, admin, e.ts.URL+"/admin"); code != 200 || !contains(body, "Best evaluator") {
		t.Fatal("dev-admin sees the seeded admin page", code)
	}
	if code, body := get(t, admin, e.ts.URL+"/results"); code != 200 || !contains(body, "<progress") {
		t.Fatal("a released category with percentages is seeded", code)
	}
}
