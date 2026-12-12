package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ravazque.info/server/internal/app"
)

func TestAwardsNotice(t *testing.T) {
	ann := map[string]any{"name_en": "The Gala", "name_es": "La Gala", "announce_en": "Soon", "announce_es": "Pronto",
		"open_at": "2026-12-20T19:00:00Z", "close_at": "2026-12-27T19:00:00Z", "notice": true, "url": "https://evil.invalid"}
	up := true
	aw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up || r.URL.Path != "/announce.json" {
			w.WriteHeader(502)
			return
		}
		json.NewEncoder(w).Encode(ann)
	}))
	defer aw.Close()
	e := newEnv(t, func(s *app.Settings) { s.AwardsURL = aw.URL })
	clock := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	e.s.now = func() time.Time { return clock }
	notice := func() map[string]any {
		var sess map[string]any
		json.Unmarshal([]byte(readAll(e.do(t, "GET", "/api/session", nil, nil))), &sess)
		a, _ := sess["awards"].(map[string]any)
		return a
	}
	if notice() != nil {
		t.Fatal("nothing before the first read")
	}
	up = false // awards not up yet (a reboot: its tunnel connects after us): try again soon, not in 15 minutes
	e.s.refreshAwards(context.Background())
	if w := e.s.awardsWait(); w != 30*time.Second {
		t.Fatal("no good copy yet: soon again", w)
	}
	up = true
	e.s.refreshAwards(context.Background())
	if w := e.s.awardsWait(); w != 15*time.Minute {
		t.Fatal("a good copy: every 15 minutes", w)
	}
	a := notice()
	if a == nil || a["name_es"] != "La Gala" || a["open_at"] != "2026-12-20T19:00:00Z" || a["url"] != aw.URL {
		t.Fatalf("notice %v (the link is always AWARDS_URL)", a)
	}
	up = false // a failed read keeps the last good copy
	e.s.refreshAwards(context.Background())
	if notice() == nil || e.s.awardsWait() != 15*time.Minute {
		t.Fatal("kept after a failed read, the pace too")
	}
	clock = time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	if notice() != nil {
		t.Fatal("gone after close_at")
	}
	clock = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	up, ann["open_at"] = true, "" // not set yet: still a notice ("to be announced")
	e.s.refreshAwards(context.Background())
	if a := notice(); a == nil || a["open_at"] != "" {
		t.Fatalf("no date yet %v", a)
	}
	ann["notice"] = false
	e.s.refreshAwards(context.Background())
	if notice() != nil {
		t.Fatal("the owner turned it off")
	}
}
