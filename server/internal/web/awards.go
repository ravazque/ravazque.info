package web

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// awardsNotice is what the awards' /announce.json says, kept for the notice on the landing and under the band.
type awardsNotice struct {
	NameEN     string `json:"name_en"`
	NameES     string `json:"name_es"`
	AnnounceEN string `json:"announce_en"`
	AnnounceES string `json:"announce_es"`
	OpenAt     string `json:"open_at"` // RFC 3339 or empty (not set)
	CloseAt    string `json:"close_at"`
	Notice     bool   `json:"notice"`
}

// refreshAwards reads the announcement; a failed read keeps the last good copy.
func (s *Server) refreshAwards(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.S.AwardsURL+"/announce.json", nil)
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		slog.Warn("awards notice", "error", err.Error())
		return
	}
	defer r.Body.Close()
	var a awardsNotice
	if r.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&a) != nil {
		slog.Warn("awards notice", "status", r.StatusCode)
		return
	}
	s.awards.Store(&a)
}

// awardsNow is the notice for /api/session: only while the owner has it on and the event has not ended. The link is
// always AWARDS_URL, never what the announcement says.
func (s *Server) awardsNow() map[string]any {
	a := s.awards.Load()
	if a == nil || !a.Notice {
		return nil
	}
	open, _ := time.Parse(time.RFC3339, a.OpenAt)
	end, _ := time.Parse(time.RFC3339, a.CloseAt)
	if !end.IsZero() && !s.now().Before(end) {
		return nil
	}
	ts := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.UTC().Format(time.RFC3339)
	}
	return map[string]any{"name_en": clip(a.NameEN, 80), "name_es": clip(a.NameES, 80), "announce_en": clip(a.AnnounceEN, 600),
		"announce_es": clip(a.AnnounceES, 600), "open_at": ts(open), "close_at": ts(end), "url": s.S.AwardsURL}
}

func clip(v string, n int) string {
	if r := []rune(v); len(r) > n {
		return string(r[:n])
	}
	return v
}

// awardsWait: the next read in 15 minutes, or in 30 seconds while no read has worked yet (after a reboot the awards'
// tunnel connects after this one, and its first read gets a 530).
func (s *Server) awardsWait() time.Duration {
	if s.awards.Load() == nil {
		return 30 * time.Second
	}
	return 15 * time.Minute
}

// FollowAwards reads the announcement every 15 minutes (sooner until the first good read); nothing without AWARDS_URL.
func (s *Server) FollowAwards() {
	if s.S.AwardsURL == "" {
		return
	}
	for {
		s.refreshAwards(context.Background())
		select {
		case <-s.stop:
			return
		case <-time.After(s.awardsWait()):
		}
	}
}
