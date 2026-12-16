package web

import (
	"net/http"
	"strings"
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
	if q := add("dev-staff"); q != "msg=saved" {
		t.Fatal("staff who signed in under the current policy can be nominees", q)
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

// Scenarios: the whole event rebuilt as production's (16 categories, the winner with name, login, votes and share) at
// one moment, with many, few, one, tied and no votes.
func TestDevScenarios(t *testing.T) {
	if p := setup(t); func() int { c, _ := get(t, p.client(), p.ts.URL+"/dev/scenario?name=mid"); return c }() != 404 {
		t.Fatal("dev only")
	}
	e := setupDev(t)
	st := e.client()
	get(t, st, e.ts.URL+"/dev/login?as=dev-student")
	if code, body := get(t, st, e.ts.URL+"/"); code != 200 || !contains(body, `href="/dev/scenario?name=results"`) {
		t.Fatal("the dev bar links the scenarios once signed in", code)
	}
	count := func(body, s string) int { return strings.Count(body, s) }
	for name, want := range map[string]string{"soon": `tag soon"`, "mid": `card live"`, "pending": `tag closed"`, "results": `tag closed"`} {
		if code, _ := get(t, st, e.ts.URL+"/dev/scenario?name="+name); code != 200 {
			t.Fatal(name, code)
		}
		_, body := get(t, st, e.ts.URL+"/vote")
		if n := count(body, `<li class="card`); n != 16 {
			t.Fatal(name, "16 categories", n)
		}
		if done := count(body, `tag done"`); name == "mid" && done != 6 {
			t.Fatal("dev-student voted in a third", done)
		}
		if goes := count(body, `<span class="go" aria-hidden="true">Vote`); name == "mid" && goes != 10 {
			t.Fatal("a card already voted (no changes) says See, not Vote", goes)
		}
		if name == "mid" && count(body, `card live voted"`) != 6 {
			t.Fatal("the cards voted in, framed", count(body, `card live voted"`))
		}
		if count(body, want)+count(body, `card live voted"`)*boolInt(name == "mid") != 16 {
			t.Fatal(name, "every category", want, count(body, want))
		}
		_, res := get(t, st, e.ts.URL+"/results?lang=en")
		if shown := count(res, `<ol class="ranking">`); name == "results" && shown < 10 || name != "results" && shown != 0 {
			t.Fatal(name, "rankings shown", shown)
		}
		if name == "results" {
			for _, s := range []string{"1 vote · 100.0 %", "Nobody voted in this category.", "1 vote in total.", "class=\"first\""} {
				if !contains(res, s) {
					t.Fatal("results lack", s)
				}
			}
			if contains(res, "1 votes") {
				t.Fatal("plural of one")
			}
		}
	}
	if code, _ := get(t, st, e.ts.URL+"/dev/scenario?name=nope"); code != 404 {
		t.Fatal("unknown scenario", code)
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
