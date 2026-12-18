package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// settings that start the awards, on a free port of this machine and a database of the test's own.
func settings(t *testing.T) (base string) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	for k, v := range map[string]string{"AWARDS_NAME": "Test awards", "AWARDS_BASE_URL": "http://" + addr + "/", "AWARDS_FT_UID": "uid",
		"AWARDS_FT_SECRET": "secret", "AWARDS_FT_SECRET_NEXT": "", "CONTROLLER_NAME": "Someone", "CONTACT_EMAIL": "someone@example.invalid",
		"AWARDS_ADMINS": " boss , ", "AWARDS_RETENTION_DAYS": "", "AWARDS_STAFF_VOTES_KEY": "", "AWARDS_DEV": "", "AWARDS_LIVE": "",
		"AWARDS_DB": filepath.Join(t.TempDir(), "awards.db"), "AWARDS_ADDR": addr} {
		t.Setenv(k, v)
	}
	return "http://" + addr
}

// A missing or wrong setting stops the start and names itself, never its value.
func TestRunRefusesWrongSettings(t *testing.T) {
	for _, c := range []struct{ key, value, says string }{
		{"AWARDS_NAME", "", "AWARDS_NAME must be set"},
		{"AWARDS_BASE_URL", " ", "AWARDS_BASE_URL must be set"},
		{"AWARDS_FT_UID", "", "AWARDS_FT_UID must be set"},
		{"AWARDS_FT_SECRET", "", "AWARDS_FT_SECRET must be set"},
		{"CONTROLLER_NAME", "", "CONTROLLER_NAME must be set"},
		{"CONTACT_EMAIL", "", "CONTACT_EMAIL must be set"},
		{"AWARDS_ADMINS", " , ", "AWARDS_ADMINS"},
		{"AWARDS_RETENTION_DAYS", "0", "AWARDS_RETENTION_DAYS"},
		{"AWARDS_RETENTION_DAYS", "ninety", "AWARDS_RETENTION_DAYS"},
	} {
		t.Run(c.key+"="+c.value, func(t *testing.T) {
			settings(t)
			t.Setenv(c.key, c.value)
			if err := run(); err == nil || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("%q, not %q", err, c.says)
			}
		})
	}
}

// Dev's profiles sign anyone in without 42: refused on any address but this machine's.
func TestRunKeepsDevOffPublicAddresses(t *testing.T) {
	for _, base := range []string{"https://awards.example.invalid", "http://localhost.example.invalid:80", "https://localhost:8090"} {
		settings(t)
		t.Setenv("AWARDS_DEV", "1")
		t.Setenv("AWARDS_BASE_URL", base)
		if err := run(); err == nil || !strings.Contains(err.Error(), "AWARDS_DEV=1") {
			t.Fatalf("%s: %v", base, err)
		}
	}
}

// It serves the landing without the dev sign-in, and SIGTERM (docker stop) ends it without an error.
func TestRunServesAndStops(t *testing.T) {
	base := settings(t)
	done := make(chan error, 1)
	go func() { done <- run() }()
	get := func(path string) (int, string, error) {
		res, err := http.Get(base + path)
		if err != nil {
			return 0, "", err
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		return res.StatusCode, string(b), err
	}
	var code int
	var body string
	err := fmt.Errorf("never asked")
	for end := time.Now().Add(10 * time.Second); err != nil && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		select {
		case e := <-done:
			t.Fatal("stopped by itself:", e)
		default:
		}
		code, body, err = get("/")
	}
	if err != nil || code != http.StatusOK || !strings.Contains(body, "Test awards") {
		t.Fatal("the landing:", code, err)
	}
	if code, _, err := get("/dev/login"); err != nil || code != http.StatusNotFound {
		t.Fatal("the dev sign-in outside dev:", code, err)
	}
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("still running after SIGTERM")
	}
}
