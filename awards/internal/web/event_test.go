package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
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
		"announce_en": {"Soon <b>here</b>"}, "announce_es": {"Pronto"}, "open_at": {"2026-12-10T13:00"}, "close_at": {"2026-12-20T20:00"}, "notice": {"1"}})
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

func TestCollaboratorsAndCoAdmins(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	add := url.Values{"csrf": {csrf}, "name": {"Ana Pérez"}, "login": {"ana"}, "role_en": {"Design"}, "role_es": {"Diseño"},
		"url": {"https://example.invalid/ana"}, "position": {"1"}, "co_admin": {"1"}}
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators", add); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("add", r.Request.URL)
	}
	bad := url.Values{"csrf": {csrf}, "name": {"X"}, "url": {"javascript:alert(1)"}}
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators", bad); r.Request.URL.RawQuery != "msg=bad_url" {
		t.Fatal("bad url", r.Request.URL)
	}
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators", url.Values{"csrf": {csrf}, "name": {"Y"}, "co_admin": {"1"}}); r.Request.URL.RawQuery != "msg=co_admin_login" {
		t.Fatal("co-admin without login", r.Request.URL)
	}
	if _, body := get(t, e.client(), e.ts.URL+"/"); !contains(body, "Ana Pérez") || !contains(body, "Design") {
		t.Fatal("credits on the landing")
	}
	// ana, a co-admin, signs in before opening and runs the panel, but not settings nor collaborators
	ana, at := e.signIn(t, "ana")
	if at != "/vote?" {
		t.Fatal("co-admin signs in before opening", at)
	}
	code, body := get(t, ana, e.ts.URL+"/admin")
	if code != 200 || contains(body, `action="/admin/settings"`) || contains(body, `action="/admin/collaborators"`) {
		t.Fatal("co-admin panel without owner forms", code)
	}
	ac := csrfField.FindStringSubmatch(body)[1]
	if r := postForm(t, ana, e.ts.URL+"/admin/sections", url.Values{"csrf": {ac}, "title_en": {"S"}}); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("co-admin edits sections", r.Request.URL)
	}
	if r := postForm(t, ana, e.ts.URL+"/admin/settings", url.Values{"csrf": {ac}, "open_at": {""}}); r.StatusCode != 404 {
		t.Fatal("co-admin settings", r.StatusCode)
	}
	if r := postForm(t, ana, e.ts.URL+"/admin/collaborators", url.Values{"csrf": {ac}, "name": {"Z"}}); r.StatusCode != 404 {
		t.Fatal("co-admin collaborators", r.StatusCode)
	}
	// the owner removes the flag: gone at the next request
	add.Set("co_admin", "")
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators/1", add); r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("edit", r.Request.URL)
	}
	if code, _ := get(t, ana, e.ts.URL+"/admin"); code != 404 {
		t.Fatal("flag removed", code)
	}
	if r := postForm(t, boss, e.ts.URL+"/admin/collaborators/1/delete", url.Values{"csrf": {csrf}}); r.Request.URL.RawQuery != "msg=deleted" {
		t.Fatal("delete", r.Request.URL)
	}
	if list, _ := e.db.Collaborators(); len(list) != 0 {
		t.Fatal("deleted", list)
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
