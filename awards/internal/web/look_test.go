package web

import (
	"bytes"
	"time"

	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"ravazque.info/awards/internal/store"
	"strings"
	"testing"
)

func pngOf(w, h int) []byte {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

func TestFavicon(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	up := func(data []byte, remove bool) string {
		var b strings.Builder
		w := multipart.NewWriter(&b)
		w.WriteField("csrf", csrf)
		if remove {
			w.WriteField("remove", "1")
		} else {
			f, _ := w.CreateFormFile("favicon", "f.png")
			f.Write(data)
		}
		w.Close()
		r, err := boss.Post(e.ts.URL+"/admin/favicon", w.FormDataContentType(), strings.NewReader(b.String()))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.Request.URL.RawQuery
	}
	if _, body := get(t, e.client(), e.ts.URL+"/"); !contains(body, `rel="icon" href="/static/favicon.png?v=`) || !contains(body, "/static/apple-touch-icon.png?v=") {
		t.Fatal("the built-in icon", body)
	}
	for _, bad := range [][]byte{pngOf(64, 32), pngOf(16, 16), pngOf(2000, 2000), []byte("GIF89a....")} {
		if q := up(bad, false); q != "msg=bad_favicon" {
			t.Fatal("refused", q)
		}
	}
	good := pngOf(180, 180)
	if q := up(good, false); q != "msg=saved" {
		t.Fatal("upload", q)
	}
	_, body = get(t, e.client(), e.ts.URL+"/")
	if !contains(body, `rel="icon" href="/media/favicon?v=`) || !contains(body, `rel="apple-touch-icon" href="/media/favicon?v=`) {
		t.Fatal("the uploaded icon in both", body)
	}
	if code, b := get(t, e.client(), e.ts.URL+"/media/favicon"); code != 200 || b != string(good) {
		t.Fatal("served", code)
	}
	if q := up(nil, true); q != "msg=saved" {
		t.Fatal("remove", q)
	}
	if code, _ := get(t, e.client(), e.ts.URL+"/media/favicon"); code != 404 {
		t.Fatal("gone")
	}
}

func TestViewAsStudent(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	postForm(t, boss, e.ts.URL+"/admin/view", url.Values{"csrf": {csrf}, "as": {"user"}})
	_, body = get(t, boss, e.ts.URL+"/vote")
	if contains(body, `href="/admin"`) || !contains(body, `class="viewing"`) {
		t.Fatal("seen as a student, with the way back", body)
	}
	if code, _ := get(t, boss, e.ts.URL+"/admin"); code != 200 {
		t.Fatal("the panel is still theirs", code)
	}
	postForm(t, boss, e.ts.URL+"/admin/view", url.Values{"csrf": {csrf}})
	if _, body = get(t, boss, e.ts.URL+"/vote"); !contains(body, `href="/admin"`) || contains(body, `class="viewing"`) {
		t.Fatal("back to the admin view")
	}
	// a student (signed in once the site opens) gets the gate's 404
	e.db.SetSetting("open_at", "2020-01-01T00:00:00Z")
	student, _ := e.signIn(t, "ana")
	_, body = get(t, student, e.ts.URL+"/me")
	if r := postForm(t, student, e.ts.URL+"/admin/view", url.Values{"csrf": {csrfField.FindStringSubmatch(body)[1]}, "as": {"user"}}); r.StatusCode != 404 {
		t.Fatal("only admins", r.StatusCode)
	}
}

func TestPhotoShape(t *testing.T) {
	e := setup(t)
	boss, _ := e.signIn(t, "boss")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	postForm(t, boss, e.ts.URL+"/admin/settings", url.Values{"csrf": {csrf}, "photo_shape": {"round"}})
	if _, body = get(t, boss, e.ts.URL+"/admin"); !contains(body, `value="round" checked`) {
		t.Fatal("round kept")
	}
	postForm(t, boss, e.ts.URL+"/admin/settings", url.Values{"csrf": {csrf}, "photo_shape": {"square"}})
	if _, body = get(t, boss, e.ts.URL+"/admin"); !contains(body, `value="square" checked`) {
		t.Fatal("square kept")
	}
}

func TestCountdownUnits(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", "2099-01-01T00:00:00Z")
	if _, body := get(t, e.client(), e.ts.URL+"/"); !contains(body, `data-sg="day" data-pl="days"`) {
		t.Fatal("each unit's singular and plural, plain", body)
	}
}

func TestCategoryLook(t *testing.T) {
	e := setup(t)
	e.db.SetSetting("open_at", t0.Add(-48*time.Hour).Format(time.RFC3339))
	boss, _ := e.signIn(t, "boss")
	ana, _ := e.signIn(t, "ana")
	e.signIn(t, "bob")
	_, body := get(t, boss, e.ts.URL+"/admin")
	csrf := csrfField.FindStringSubmatch(body)[1]
	e.db.SaveSection(&store.Section{TitleEN: "S"})
	cat := &store.Category{SectionID: 1, TitleEN: "C", From: t0.Add(-time.Hour), To: t0.Add(24 * time.Hour)}
	e.db.SaveCategory(cat)
	e.db.Veto(cat.ID, "boss")
	e.db.SetImage(store.UserPhoto("bob"), "image/png", pngOf(8, 8), t0)

	// by default: figures, the vetoed left out, no banner
	_, body = get(t, ana, e.ts.URL+"/vote/1")
	if contains(body, "/media/user/") || contains(body, "<s>boss</s>") || contains(body, `class="banner"`) {
		t.Fatal("the plain picker", body)
	}
	cat.ShowPhotos, cat.StrikeVetoed = true, true
	e.db.SaveCategory(cat)
	var b strings.Builder
	w := multipart.NewWriter(&b)
	w.WriteField("csrf", csrf)
	f, _ := w.CreateFormFile("banner", "b.png")
	f.Write(pngOf(40, 10))
	w.Close()
	r, err := boss.Post(e.ts.URL+"/admin/categories/1/banner", w.FormDataContentType(), strings.NewReader(b.String()))
	if err != nil || r.Request.URL.RawQuery != "msg=saved" {
		t.Fatal("banner upload", err)
	}
	_, body = get(t, ana, e.ts.URL+"/vote/1")
	if !contains(body, `src="/media/user/bob?v=`) || !contains(body, "<s>boss</s>") || !contains(body, `src="/media/banner/1?v=`) {
		t.Fatal("photos, the vetoed struck through, the banner", body)
	}
	if _, body = get(t, ana, e.ts.URL+"/vote"); !contains(body, `class="card-banner" src="/media/banner/1?v=`) {
		t.Fatal("the banner on its card")
	}
	if code, _ := get(t, ana, e.ts.URL+"/media/user/bob"); code != 200 {
		t.Fatal("a photo for the signed in", code)
	}
	if code, b := get(t, e.client(), e.ts.URL+"/media/user/bob"); code == 200 && contains(b, "PNG") {
		t.Fatal("never for anyone else")
	}
	if r := postForm(t, ana, e.ts.URL+"/vote/1", url.Values{"csrf": {csrfField.FindStringSubmatch(body)[1]}, "nominee": {"boss"}}); r.Request.URL.RawQuery != "err=nominee" {
		t.Fatal("a struck nominee can't be voted for", r.Request.URL)
	}
	e.db.DeleteCategory(cat.ID)
	if code, _ := get(t, ana, e.ts.URL+"/media/banner/1"); code != 404 {
		t.Fatal("the banner goes with its category")
	}
}

func TestHeroPreview(t *testing.T) {
	e := setup(t)
	for q, want := range map[string]string{"": "hero-split", "?hero=2": "hero-ribbon", "?hero=3": "hero-center", "?hero=9": "hero-split"} {
		if _, body := get(t, e.client(), e.ts.URL+"/"+q); !contains(body, `class="hero `+want+`"`) {
			t.Fatal(q, want)
		}
	}
}

func TestLiveOnlyInLiveMode(t *testing.T) {
	e := setupDev(t)
	if code, _ := get(t, e.client(), e.ts.URL+"/dev/live"); code != 404 {
		t.Fatal("make awards-dev-live only", code)
	}
	if _, body := get(t, e.client(), e.ts.URL+"/"); contains(body, "live.js") {
		t.Fatal("no reload script outside it")
	}
}

// Spanish for everyone by default (owner, 2026-12-16): only the cookie the switch sets picks English.
func TestLangDefaultsToSpanish(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Accept-Language", "en-US,en;q=0.9")
	if l := lang(r); l != "es" {
		t.Fatal("no cookie: es, got", l)
	}
	r.AddCookie(&http.Cookie{Name: langCookie, Value: "en"})
	if l := lang(r); l != "en" {
		t.Fatal("the switch's cookie wins, got", l)
	}
}

// ?back= only ever leads to a page of this site. Browsers drop tabs and newlines in an address and read \ as /, so
// "/<tab>/evil.test" would leave it.
func TestBackStaysHere(t *testing.T) {
	for back, want := range map[string]string{"/privacy": "/privacy", "/vote/3?ok=1": "/vote/3?ok=1", "": "/", "//evil.test": "/", "/\\evil.test": "/",
		"/\t/evil.test": "/", "/\n/evil.test": "/", "/\r\\evil.test": "/", "https://evil.test": "/"} {
		w := httptest.NewRecorder()
		goBack(w, httptest.NewRequest("GET", "/lang/en?back="+url.QueryEscape(back), nil))
		if got := w.Header().Get("Location"); got != want {
			t.Errorf("back=%q goes to %q, not %q", back, got, want)
		}
	}
}

// The browser's tab never shouts: an all-capitals name goes with one capital a word there, the page keeps it as written
// (owner, 2026-12-18).
func TestTabName(t *testing.T) {
	for in, want := range map[string]string{"ANTI - IZZYS": "Anti-Izzys", "LOS ÁNGELES": "Los Ángeles", "Los X": "Los X", "The Gala": "The Gala", "": ""} {
		if got := tabName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	e := setup(t)
	e.db.SetSetting("name_en", "ANTI - IZZYS")
	if _, body := get(t, e.client(), e.ts.URL+"/"); !contains(body, "<title>Anti-Izzys</title>") || !contains(body, "<h1>ANTI - IZZYS</h1>") {
		t.Fatal("landing", body)
	}
	if _, body := get(t, e.client(), e.ts.URL+"/privacy"); !contains(body, " · Anti-Izzys</title>") {
		t.Fatal("privacy", body)
	}
}
