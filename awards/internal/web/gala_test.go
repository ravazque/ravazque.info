package web

import (
	"testing"
	"time"

	"ravazque.info/awards/internal/store"
)

// The gala's slides: admins only; every category, released or not, presents its top three (by login, no rank) and
// then its podium, with the figures its release allows; the intro and the farewell around them.
func TestGala(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	e.signIn(t, "bob")
	e.signIn(t, "sam")
	boss, _ := e.signIn(t, "boss")
	e.db.SaveSection(&store.Section{TitleEN: "Section S"})
	c := &store.Category{SectionID: 1, TitleEN: "Worst C", DescEN: "Who else.", From: t0.Add(-24 * time.Hour), To: t0.Add(-time.Hour)}
	e.db.SaveCategory(c)
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Empty C", From: t0.Add(-24 * time.Hour), To: t0.Add(-time.Hour)})
	for voter, nominee := range map[string]string{"ana": "bob", "boss": "bob", "bob": "ana", "sam": "boss"} {
		if err := e.db.Vote(c.ID, voter, "student", nominee, t0.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if code, _ := get(t, ana, e.ts.URL+"/admin/gala"); code == 200 {
		t.Fatal("the gala is the admins'")
	}
	code, body := get(t, boss, e.ts.URL+"/admin/gala")
	if code != 200 || !contains(body, `class="slide intro`) || !contains(body, `class="slide bye`) || !contains(body, "Section S") {
		t.Fatal("intro, section, farewell", code, body)
	}
	if !contains(body, "Worst C") || !contains(body, "Who else.") || !contains(body, `class="slide noms`) || !contains(body, `class="slide podium`) {
		t.Fatal("the category's two slides", body)
	}
	if !contains(body, `<b class="login">bob</b>`) || !contains(body, "bob Name") || !contains(body, `class="step r1"`) || !contains(body, `class="step r2"`) {
		t.Fatal("the podium with logins and names", body)
	}
	if contains(body, "2 votes") || contains(body, "50.0 %") {
		t.Fatal("no figure the category's release doesn't allow", body)
	}
	if !contains(body, "Nobody voted in this category.") || contains(body, "<script>") {
		t.Fatal("an empty category; the script is a file (CSP)", body)
	}
	e.db.Release(c.ID, 0, true, store.Reveal{Votes: true, Pct: true}, t0)
	if _, body = get(t, boss, e.ts.URL+"/admin/gala"); !contains(body, "2 votes") || !contains(body, "50.0 %") {
		t.Fatal("the figures its release allows", body)
	}
}
