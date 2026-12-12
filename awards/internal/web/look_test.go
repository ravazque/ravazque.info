package web

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/url"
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
