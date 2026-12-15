package core

import (
	"testing"
	"time"
)

// Ties are not below you: a whole kickoff at level 0 is above no one (the percentile counted them, "Above 100%").
func TestStandingsCountOnlyWhoIsStrictlyBelow(t *testing.T) {
	p := PromoStanding([]float64{0, 0, 0, 0}, 0).(*OMap)
	if p.I("below") != 0 || p.I("tied") != 3 || p.I("rank") != 1 {
		t.Fatalf("all tied: below %v tied %v rank %v", p.V("below"), p.V("tied"), p.V("rank"))
	}
	p = PromoStanding([]float64{1.5, 3, 3, 0.2, 7}, 3).(*OMap)
	if p.I("below") != 2 || p.I("tied") != 1 || p.I("rank") != 2 {
		t.Fatalf("mixed: below %v tied %v rank %v", p.V("below"), p.V("tied"), p.V("rank"))
	}
	m := MadridStanding([]float64{0, 0, 2, 5}, 0)
	if m.I("below") != 0 || m.I("rank") != 3 {
		t.Fatalf("madrid: below %v rank %v", m.V("below"), m.V("rank"))
	}
}

// Still in the Cursus, by state as the access rule (never the black hole date): a Cursus ended puts you out unless you are
// Alumni or Transcender; an erased account (3b3- login) is out; frozen and a future black hole are still in.
func TestStillIn(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	row := func(grade, bh, login string, alumni bool) map[string]any {
		return map[string]any{"grade": grade, "end_at": bh, "user": map[string]any{"login": login, "alumni?": alumni, "active?": false}}
	}
	ended := row("Learner", "2026-11-01T00:00:00.000Z", "ana", false)
	ended["user"].(map[string]any)["active?"] = true
	for _, c := range []struct {
		name string
		r    map[string]any
		want bool
	}{
		{"frozen: no end, not active (mcaro-ro's case)", row("Learner", "", "ana", false), true},
		{"black hole ahead", row("Learner", "2027-01-01T00:00:00.000Z", "ana", false), true},
		{"black hole past", row("Learner", "2026-11-01T00:00:00.000Z", "ana", false), false},
		{"transcender past", row("Transcender", "2026-11-01T00:00:00.000Z", "ana", false), true},
		{"alumni past", row("Learner", "2026-11-01T00:00:00.000Z", "ana", true), true},
		{"erased", row("Learner", "", "3b3-123456", false), false},
		{"no user", map[string]any{"grade": "Learner"}, true},
		{"ended but still active (owner, 2026-12-15)", ended, true},
	} {
		if got := StillIn(c.r, now); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
