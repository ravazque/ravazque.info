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

// Only people who signed in (and so accepted the policy) can be added as nominees; no API lookup.
func TestAddNomineeSignedInOnly(t *testing.T) {
	e := setupDev(t)
	admin := e.client()
	_, body := get(t, admin, e.ts.URL+"/dev/login?as=dev-admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	add := func(login string) string {
		r, err := admin.PostForm(e.ts.URL+"/admin/categories/3/nominees", map[string][]string{"csrf": {csrf}, "login": {login}})
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.Request.URL.RawQuery
	}
	if q := add("nobody"); q != "msg=not_signed_in" {
		t.Fatal("a login that never signed in", q)
	}
	get(t, e.client(), e.ts.URL+"/dev/login?as=dev-staff")
	if q := add("dev-staff"); q != "msg=not_eligible" {
		t.Fatal("staff are never nominees", q)
	}
	if q := add("peer01"); q != "msg=saved" {
		t.Fatal("a peer who signed in", q)
	}
}

// In dev mode the voters are synthetic (their ids may be real people's): the check asks the 42 API nothing.
func TestDevCheckAsksNothing(t *testing.T) {
	e := setupDev(t)
	admin := e.client()
	_, body := get(t, admin, e.ts.URL+"/dev/login?as=dev-admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	before := e.srv.API.Requests()
	r, err := admin.PostForm(e.ts.URL+"/admin/check", map[string][]string{"csrf": {csrf}})
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.Request.URL.RawQuery != "msg=checked" || e.srv.API.Requests() != before {
		t.Fatal("dev check", r.Request.URL.RawQuery, e.srv.API.Requests()-before)
	}
	rows, _ := e.db.VoterStates(0)
	unchecked := 0
	for _, x := range rows {
		if x.Now == "" {
			unchecked += x.N
		}
	}
	if len(rows) == 0 || unchecked > 0 {
		t.Fatalf("every synthetic voter gets a state: %+v", rows)
	}
}
