package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ravazque.info/server/api42"
	"ravazque.info/server/api42/fake42"
	"ravazque.info/server/internal/app"
)

// .env as docker compose reads it: spaces and quotes around a value, comments, and what is already set wins.
func TestLoadEnv(t *testing.T) {
	keys := []string{"DT_PLAIN", "DT_SPACED", "DT_QUOTED", "DT_EQUALS", "DT_SET"}
	for _, k := range keys {
		t.Setenv(k, "") // puts back what was there when the test ends
		os.Unsetenv(k)
	}
	t.Setenv("DT_SET", "from the shell")
	path := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(path, []byte("# a comment\n\nDT_PLAIN=a\n DT_SPACED = b c \nDT_QUOTED=\"d\"\nDT_EQUALS='e=f'\nnot a setting\nDT_SET=from the file\n"), 0o600)
	loadEnv(path)
	for i, want := range []string{"a", "b c", "d", "e=f", "from the shell"} {
		if got := os.Getenv(keys[i]); got != want {
			t.Errorf("%s=%q, not %q", keys[i], got, want)
		}
	}
	loadEnv(filepath.Join(t.TempDir(), "missing")) // no file: nothing to read, no failure
}

// Without the 42 app's settings, or with an id that is none, every command that asks 42 stops before asking and writes nothing.
func TestCommandsRefuseBeforeAskingTheAPI(t *testing.T) {
	for _, k := range []string{"FT_UID", "FT_SECRET", "FT_UID_2", "FT_SECRET_2", "FT_UID_3", "FT_SECRET_3"} {
		t.Setenv(k, "")
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "out.json")
	t.Setenv("DEV_REAL_LOGINS", "someone")
	for name, run := range map[string]func() error{
		"fetch": func() error { return fetch("1", out) }, "now": func() error { return nowOf("1") }, "campus": func() error { return campus(out) },
		"pool": func() error { return pool(out) }, "catalog": func() error { return catalog(out) }, "real": func() error { return fetchReal(dir) },
	} {
		if err := run(); err == nil || !strings.Contains(err.Error(), "FT_UID") {
			t.Errorf("%s without settings: %v", name, err)
		}
	}
	for _, id := range []string{"", "0", "-3", "login"} {
		if err := fetch(id, out); err == nil || !strings.Contains(err.Error(), "42 user id") {
			t.Errorf("fetch %q: %v", id, err)
		}
		if err := nowOf(id); err == nil || !strings.Contains(err.Error(), "42 user id") {
			t.Errorf("now %q: %v", id, err)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("files written: %v", left)
	}
	// every real profile already saved: nothing to ask, so no settings needed
	os.WriteFile(filepath.Join(dir, "real-someone.json"), []byte("{}"), 0o600)
	if err := fetchReal(dir); err != nil {
		t.Errorf("nothing missing: %v", err)
	}
}

// A saved extraction is private to its owner's account on this machine, marked only for make dev-real, and its snapshot (what the
// publish button sends) has no contact data nor anyone else's login.
func TestSaveAndSnapshot(t *testing.T) {
	raw, err := os.ReadFile("../../core/testdata/api/mid.json")
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(fake42.Handler(data, func(p string) { t.Errorf("unexpected request %s", p) }))
	defer srv.Close()
	lim := app.NewLimiter(1, time.Now, nil)
	lim.PerSecond(1000)
	c := api42.New([]api42.App{{UID: "fake", Secret: "fake"}}, "", lim, srv.Client())
	c.Base = srv.URL
	user := data["user"].(map[string]any)
	uid, dir := int(user["id"].(float64)), t.TempDir()
	plain, dev, public := filepath.Join(dir, "data.json"), filepath.Join(dir, "real.json"), filepath.Join(dir, "42.json")
	if err := save(c, uid, plain, false); err != nil {
		t.Fatal(err)
	}
	if err := save(c, uid, dev, true); err != nil {
		t.Fatal(err)
	}
	for path, marked := range map[string]bool{plain: false, dev: true} {
		b, _ := os.ReadFile(path)
		if i, err := os.Stat(path); err != nil || i.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v %v", path, i, err)
		}
		if strings.Contains(string(b), `"test_profile"`) != marked {
			t.Errorf("%s: marked as a dev profile should be %v", path, marked)
		}
	}
	if err := snapshot(plain, public); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(public)
	var snap map[string]any
	if err := json.Unmarshal(b, &snap); err != nil || len(snap) == 0 {
		t.Fatalf("the snapshot: %v", err)
	}
	if s := string(b); strings.Contains(s, user["email"].(string)) || strings.Contains(s, `"corrector"`) || strings.Contains(s, "peer") {
		t.Error("the snapshot carries an email or other people")
	}
	if err := snapshot(filepath.Join(dir, "missing"), public); err == nil {
		t.Error("a missing extraction makes no snapshot")
	}
	down := httptest.NewServer(http.NotFoundHandler())
	defer down.Close()
	c.Base = down.URL
	failed := filepath.Join(dir, "failed.json")
	if err := save(c, uid, failed, false); err == nil {
		t.Error("42 down: no error")
	}
	if _, err := os.Stat(failed); err == nil {
		t.Error("42 down: a file written all the same")
	}
}
