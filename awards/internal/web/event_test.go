package web

import (
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"ravazque.info/awards/internal/store"
)

func postForm(t *testing.T, c *http.Client, u string, v url.Values) *http.Response {
	t.Helper()
	r, err := c.PostForm(u, v)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	return r
}

func TestEventSettingsAndAnnounce(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	r := postForm(t, boss, e.ts.URL+"/admin/settings", url.Values{"csrf": {csrf}, "name_en": {"The Gala"}, "name_es": {"La Gala"},
		"announce_en": {"Soon <b>here</b>"}, "announce_es": {"Pronto"}, "open_at": {"2026-12-10T13:00"}, "close_at": {"2026-12-20T20:00"}, "has": {"notice"}, "notice": {"1"}})
	if r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("settings", r.Request.URL)
	}
	if r := postForm(t, boss, e.ts.URL+"/admin/settings", url.Values{"csrf": {csrf}, "open_at": {"2026-12-20T13:00"}, "close_at": {"2026-12-10T13:00"}}); r.Request.URL.RawQuery != "msg=bad_date" {
		t.Fatal("close before open", r.Request.URL)
	}
	_, body = get(t, e.client(), e.ts.URL+"/")
	if !contains(body, "The Gala") || !contains(body, "Soon &lt;b&gt;here&lt;/b&gt;") || !contains(body, `data-countdown="2026-12-10T12:00:00Z"`) {
		t.Fatalf("landing: name, escaped announcement, countdown to open_at (UTC):\n%s", body)
	}
	code, body := get(t, e.client(), e.ts.URL+"/announce.json")
	var a map[string]any
	if code != 200 || json.Unmarshal([]byte(body), &a) != nil {
		t.Fatal("announce.json", code, body)
	}
	if a["name_es"] != "La Gala" || a["open_at"] != "2026-12-10T12:00:00Z" || a["close_at"] != "2026-12-20T19:00:00Z" ||
		a["notice"] != true || a["url"] != "https://awards.test" {
		t.Fatalf("announce %v", a)
	}
	// no close_at: the latest end of voting
	e.db.SetSetting("close_at", "")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "C", From: t0, To: t0.Add(72 * time.Hour)})
	_, body = get(t, e.client(), e.ts.URL+"/announce.json")
	if !strings.Contains(body, `"close_at":"2026-12-11T12:00:00Z"`) {
		t.Fatal("close_at defaults to the last vote_to", body)
	}
}

func TestCollaborators(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	add := url.Values{"csrf": {csrf}, "name": {"Ana Pérez"}, "login": {"ana"}, "role_en": {"Design"}, "role_es": {"Diseño"},
		"links": {"https://github.com/ana\r\n\r\nhttps://example.invalid/ana "}, "position": {"1"}}
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators", add); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("add", r.Request.URL)
	}
	bad := url.Values{"csrf": {csrf}, "name": {"X"}, "links": {"https://ok.invalid\njavascript:alert(1)"}}
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators", bad); r.Request.URL.RawQuery != "msg=bad_url" {
		t.Fatal("bad url", r.Request.URL)
	}
	_, body = get(t, e.client(), e.ts.URL+"/")
	if !contains(body, "Ana Pérez") || !contains(body, "Design") || !contains(body, `href="https://github.com/ana"`) ||
		!contains(body, `href="https://example.invalid/ana"`) || !contains(body, `href="https://profile.intra.42.fr/users/ana"`) ||
		!contains(body, `src="/media/collab/1?v=`) {
		t.Fatal("credits on the landing: name, role, links, the 42 profile and the photo", body)
	}
	code, img := get(t, e.client(), e.ts.URL+"/media/collab/1")
	if code != 200 || !strings.HasPrefix(img, "\xff\xd8") {
		t.Fatal("photo served", code)
	}
	// a login only: the name comes from 42; no photo on the profile, a figure
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators", url.Values{"csrf": {csrf}, "login": {"bob"}}); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("login only", r.Request.URL)
	}
	if list, _ := e.db.Collaborators(); len(list) != 2 || list[0].Name != "bob Name" || list[0].PhotoAt != 0 {
		t.Fatalf("bob: %+v", list)
	}
	postForm(t, boss, e.ts.URL+"/admin/collaborators/2/delete", url.Values{"csrf": {csrf}})
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators/99", url.Values{"csrf": {csrf}, "login": {"ana"}}); r.StatusCode != 404 || e.db.ImageAt(store.CollabPhoto(99)) != 0 {
		t.Fatal("an unknown collaborator: 404 and no photo", r.StatusCode)
	}
	e.db.SetSetting("hide_credits", "1")
	if code, _ := get(t, e.client(), e.ts.URL+"/media/collab/1"); code != 404 {
		t.Fatal("credits hidden: photos too", code)
	}
	e.db.SetSetting("hide_credits", "")
	// a credit opens nothing
	e.db.SetSetting("open_at", t0.Add(-time.Hour).Format(time.RFC3339))
	ana, at := e.signIn(t, "ana")
	if at != "/vote?" {
		t.Fatal("signed in", at)
	}
	if code, _ := get(t, ana, e.ts.URL+"/admin"); code != 404 {
		t.Fatal("a collaborator is not an admin", code)
	}
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators/1/delete", url.Values{"csrf": {csrf}}); r.Request.URL.RawQuery != "msg=deleted" {
		t.Fatal("delete", r.Request.URL)
	}
	if list, _ := e.db.Collaborators(); len(list) != 0 {
		t.Fatal("deleted", list)
	}
}

// The owner (AWARDS_ADMINS) hands out roles: admin runs everything but this list, co_admin everything but the event's
// settings, the collaborators and this list. Read at every request.
func TestAdminRoles(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	set := func(login, role string) string {
		r := postForm(t, boss, e.ts.URL+"/admin/admins", url.Values{"csrf": {csrf}, "login": {login}, "role": {role}})
		return r.Request.URL.RawQuery
	}
	if q := set("ana", "co_admin"); q != "msg=saved" {
		t.Fatal("co_admin", q)
	}
	if q := set("bob", "admin"); q != "msg=saved" {
		t.Fatal("admin", q)
	}
	if q := set("far", "god"); q != "msg=bad_role" {
		t.Fatal("bad role", q)
	}
	if q := set("No Login", "admin"); q != "msg=bad_login" {
		t.Fatal("bad login", q)
	}
	ana, at := e.signIn(t, "ana")
	if at != "/vote?" {
		t.Fatal("co-admin signs in before opening", at)
	}
	code, body := get(t, ana, e.ts.URL+"/admin")
	if code != 200 || contains(body, `action="/admin/settings"`) || contains(body, `action="/admin/collaborators"`) || contains(body, `action="/admin/admins"`) {
		t.Fatal("co-admin panel without owner forms", code)
	}
	ac := csrfField.FindStringSubmatch(body)[1]
	if r := postForm(t, ana, e.ts.URL+"/admin/sections", url.Values{"csrf": {ac}, "title_en": {"S"}}); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("co-admin edits sections", r.Request.URL)
	}
	for _, p := range []string{"/admin/settings", "/admin/collaborators", "/admin/admins"} {
		if r := postForm(t, ana, e.ts.URL+p, url.Values{"csrf": {ac}, "name": {"Z"}, "login": {"ana"}, "role": {"admin"}}); r.StatusCode != 404 {
			t.Fatal("co-admin", p, r.StatusCode)
		}
	}
	bob, _ := e.signIn(t, "bob")
	code, body = get(t, bob, e.ts.URL+"/admin")
	if code != 200 || !contains(body, `action="/admin/settings"`) || contains(body, `action="/admin/admins"`) {
		t.Fatal("admin panel: settings, no admins list", code)
	}
	bc := csrfField.FindStringSubmatch(body)[1]
	if r := postForm(t, bob, e.ts.URL+"/admin/settings", url.Values{"csrf": {bc}, "name_en": {"Gala"}}); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("admin saves settings", r.Request.URL)
	}
	if r := postForm(t, bob, e.ts.URL+"/admin/admins", url.Values{"csrf": {bc}, "login": {"far"}, "role": {"admin"}}); r.StatusCode != 404 {
		t.Fatal("admin hands out roles", r.StatusCode)
	}
	// removed: gone at the next request
	if r := postForm(t, boss, e.ts.URL+"/admin/admins", url.Values{"csrf": {csrf}, "login": {"ana"}, "remove": {"1"}}); r.Request.URL.RawQuery != "msg=deleted" {
		t.Fatal("remove", r.Request.URL)
	}
	if code, _ := get(t, ana, e.ts.URL+"/admin"); code != 404 {
		t.Fatal("role removed", code)
	}
}

// The ticker: one phrase a line in each language, under the band on every page; none without phrases.
func TestTicker(t *testing.T) {
	e := setup(t)
	if _, body := get(t, e.client(), e.ts.URL+"/"); contains(body, `class="ticker"`) {
		t.Fatal("no phrases, no ticker")
	}
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	r := postForm(t, boss, e.ts.URL+"/admin/settings", url.Values{"csrf": {csrf}, "ticker_en": {"One\r\n\r\n  Two <b>  \n"}, "ticker_es": {"Uno"}})
	if r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("settings", r.Request.URL)
	}
	_, body = get(t, e.client(), e.ts.URL+"/privacy")
	if !contains(body, `class="ticker"`) || !contains(body, "<li>One</li>") || !contains(body, "<li>Two &lt;b&gt;</li>") || contains(body, "<li></li>") {
		t.Fatal("ticker in English, escaped, blank lines dropped", body)
	}
	c := e.client()
	get(t, c, e.ts.URL+"/lang/es")
	if _, body = get(t, c, e.ts.URL+"/"); !contains(body, "<li>Uno</li>") {
		t.Fatal("ticker in Spanish")
	}
}

// Audit (2026-12-10): the sign-in limit keys on Cloudflare's own header, which a client can't set through the tunnel;
// X-Forwarded-For carries whatever the client wrote first, so it changes nothing.
func TestClientIPIgnoresForwardedFor(t *testing.T) {
	r := httptest.NewRequest("GET", "/auth/callback", nil)
	r.RemoteAddr = "172.18.0.5:41234"
	r.Header.Set("X-Forwarded-For", "203.0.113.9, 172.18.0.1")
	if got := clientIP(r); got != "172.18.0.5" {
		t.Fatalf("X-Forwarded-For trusted: %s", got)
	}
	r.Header.Set("Cf-Connecting-Ip", "198.51.100.7")
	if got := clientIP(r); got != "198.51.100.7" {
		t.Fatalf("Cloudflare's address not used: %s", got)
	}
}

// A zero time is still a value to html/template's with: no open date must mean no countdown, not one to year 1.
func TestNoDatesNoCountdown(t *testing.T) {
	e := setup(t)
	if _, body := get(t, e.client(), e.ts.URL+"/"); contains(body, "data-countdown") {
		t.Fatal("countdown without dates")
	}
}

// Production, 2026-12-11: two sections made, no way to add a category: the panel hid sections without categories, and
// the new-category form with them. An empty section shows, with its own form.
func TestEmptySectionTakesCategories(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	if r := postForm(t, boss, e.ts.URL+"/admin/sections", url.Values{"csrf": {csrf}, "title_en": {"Fun"}}); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("section", r.Request.URL)
	}
	_, body = get(t, boss, e.ts.URL+"/admin")
	if !contains(body, "Fun") || !contains(body, `<input type="hidden" name="section_id" value="1">`) {
		t.Fatal("the empty section and its new-category form", body)
	}
	r := postForm(t, boss, e.ts.URL+"/admin/categories", url.Values{"csrf": {csrf}, "section_id": {"1"}, "title_en": {"Best laugh"}, "mode": {"open"}, "staff_only": {"1"}})
	if r.Request.URL.Path != "/admin/categories/1" || r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("category", r.Request.URL)
	}
	if c, _ := e.db.Category(1); !c.StaffOnly {
		t.Fatal("staff only kept")
	}
	if _, body := get(t, boss, e.ts.URL+"/admin/categories/1"); !contains(body, `name="staff_only" value="1" checked`) {
		t.Fatal("the form shows it", body)
	}
}

// The palette: the owner picks gala, noche or grafito in Event; every page carries it on <html>; anything else = gala.
func TestTheme(t *testing.T) {
	e := setup(t)
	if _, body := get(t, e.client(), e.ts.URL+"/"); !contains(body, `data-theme="gala"`) {
		t.Fatal("gala by default")
	}
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	postForm(t, boss, e.ts.URL+"/admin/settings", url.Values{"csrf": {csrf}, "theme": {"noche"}})
	if _, body := get(t, e.client(), e.ts.URL+"/privacy"); !contains(body, `data-theme="noche"`) {
		t.Fatal("noche")
	}
	postForm(t, boss, e.ts.URL+"/admin/settings", url.Values{"csrf": {csrf}, "theme": {`x" onload="`}})
	if _, body := get(t, e.client(), e.ts.URL+"/"); !contains(body, `data-theme="gala"`) {
		t.Fatal("unknown theme falls back to gala")
	}
}

// Hardening: titles and descriptions are cut to their limits; a stale form token gets a page in the site's language
// saying what to do, not a bare line of text.
func TestLimitsAndStaleForm(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	postForm(t, boss, e.ts.URL+"/admin/sections", url.Values{"csrf": {csrf}, "title_en": {strings.Repeat("S", 500)}})
	postForm(t, boss, e.ts.URL+"/admin/categories", url.Values{"csrf": {csrf}, "section_id": {"1"}, "title_en": {strings.Repeat("T", 500)},
		"desc_en": {strings.Repeat("D", 5000)}})
	secs, _ := e.db.Sections()
	if len(secs[0].TitleEN) != 120 || len(secs[0].Categories[0].TitleEN) != 120 || len(secs[0].Categories[0].DescEN) != 600 {
		t.Fatal("limits", len(secs[0].TitleEN), len(secs[0].Categories[0].TitleEN), len(secs[0].Categories[0].DescEN))
	}
	r, err := boss.PostForm(e.ts.URL+"/admin/sections", url.Values{"csrf": {"stale"}, "title_en": {"X"}})
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 1<<16)
	n, _ := io.ReadFull(r.Body, b)
	r.Body.Close()
	if r.StatusCode != 403 || !contains(string(b[:n]), "<!DOCTYPE html>") || !contains(string(b[:n]), "Reload") {
		t.Fatal("stale form page", r.StatusCode, string(b[:n]))
	}
}

// The landing's own texts and blocks; each part of the settings saves alone.
func TestLandingCustom(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(time.Hour).Format(time.RFC3339))
	e.db.SetSetting("ticker_en", "Phrase")
	e.db.SaveCollaborator(&store.Collaborator{Name: "Credit Person"})
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	_, body = get(t, e.client(), e.ts.URL+"/")
	if !contains(body, "data-countdown") || !contains(body, "Credit Person") || !contains(body, `class="ticker"`) || !contains(body, "Madrid students") {
		t.Fatal("every block shows by default")
	}
	r := postForm(t, boss, e.ts.URL+"/admin/settings", url.Values{"csrf": {csrf}, "lead_en": {"Our own lead"}, "who_en": {"Everyone"}, "lead_in_en": {"Lead for the signed in"}, "announce_en": {"The announcement"},
		"has": {"show_countdown", "show_credits", "show_ticker", "show_who"}, "show_who": {"1"}})
	if r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("landing settings", r.Request.URL)
	}
	_, body = get(t, e.client(), e.ts.URL+"/")
	if contains(body, "data-countdown") || contains(body, "Credit Person") || contains(body, `class="ticker"`) ||
		!contains(body, "Our own lead") || !contains(body, "Everyone") {
		t.Fatal("hidden blocks and own texts", body)
	}
	if contains(body, "Lead for the signed in") || !contains(body, "The announcement") {
		t.Fatal("visitors: the announcement, not the signed-in lead")
	}
	// signed in: the announcement and their own lead, two texts (owner, 2026-12-12)
	if _, body = get(t, boss, e.ts.URL+"/"); !contains(body, `class="lead in">Lead for the signed in`) || !contains(body, "The announcement") || contains(body, "Our own lead") {
		t.Fatal("signed in: the announcement and their own lead", body)
	}
	// never the same text twice
	e.db.SetSetting("lead_in_en", "The announcement")
	if _, body = get(t, boss, e.ts.URL+"/"); strings.Count(body, "The announcement") != 1 {
		t.Fatal("a lead equal to the announcement shows once", body)
	}
	if e.db.Setting("open_at") == "" || e.db.Setting("ticker_en") != "Phrase" {
		t.Fatal("a part saves alone: the others stay")
	}
}

func TestLogo(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	up := func(name string, data []byte, extra map[string]string) *http.Response {
		var b strings.Builder
		w := multipart.NewWriter(&b)
		w.WriteField("csrf", csrf)
		for k, v := range extra {
			w.WriteField(k, v)
		}
		if data != nil {
			f, _ := w.CreateFormFile("logo", name)
			f.Write(data)
		}
		w.Close()
		r, err := boss.Post(e.ts.URL+"/admin/logo", w.FormDataContentType(), strings.NewReader(b.String()))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r
	}
	png := []byte("\x89PNG\r\n\x1a\n rest")
	if r := up("l.png", png, nil); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("upload", r.Request.URL)
	}
	_, body = get(t, e.client(), e.ts.URL+"/")
	if !contains(body, `src="/media/logo?v=`) || contains(body, "/static/emblem") {
		t.Fatal("the logo in the band and the landing", body)
	}
	if code, b := get(t, e.client(), e.ts.URL+"/media/logo"); code != 200 || b != string(png) {
		t.Fatal("served", code)
	}
	if r := up("x.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), nil); r.Request.URL.RawQuery != "msg=bad_image" {
		t.Fatal("svg refused", r.Request.URL)
	}
	if r := up("", nil, map[string]string{"remove": "1"}); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("remove", r.Request.URL)
	}
	if _, body = get(t, e.client(), e.ts.URL+"/"); !contains(body, "/static/emblem.webp") {
		t.Fatal("back to the emblem")
	}
	if code, _ := get(t, e.client(), e.ts.URL+"/media/logo"); code != 404 {
		t.Fatal("no logo, 404", code)
	}
}

// Publishing: how many places, with which figures and names, now or at a time; a section's window for all its categories.
func TestRevealOptions(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	boss, _ := e.signIn(t, "boss")
	ana, _ := e.signIn(t, "ana")
	e.signIn(t, "bob")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	cat := &store.Category{SectionID: 1, TitleEN: "C", From: t0.Add(-24 * time.Hour), To: t0.Add(-time.Hour)}
	e.db.SaveCategory(cat)
	for i, v := range [][2]string{{"v1", "bob"}, {"v2", "bob"}, {"v3", "ana"}, {"v4", "boss"}} {
		if err := e.db.Vote(cat.ID, v[0], "student", v[1], t0.Add(-time.Duration(2+i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	r := postForm(t, boss, e.ts.URL+"/admin/sections/1/release", url.Values{"csrf": {csrf}, "released": {"1"}, "top": {"1"}, "votes": {"1"}})
	if r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("publish", r.Request.URL)
	}
	_, body = get(t, ana, e.ts.URL+"/results")
	if !contains(body, "<b>bob</b>") || contains(body, "<b>ana</b>") || !contains(body, "2 votes") || !contains(body, "4 votes in total") || contains(body, "bob Name") || contains(body, "%</span>") {
		t.Fatal("the winner alone, with votes, no names nor shares", body)
	}
	// at a time: hidden until then
	r = postForm(t, boss, e.ts.URL+"/admin/categories/1/release", url.Values{"csrf": {csrf}, "released": {"1"}, "names": {"1"}, "at": {"2026-12-08T15:00"}})
	if r.Request.URL.RawQuery != "msg=scheduled" {
		t.Fatal("schedule", r.Request.URL)
	}
	if _, body = get(t, ana, e.ts.URL+"/results"); contains(body, "<b>bob</b>") {
		t.Fatal("shown before its time")
	}
	e.clock.Store(t0.Add(2 * time.Hour).UnixNano()) // 14:00 Madrid
	if _, body = get(t, ana, e.ts.URL+"/results"); !contains(body, "<b>bob</b>") || !contains(body, "<b>boss</b>") {
		t.Fatal("the whole ranking at its time", body)
	}
	// hide
	postForm(t, boss, e.ts.URL+"/admin/categories/1/release", url.Values{"csrf": {csrf}, "released": {"0"}})
	if _, body = get(t, ana, e.ts.URL+"/results"); contains(body, "<b>bob</b>") {
		t.Fatal("hidden")
	}
	// the section's window goes to its categories
	r = postForm(t, boss, e.ts.URL+"/admin/sections/1", url.Values{"csrf": {csrf}, "title_en": {"S"}, "vote_from": {"2026-12-20T10:00"}, "vote_to": {"2026-12-21T10:00"}})
	if got, _ := e.db.Category(cat.ID); r.Request.URL.RawQuery != "msg=saved" || got.From.Format(time.RFC3339) != "2026-12-20T09:00:00Z" {
		t.Fatal("section window", r.Request.URL, got.From)
	}
	if r := postForm(t, boss, e.ts.URL+"/admin/sections/1", url.Values{"csrf": {csrf}, "title_en": {"S"}, "vote_from": {"2026-12-20T10:00"}}); r.Request.URL.RawQuery != "msg=bad_date" {
		t.Fatal("one end alone", r.Request.URL)
	}
}

func TestDevNoticeOnlyInDev(t *testing.T) {
	if code, _ := get(t, setup(t).client(), setup(t).ts.URL+"/dev/notice"); code != 404 {
		t.Fatal("the notice preview is dev only", code)
	}
	e := setupDev(t)
	code, body := get(t, e.client(), e.ts.URL+"/dev/notice")
	if code != 200 || !contains(body, "rq-card") || !contains(body, "rq-pill") {
		t.Fatal("the notice preview, landing and inside", code, body)
	}
	if _, body := get(t, e.client(), e.ts.URL+"/"); !contains(body, `href="/dev/notice"`) {
		t.Fatal("the landing links the preview in dev")
	}
}

// Results before anything is published: every section and category shows, pending, with no figure nor name.
func TestResultsPending(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	e.signIn(t, "bob")
	e.db.SaveSection(&store.Section{TitleEN: "Section S"})
	closed := &store.Category{SectionID: 1, TitleEN: "Closed C", From: t0.Add(-24 * time.Hour), To: t0.Add(-time.Hour)}
	soon := &store.Category{SectionID: 1, TitleEN: "Soon C", From: t0.Add(26 * time.Hour), To: t0.Add(50 * time.Hour)}
	e.db.SaveCategory(closed)
	e.db.SaveCategory(soon)
	if err := e.db.Vote(closed.ID, "ana", "student", "bob", t0.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	_, body := get(t, ana, e.ts.URL+"/results")
	if !contains(body, "Section S") || !contains(body, "Closed C") || !contains(body, "Soon C") || !contains(body, `class="pend`) {
		t.Fatal("pending categories listed", body)
	}
	if contains(body, "<b>bob</b>") || contains(body, "<progress") || contains(body, "1 votes") {
		t.Fatal("nothing of an unpublished result", body)
	}
}

// Countdowns: a category card and its page say how long until it opens (or closes), ticking from data-until.
func TestCategoryCountdown(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	soon := &store.Category{SectionID: 1, TitleEN: "Soon C", From: t0.Add(26*time.Hour + 3*time.Minute + 4*time.Second), To: t0.Add(50 * time.Hour)}
	e.db.SaveCategory(soon)
	at := `data-until="` + soon.From.UTC().Format(time.RFC3339) + `"`
	for _, path := range []string{"/vote", "/vote/1"} {
		_, body := get(t, ana, e.ts.URL+path)
		if !contains(body, at) || !contains(body, `<b data-u="d">1</b>`) || !contains(body, `<b data-u="h">02</b>`) || !contains(body, `<b data-u="m">03</b>`) || !contains(body, "Opens in") {
			t.Fatal("countdown to the opening", path, body)
		}
	}
	e.clock.Store(t0.Add(27 * time.Hour).UnixNano())
	if _, body := get(t, ana, e.ts.URL+"/vote/1"); !contains(body, `data-until="`+soon.To.UTC().Format(time.RFC3339)+`"`) || !contains(body, "Closes in") {
		t.Fatal("countdown to the closing", body)
	}
}

// You see yourself among the nominees, marked and not votable; the privacy policy has its way back.
func TestSelfAndBack(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	e.signIn(t, "bob")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "C", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	_, body := get(t, ana, e.ts.URL+"/vote/1")
	if !contains(body, `class="self"`) || !contains(body, "That&#39;s you") || contains(body, `value="ana"`) || !contains(body, `value="bob"`) {
		t.Fatal("yourself shown, not votable", body)
	}
	if _, body = get(t, e.client(), e.ts.URL+"/privacy"); !contains(body, `class="backlink" href="/"`) {
		t.Fatal("privacy's back link", body)
	}
}

// A section without a title is named after the event: renaming the event renames it everywhere. The admin's link
// stands apart from voting's.
func TestSectionNamedAfterEvent(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	if r := postForm(t, boss, e.ts.URL+"/admin/sections", url.Values{"csrf": {csrf}, "title_en": {""}}); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("a section without a title", r.Request.URL)
	}
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "C", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	if _, body = get(t, boss, e.ts.URL+"/vote"); !contains(body, `<span class="label">Los X</span>`) {
		t.Fatal("named after the event", body)
	}
	e.db.SetSetting("name_en", "Awards")
	if _, body = get(t, boss, e.ts.URL+"/vote"); !contains(body, `<span class="label">Awards</span>`) || !contains(body, `class="brand" href="/">Awards</a>`) {
		t.Fatal("the event's new name everywhere", body)
	}
	if !contains(body, `class="nb adm"`) {
		t.Fatal("the admin's link marked apart", body)
	}
}

// Nobody without a photo is drawn by their initials: a figure on a colour of their own (the same login, the same colour).
func TestAvatarWithoutPhoto(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	e.signIn(t, "bob")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "C", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	_, body := get(t, ana, e.ts.URL+"/vote/1")
	if strings.Count(body, `class="mono av h`) != 2 || !contains(body, `class="mono av h`+strconv.Itoa(hue("bob"))+`"`) || contains(body, `style="`) {
		t.Fatal("figures for ana and bob", body)
	}
	if _, body = get(t, ana, e.ts.URL+"/me"); !contains(body, `class="face mono me-face av h`+strconv.Itoa(hue("ana"))+`"`) {
		t.Fatal("your own figure on Your data", body)
	}
	// a collaborator without a photo: the figure on the landing and in the admin, coloured by login, else by name
	e.db.SaveCollaborator(&store.Collaborator{Name: "Zoe Name"})
	zoe := `class="face mono av h` + strconv.Itoa(hue("Zoe Name"))
	if _, body = get(t, e.client(), e.ts.URL+"/"); !contains(body, zoe+`"`) || contains(body, `>ZN<`) {
		t.Fatal("the credits' figure", body)
	}
	boss, _ := e.signIn(t, "boss")
	if _, body = get(t, boss, e.ts.URL+"/admin"); !contains(body, zoe+`"`) || contains(body, `>ZN<`) {
		t.Fatal("the admin's figure", body)
	}
	if hue("bob") != hue("bob") || hue("bob") < 0 || hue("bob") > 11 {
		t.Fatal("a steady colour, one of twelve")
	}
}

// A draft is the admins' alone: missing from Categories, Results and Your data, its page a 404, marked in the admin;
// its checkbox publishes it.
func TestDraftCategory(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	boss, _ := e.signIn(t, "boss")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Shown", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	d := &store.Category{SectionID: 1, TitleEN: "Secret", Mode: "list", From: t0.Add(-time.Hour), To: t0.Add(time.Hour), Draft: true}
	e.db.SaveCategory(d)
	for _, p := range []string{"/vote", "/results", "/me"} {
		if _, body := get(t, ana, e.ts.URL+p); contains(body, "Secret") || !contains(body, "Shown") {
			t.Fatal("no draft on "+p, body)
		}
	}
	if code, _ := get(t, ana, e.ts.URL+"/vote/2"); code != 404 {
		t.Fatal("a draft's page is not found", code)
	}
	_, body := get(t, boss, e.ts.URL+"/admin")
	if !contains(body, "Secret") || !contains(body, `class="tag draft"`) {
		t.Fatal("the admin sees the draft, marked", body)
	}
	csrf := csrfField.FindStringSubmatch(body)[1]
	form := url.Values{"csrf": {csrf}, "section_id": {"1"}, "title_en": {"Secret"}, "mode": {"list"}}
	if r := postForm(t, boss, e.ts.URL+"/admin/categories/2", form); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("published", r.Request.URL)
	}
	if c, _ := e.db.Category(2); c.Draft {
		t.Fatal("unticked: published")
	}
	form.Set("draft", "1")
	postForm(t, boss, e.ts.URL+"/admin/categories/2", form)
	if c, _ := e.db.Category(2); !c.Draft {
		t.Fatal("ticked: a draft again")
	}
	if _, body = get(t, boss, e.ts.URL+"/admin/categories/2"); !contains(body, `name="draft" value="1" checked`) {
		t.Fatal("the box shows it", body)
	}
}

// The admins see who voted for whom (the policy allows them, nobody else); published results never name a voter.
func TestAdminSeesVoters(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	boss, _ := e.signIn(t, "boss")
	ana, _ := e.signIn(t, "ana")
	for _, l := range []string{"bob", "cai"} {
		e.signIn(t, l)
	}
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	c := &store.Category{SectionID: 1, TitleEN: "C", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)}
	e.db.SaveCategory(c)
	e.db.Vote(c.ID, "cai", "student", "bob", t0)
	e.db.Vote(c.ID, "ana", "student", "bob", t0)
	if _, body := get(t, boss, e.ts.URL+"/admin/categories/1"); !contains(body, "<td class=\"voters\"><a class=\"ulink\" href=\"https://profile.intra.42.fr/users/ana\" rel=\"noopener\" target=\"_blank\">ana</a>, <a class=\"ulink\" href=\"https://profile.intra.42.fr/users/cai\" rel=\"noopener\" target=\"_blank\">cai</a></td>") {
		t.Fatal("the admin sees bob's voters", body)
	}
	if _, err := e.db.Release(c.ID, 0, true, store.Reveal{Top: 1, Votes: true, At: t0.Add(90 * time.Minute)}, t0); err != nil {
		t.Fatal(err)
	}
	e.clock.Store(t0.Add(2 * time.Hour).UnixNano())
	if _, body := get(t, ana, e.ts.URL+"/results"); !contains(body, "<b>bob</b>") || contains(body, "cai") {
		t.Fatal("results: the winner, never a voter", body)
	}
}

// The winner with their name, login, votes and share; one vote is "1 vote", never "1 votes".
func TestWinnerVotesAndShare(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	for _, l := range []string{"bob", "cai"} {
		e.signIn(t, l)
	}
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	c1 := &store.Category{SectionID: 1, TitleEN: "C1", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)}
	c2 := &store.Category{SectionID: 1, TitleEN: "C2", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)}
	e.db.SaveCategory(c1)
	e.db.SaveCategory(c2)
	e.db.Vote(c1.ID, "cai", "student", "bob", t0)
	e.db.Vote(c1.ID, "ana", "student", "bob", t0)
	e.db.Vote(c1.ID, "bob", "student", "ana", t0)
	if err := e.db.Vote(c2.ID, "ana", "student", "bob", t0); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Release(0, 1, true, store.Reveal{Top: 1, Votes: true, Pct: true, Names: true, At: t0.Add(90 * time.Minute)}, t0); err != nil {
		t.Fatal(err)
	}
	e.clock.Store(t0.Add(2 * time.Hour).UnixNano())
	_, body := get(t, ana, e.ts.URL+"/results?lang=en")
	for _, want := range []string{"<b>bob</b>", "2 votes · 66.7%", "3 votes in total.", "1 vote · 100.0%", "1 vote in total."} {
		if !contains(body, want) {
			t.Fatal("missing", want, body)
		}
	}
	if contains(body, "1 votes") || contains(body, "<b>ana</b>") {
		t.Fatal("plural of one, or a runner-up shown", body)
	}
}

// Light or dark beside the language: a cookie set by /mode/{light|dark}, html[data-mode]; without it the system decides.
func TestModeSwitch(t *testing.T) {
	e := setup(t)
	c := e.client()
	if _, body := get(t, c, e.ts.URL+"/"); contains(body, "data-mode=") || !contains(body, `href="/mode/dark?back=%2f"`) || !contains(body, `href="/mode/light?back=%2f"`) {
		t.Fatal("no mode until one is picked, both links offered", body)
	}
	if _, body := get(t, c, e.ts.URL+"/mode/dark?back=/privacy"); !contains(body, `data-mode="dark"`) {
		t.Fatal("dark kept and back to the page", body)
	}
	get(t, c, e.ts.URL+"/mode/nope")
	if _, body := get(t, c, e.ts.URL+"/"); !contains(body, `data-mode="dark"`) {
		t.Fatal("an unknown mode changes nothing")
	}
	if _, body := get(t, c, e.ts.URL+"/mode/light"); !contains(body, `data-mode="light"`) {
		t.Fatal("light")
	}
}

// One click hides or shows a category, a whole section or a collaborator (owner, 2026-12-14): nobody but the admins sees
// what is hidden; votes and results stay as they were.
func TestQuickHide(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	boss, _ := e.signIn(t, "boss")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "One", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Two", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.SaveCollaborator(&store.Collaborator{Name: "Ana Pérez", Login: "ana"})
	e.db.SetImage(store.CollabPhoto(1), "image/png", []byte("png"), t0)
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	if !contains(body, `action="/admin/categories/1/draft"`) || !contains(body, `action="/admin/sections/1/draft"`) ||
		!contains(body, `action="/admin/collaborators/1/hidden"`) {
		t.Fatal("the buttons on the admin page", body)
	}
	if r := postForm(t, boss, e.ts.URL+"/admin/categories/1/draft", url.Values{"csrf": {csrf}, "on": {"1"}}); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("hide one", r.Request.URL)
	}
	if _, body = get(t, ana, e.ts.URL+"/vote"); contains(body, "One") || !contains(body, "Two") {
		t.Fatal("One hidden, Two shown", body)
	}
	postForm(t, boss, e.ts.URL+"/admin/sections/1/draft", url.Values{"csrf": {csrf}, "on": {"1"}})
	if _, body = get(t, ana, e.ts.URL+"/vote"); contains(body, "Two") {
		t.Fatal("the section hidden", body)
	}
	postForm(t, boss, e.ts.URL+"/admin/sections/1/draft", url.Values{"csrf": {csrf}, "on": {"0"}})
	if _, body = get(t, ana, e.ts.URL+"/vote"); !contains(body, "One") || !contains(body, "Two") {
		t.Fatal("the section shown again", body)
	}
	if code, _ := get(t, ana, e.ts.URL+"/admin/categories/1/draft"); code != 404 && code != 405 {
		t.Fatal("not for students", code)
	}
	if r := postForm(t, ana, e.ts.URL+"/admin/categories/1/draft", url.Values{"csrf": {csrf}, "on": {"1"}}); r.StatusCode != 404 && r.StatusCode != 403 {
		t.Fatal("a student can't hide", r.StatusCode)
	}
	if c, _ := e.db.Category(1); c.Draft {
		t.Fatal("still shown")
	}
	postForm(t, boss, e.ts.URL+"/admin/collaborators/1/hidden", url.Values{"csrf": {csrf}, "on": {"1"}})
	if _, body = get(t, e.client(), e.ts.URL+"/"); contains(body, "Ana Pérez") {
		t.Fatal("a hidden collaborator is not on the landing", body)
	}
	if code, _ := get(t, e.client(), e.ts.URL+"/media/collab/1"); code != 404 {
		t.Fatal("nor their photo", code)
	}
	if _, body = get(t, boss, e.ts.URL+"/admin"); !contains(body, "Ana Pérez") {
		t.Fatal("the admins still see them", body)
	}
	postForm(t, boss, e.ts.URL+"/admin/collaborators/1/hidden", url.Values{"csrf": {csrf}, "on": {"0"}})
	if _, body = get(t, e.client(), e.ts.URL+"/"); !contains(body, "Ana Pérez") {
		t.Fatal("shown again", body)
	}
}

// A category you voted in has its own frame on the list (owner, 2026-12-14); one button publishes every result at once
// (only what has closed) and the form no longer offers a date: nothing goes out until an admin presses it.
func TestVotedFrameAndReleaseAll(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	boss, _ := e.signIn(t, "boss")
	e.signIn(t, "bob")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveSection(&store.Section{TitleEN: "T"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "One", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.SaveCategory(&store.Category{SectionID: 2, TitleEN: "Two", From: t0.Add(-2 * time.Hour), To: t0.Add(-time.Hour)})
	e.db.Vote(1, "ana", "student", "bob", t0)
	e.db.Release(1, 0, true, store.Reveal{Top: 3, At: t0.Add(48 * time.Hour)}, t0) // the podium kept in category 1 (as production's, set by hand)
	_, body := get(t, ana, e.ts.URL+"/vote")
	if !contains(body, `<li class="card live voted">`) || strings.Count(body, " voted\"") != 1 {
		t.Fatal("the voted card framed, the other not", body)
	}
	if !contains(body, `<li class="sep"><h2>T</h2></li>`) || contains(body, `<h2>S</h2>`) {
		t.Fatal("a separator before each section but the first", body)
	}
	_, body = get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	if !contains(body, `action="/admin/release"`) || contains(body, `name="at"`) {
		t.Fatal("one button for all, no date to schedule", body)
	}
	if i := strings.Index(body, `action="/admin/release"`); i < 0 || !strings.Contains(body[i:i+900], `value="3" checked`) {
		t.Fatal("publishing all starts from what the categories hold (the podium), not the defaults")
	}
	if r := postForm(t, boss, e.ts.URL+"/admin/release", url.Values{"csrf": {csrf}, "released": {"1"}}); r.Request.URL.RawQuery != "msg=not_closed" {
		t.Fatal("published what closed, said what didn't", r.Request.URL)
	}
	one, _ := e.db.Category(1)
	two, _ := e.db.Category(2)
	if one.Released || !two.Released {
		t.Fatal("only the closed one out", one.Released, two.Released)
	}
}

// A category's title in both languages, the chosen one on top, the other under it, each one line (owner, 2026-12-14).
func TestTitleInItsLanguage(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	e.signIn(t, "bob")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "The biggest drunk", TitleES: "El más borracho", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Only English", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	get(t, ana, e.ts.URL+"/lang/es")
	if _, body := get(t, ana, e.ts.URL+"/vote"); !contains(body, ">El más borracho</a>") || contains(body, "The biggest drunk") || !contains(body, ">Only English</a>") {
		t.Fatal("Spanish alone, English when there is nothing else", body)
	}
	if _, body := get(t, ana, e.ts.URL+"/vote"); !contains(body, "Sin voto") || contains(body, "Cualquiera") {
		t.Fatal("a category not voted says so", body)
	}
	get(t, ana, e.ts.URL+"/lang/en")
	if _, body := get(t, ana, e.ts.URL+"/vote/1"); !contains(body, "<h1>The biggest drunk</h1>") || contains(body, "El más borracho") {
		t.Fatal("the category's page too", body)
	}
	if err := e.db.Vote(1, "ana", "student", "bob", t0); err != nil {
		t.Fatal(err)
	}
	if _, body := get(t, ana, e.ts.URL+"/vote/1"); !contains(body, `<p class="choice mine">bob</p>`) || !contains(body, "write to ravazque") {
		t.Fatal("your vote in gold, and who to write to for a change", body)
	}
}

// The owner's own page (owner, 2026-12-14): every category's votes with who cast them, and who has signed in, staff
// included; only the owner sees it, and Delete my data takes a person's sign-ins too.
func TestOwnerLedger(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	boss, _ := e.signIn(t, "boss")
	ana, _ := e.signIn(t, "ana")
	e.db.SetAdmin("bob", "admin")
	bob, _ := e.signIn(t, "bob")
	e.signIn(t, "sam") // staff: only to look
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Drunk", TitleES: "Borracho", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.Vote(1, "ana", "student", "bob", t0)
	e.db.Vote(1, "bob", "student", "ana", t0)
	code, body := get(t, boss, e.ts.URL+"/admin/owner")
	if code != 200 || !contains(body, "Drunk") || !contains(body, "<td class=\"voters\"><a class=\"ulink\" href=\"https://profile.intra.42.fr/users/ana\" rel=\"noopener\" target=\"_blank\">ana</a></td>") || !contains(body, "<td class=\"voters\"><a class=\"ulink\" href=\"https://profile.intra.42.fr/users/bob\" rel=\"noopener\" target=\"_blank\">bob</a></td>") || !contains(body, `2 votes`) {
		t.Fatal("every vote and who cast it", code, body)
	}
	if !contains(body, "<td class=\"nw\"><a class=\"ulink\" href=\"https://profile.intra.42.fr/users/sam\" rel=\"noopener\" target=\"_blank\">sam</a></td>") || !contains(body, `class="tag staff"`) || !contains(body, "<td class=\"nw\"><a class=\"ulink\" href=\"https://profile.intra.42.fr/users/ana\" rel=\"noopener\" target=\"_blank\">ana</a></td>") {
		t.Fatal("the sign-ins, staff marked", body)
	}
	nv := body[strings.Index(body, `class="novote"`):]
	nv = nv[:strings.Index(nv, "</details>")]
	if !contains(nv, "Not voted (2)") || !contains(nv, "users/boss\"") || !contains(nv, "users/sam\"") || contains(nv, "users/ana\"") || contains(nv, "users/bob\"") {
		t.Fatal("who signed in and has not voted in it", nv)
	}
	if _, panel := get(t, boss, e.ts.URL+"/admin"); !contains(panel, `href="/admin/owner"`) {
		t.Fatal("linked from the panel", panel)
	}
	if code, _ := get(t, bob, e.ts.URL+"/admin/owner"); code == 200 {
		t.Fatal("an admin is not the owner", code)
	}
	if _, body := get(t, bob, e.ts.URL+"/admin"); contains(body, `href="/admin/owner"`) {
		t.Fatal("no link for an admin")
	}
	if n, _ := e.db.SignIns(100); len(n) != 4 {
		t.Fatal("four sign-ins", len(n))
	}
	_, me := get(t, ana, e.ts.URL+"/me")
	postForm(t, ana, e.ts.URL+"/me/delete", url.Values{"csrf": {csrfField.FindStringSubmatch(me)[1]}, "confirm": {"1"}})
	for _, s := range must(e.db.SignIns(100)) {
		if s.Login == "ana" {
			t.Fatal("Delete my data takes her sign-ins")
		}
	}
	if _, body := get(t, e.client(), e.ts.URL+"/privacy"); !contains(body, "Each sign-in") {
		t.Fatal("the policy says it")
	}
}

// Staff's votes stay out of the panel's tallies, voters and CSV until the session gives the key; five wrong keys lock
// that login out of trying.
func TestStaffVotesKey(t *testing.T) {
	e := setup(t)
	e.srv.C.StaffVotesKey = "k-test"
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	boss, _ := e.signIn(t, "boss")
	e.db.SetAdmin("bob", "admin")
	bob, _ := e.signIn(t, "bob")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Drunk", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.Vote(1, "ana", "student", "bob", t0)
	e.db.Vote(1, "sam", "staff", "bob", t0)
	seen := func(c *http.Client) (cat, own, csv bool) {
		_, b := get(t, c, e.ts.URL+"/admin/categories/1")
		_, o := get(t, c, e.ts.URL+"/admin/owner")
		_, x := get(t, c, e.ts.URL+"/admin/export.csv")
		return contains(b, "users/sam"), contains(o, "users/sam"), contains(x, ",2,")
	}
	if a, b, c := seen(boss); a || b || c {
		t.Fatal("hidden without the key", a, b, c)
	}
	_, page := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(page)[1]
	if r := postForm(t, boss, e.ts.URL+"/admin/staff-votes", url.Values{"csrf": {csrf}, "key": {"nope"}}); r.Request.URL.RawQuery != "msg=staff_wrong" {
		t.Fatal("wrong key", r.Request.URL)
	}
	postForm(t, boss, e.ts.URL+"/admin/staff-votes", url.Values{"csrf": {csrf}, "key": {"k-test"}})
	if a, b, c := seen(boss); !a || !b || !c {
		t.Fatal("shown with the key, everywhere", a, b, c)
	}
	if a, _, _ := seen(bob); a {
		t.Fatal("only for the session that gave it")
	}
	postForm(t, boss, e.ts.URL+"/admin/staff-votes", url.Values{"csrf": {csrf}, "lock": {"1"}})
	if a, _, _ := seen(boss); a {
		t.Fatal("hidden again")
	}
	_, bp := get(t, bob, e.ts.URL+"/admin")
	bc := csrfField.FindStringSubmatch(bp)[1]
	for range 5 {
		postForm(t, bob, e.ts.URL+"/admin/staff-votes", url.Values{"csrf": {bc}, "key": {"x"}})
	}
	if r := postForm(t, bob, e.ts.URL+"/admin/staff-votes", url.Values{"csrf": {bc}, "key": {"k-test"}}); r.Request.URL.RawQuery != "msg=staff_locked" {
		t.Fatal("five wrong keys lock it", r.Request.URL)
	}
	if _, b := get(t, e.client(), e.ts.URL+"/results"); contains(b, "users/sam") {
		t.Fatal("nothing public changes", b)
	}
}

// Once the last category closes, the landing and /announce.json switch to the "after" texts the owner set; the panel
// keeps showing both sets to edit.
func TestAfterTexts(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "A", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "B", From: t0.Add(-time.Hour), To: t0.Add(2 * time.Hour)})
	for k, v := range map[string]string{"announce_en": "Vote until four", "lead_en": "Come and vote", "lead_in_en": "Vote now",
		"after_announce_en": "Results at five", "after_lead_en": "Voting is over", "after_lead_in_en": "Thanks for voting"} {
		e.db.SetSetting(k, v)
	}
	_, body := get(t, e.client(), e.ts.URL+"/")
	if !contains(body, "Vote until four") || !contains(body, "Come and vote") || contains(body, "Results at five") {
		t.Fatal("before the last close: the usual texts", body)
	}
	e.clock.Add(int64(90 * time.Minute)) // A closed, B still open
	if _, body := get(t, e.client(), e.ts.URL+"/"); contains(body, "Results at five") {
		t.Fatal("not while a category still takes votes")
	}
	e.clock.Add(int64(time.Hour))
	_, body = get(t, e.client(), e.ts.URL+"/")
	if !contains(body, "Results at five") || !contains(body, "Voting is over") || contains(body, "Vote until four") || contains(body, "Come and vote") {
		t.Fatal("after the last close: the after texts", body)
	}
	ana, _ := e.signIn(t, "ana")
	if _, body := get(t, ana, e.ts.URL+"/"); !contains(body, "Thanks for voting") || contains(body, "Vote now") {
		t.Fatal("signed in, after", body)
	}
	if _, body := get(t, e.client(), e.ts.URL+"/announce.json"); !contains(body, "Results at five") {
		t.Fatal("ravazque.info's notice too", body)
	}
	boss, _ := e.signIn(t, "boss")
	if _, body := get(t, boss, e.ts.URL+"/admin"); !contains(body, ">Vote until four</textarea>") || !contains(body, ">Results at five</textarea>") {
		t.Fatal("the panel edits both", body)
	}
}

// Every 42 Madrid staff account, current or former, as a nominee of the staff-only categories (one list read), with
// their photo when they have one and none is kept yet; other categories untouched.
func TestStaffNominees(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	boss, _ := e.signIn(t, "boss")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Students", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Staff A", StaffOnly: true, From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Staff B", StaffOnly: true, From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	e.db.AddNominee(2, store.Person{Login: "sam", Name: "sam Name"})
	_, page := get(t, boss, e.ts.URL+"/admin/owner")
	r, err := boss.PostForm(e.ts.URL+"/admin/staff-nominees", url.Values{"csrf": {csrfField.FindStringSubmatch(page)[1]}})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if !contains(string(b), "2 staff (current and former) · added: 3 · staff categories: 2 · photos: 1") {
		t.Fatal("the outcome", string(b))
	}
	for id, want := range map[int64]int{1: 0, 2: 2, 3: 2} {
		if n := must(e.db.Nominees(id)); len(n) != want {
			t.Fatal("category", id, n)
		}
	}
	if e.db.ImageAt(store.UserPhoto("old")) == 0 || e.db.ImageAt(store.UserPhoto("sam")) != 0 {
		t.Fatal("old's photo kept, sam has none on 42")
	}
}

// The staff categories' vote page in two parts: the active staff (a list of logins the owner keeps) on top, the rest
// below; other categories as they were.
func TestStaffActiveSplit(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	ana, _ := e.signIn(t, "ana")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "Staff A", StaffOnly: true, From: t0.Add(-time.Hour), To: t0.Add(time.Hour)})
	for _, l := range []string{"aaa", "old", "sam"} {
		e.db.AddNominee(1, store.Person{Login: l, Name: l + " Name"})
	}
	if _, body := get(t, ana, e.ts.URL+"/vote/1"); contains(body, `class="pick-group"`) {
		t.Fatal("no list, no parts", body)
	}
	e.db.SetSetting("staff_active", "SAM\nghost")
	_, body := get(t, ana, e.ts.URL+"/vote/1")
	act, ina := strings.Index(body, ">Active<"), strings.Index(body, ">Inactive<")
	s, a, o := strings.Index(body, `value="sam"`), strings.Index(body, `value="aaa"`), strings.Index(body, `value="old"`)
	if act < 0 || !(act < s && s < ina && ina < a && a < o) {
		t.Fatal("active on top, the rest below", act, s, ina, a, o)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// Staff can't use the awards' 42 app (42 lets staff use only apps staff own and certify): the owner hands each one a
// personal link instead, one use, a day long, read with the app's token to know they are 42 Madrid staff.
func TestStaffInvite(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	boss, _ := e.signIn(t, "boss")
	e.db.SetAdmin("bob", "admin")
	bob, _ := e.signIn(t, "bob")
	_, page := get(t, boss, e.ts.URL+"/admin/owner")
	csrf := csrfField.FindStringSubmatch(page)[1]
	invite := func(c *http.Client, csrf, login string) (int, string) {
		r, err := c.PostForm(e.ts.URL+"/admin/invite", url.Values{"csrf": {csrf}, "logins": {login}})
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, string(b)
	}
	link := regexp.MustCompile(`https://awards\.test/invite/[A-Za-z0-9_-]{20,}`)
	code, body := invite(boss, csrf, "sam")
	if code != 200 || link.FindString(body) == "" {
		t.Fatal("the owner gets the link", code, body)
	}
	u := strings.Replace(link.FindString(body), "https://awards.test", e.ts.URL, 1)
	if _, body := invite(boss, csrf, "boss"); !contains(body, "boss: not 42 Madrid staff") {
		t.Fatal("a student signs in with 42", body)
	}
	_, bp := get(t, bob, e.ts.URL+"/admin")
	if code, _ := invite(bob, csrfField.FindStringSubmatch(bp)[1], "sam"); code != 404 {
		t.Fatal("only the owner", code)
	}
	guest := e.client()
	if code, body := get(t, guest, u); code != 200 || !contains(body, "sam") || !contains(body, `name="accept"`) {
		t.Fatal("the link shows who it signs in", code, body)
	}
	if code, _ := get(t, guest, u); code != 200 {
		t.Fatal("looking does not spend it (a chat's preview opens links)", code)
	}
	r, _ := guest.PostForm(u, url.Values{})
	r.Body.Close()
	if _, body := get(t, guest, e.ts.URL+"/me"); contains(body, "sam") {
		t.Fatal("no session without accepting the policy")
	}
	r, _ = guest.PostForm(u, url.Values{"accept": {"1"}})
	r.Body.Close()
	if r.Request.URL.Path != "/vote" {
		t.Fatal("in, to the vote", r.Request.URL)
	}
	if usr, err := e.db.User("sam"); err != nil || usr.Kind != "staff" || usr.ID != 900003 || usr.ConsentVersion != PolicyVersion {
		t.Fatal("saved as a sign-in is", usr, err)
	}
	if n, _ := e.db.SignIns(100); len(n) != 3 {
		t.Fatal("logged as a sign-in", len(n))
	}
	other := e.client()
	if code, _ := get(t, other, u); code != 410 {
		t.Fatal("used once", code)
	}
	r, _ = other.PostForm(u, url.Values{"accept": {"1"}})
	r.Body.Close()
	if r.StatusCode != 410 {
		t.Fatal("used once, posting too", r.StatusCode)
	}
	_, body = invite(boss, csrf, "sam")
	u2 := strings.Replace(link.FindString(body), "https://awards.test", e.ts.URL, 1)
	e.clock.Add(int64(25 * time.Hour))
	if code, _ := get(t, other, u2); code != 410 {
		t.Fatal("a day long", code)
	}
}

// The links as a list: logins checked one by one (exists, staff, Madrid; former staff too), every staff member at once
// (one request), all kept on the owner's page with their state until used or a day old; a link can be taken back.
func TestStaffInviteList(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	boss, _ := e.signIn(t, "boss")
	_, page := get(t, boss, e.ts.URL+"/admin/owner")
	csrf := csrfField.FindStringSubmatch(page)[1]
	post := func(path string, v url.Values) string {
		v.Set("csrf", csrf)
		r, err := boss.PostForm(e.ts.URL+path, v)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return string(b)
	}
	link := regexp.MustCompile(`https://awards\.test/invite/[A-Za-z0-9_-]{20,}`)
	body := post("/admin/invite", url.Values{"logins": {"sam, boss ghost\nold far"}})
	for _, want := range []string{"boss: not 42 Madrid staff", "far: not at 42 Madrid", "ghost: not found on 42", "old: link made", "sam: link made"} {
		if !contains(body, want) {
			t.Fatal(want, body)
		}
	}
	links := func(b string) []string { l := link.FindAllString(b, -1); slices.Sort(l); return slices.Compact(l) } // a link shows three times: field, copy, list
	first := links(body)
	if len(first) != 2 {
		t.Fatal("two links, old's and sam's", first)
	}
	if _, page := get(t, boss, e.ts.URL+"/admin/owner"); !contains(page, first[0]) || !contains(page, `data-copy`) {
		t.Fatal("kept on the page, to copy", page)
	}
	if body := post("/admin/invite", url.Values{"logins": {"sam"}}); !contains(body, "sam: already has a link") || !slices.Contains(links(body), first[0]) {
		t.Fatal("the same link again, not a new one", body)
	}
	if body := post("/admin/invite/all", url.Values{}); !contains(body, "2 staff (current and former) · new links: 0") || !contains(body, first[0]) || !contains(body, "users/old") {
		t.Fatal("every staff member, current and former, at once", body)
	}
	left := links(post("/admin/invite/sam/delete", url.Values{}))
	if len(left) != 1 {
		t.Fatal("sam's taken back, old's kept", left)
	}
	gone := first[0]
	if gone == left[0] {
		gone = first[1]
	}
	if code, _ := get(t, e.client(), strings.Replace(gone, "https://awards.test", e.ts.URL, 1)); code != 410 {
		t.Fatal("a link taken back no longer works", code)
	}
}

// Once voting ends the landing's countdown stays, counting up from that moment with a minus (owner, 2026-12-18).
func TestCountdownGoesBelowZero(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Format(time.RFC3339))
	e.db.SetSetting("close_at", t0.Add(24*time.Hour).Format(time.RFC3339))
	at := func(d time.Duration) string {
		e.clock.Store(t0.Add(d).UnixNano())
		_, body := get(t, e.client(), e.ts.URL+"/")
		return body
	}
	minus := `<i class="cd-minus" hidden>−</i>`
	if body := at(23 * time.Hour); !contains(body, minus) || !contains(body, `<b data-u="h">1</b>`) || !contains(body, "Voting closes") {
		t.Fatal("an hour before the end", body)
	}
	for d, want := range map[time.Duration][2]string{24 * time.Hour: {"0", "0"}, 24*time.Hour + 26*time.Hour + 5*time.Second: {"1", "5"}} {
		body := at(d)
		if contains(body, minus) || !contains(body, `<i class="cd-minus">−</i>`) || !contains(body, `data-past`) || !contains(body, "Voting closed") ||
			!contains(body, `<b data-u="d">`+want[0]+`</b>`) || !contains(body, `<b data-u="s">`+want[1]+`</b>`) {
			t.Fatal("after the end", d, body)
		}
	}
	e.db.SetSetting("hide_countdown", "1")
	if contains(at(50*time.Hour), "data-countdown") {
		t.Fatal("hidden by the admin")
	}
}

// The signed in's button leads to the results once voting has ended and any are out; with a category still to vote in, or
// a new one opened after the event's own end, to the categories, its countdown to that close (owner, 2026-12-18).
func TestLandingButtonAfterTheEnd(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-24*time.Hour).Format(time.RFC3339))
	e.db.SetSetting("close_at", t0.Add(time.Hour).Format(time.RFC3339))
	e.db.SetSetting("cta_en", "Categories")
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	c := &store.Category{SectionID: 1, TitleEN: "A", From: t0.Add(-time.Hour), To: t0.Add(time.Hour)}
	e.db.SaveCategory(c)
	ana, _ := e.signIn(t, "ana")
	const vote, results = `<a class="btn" href="/vote">Categories<`, `<a class="btn" href="/results">See the results<`
	want := func(when, s string) string {
		t.Helper()
		_, body := get(t, ana, e.ts.URL+"/")
		if !contains(body, s) {
			t.Fatal(when, body)
		}
		return body
	}
	want("voting open", vote)
	e.clock.Store(t0.Add(2 * time.Hour).UnixNano())
	want("closed, nothing out yet", vote)
	if _, err := e.db.Release(c.ID, 0, true, store.Reveal{}, t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	want("results out", results)
	e.db.SetSetting("hide_countdown", "1")
	want("results out, the countdown hidden", results)
	e.db.SetSetting("hide_countdown", "")
	e.db.SaveCategory(&store.Category{SectionID: 1, TitleEN: "B", From: t0.Add(time.Hour), To: t0.Add(5 * time.Hour)})
	if body := want("a new category open", vote); contains(body, "data-past") || !contains(body, `data-countdown="`+t0.Add(5*time.Hour).UTC().Format(time.RFC3339)) {
		t.Fatal("the countdown to the new category's close", body)
	}
	e.clock.Store(t0.Add(6 * time.Hour).UnixNano())
	want("the new one closed too", results)
}
