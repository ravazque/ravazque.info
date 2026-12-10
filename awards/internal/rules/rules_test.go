package rules

import (
	"testing"
	"time"

	"ravazque.info/server/core"
)

var now = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func user(campus float64, mut func(u, cu core.Raw)) core.Raw {
	cu := core.Raw{"cursus_id": float64(21), "grade": "Learner", "begin_at": "2024-10-01T08:00:00.000Z", "end_at": nil}
	u := core.Raw{"staff?": false, "alumni?": false, "active?": true,
		"campus_users": []any{core.Raw{"campus_id": campus, "is_primary": true}}, "cursus_users": []any{cu}}
	if mut != nil {
		mut(u, cu)
	}
	return u
}

func TestWho(t *testing.T) {
	cases := []struct {
		name   string
		u      core.Raw
		role   Role
		reason string
	}{
		{"student", user(22, nil), Voter, ""},
		{"other campus", user(1, nil), Refused, "campus"},
		{"pisciner", user(22, func(u, cu core.Raw) { u["cursus_users"] = []any{} }), Refused, "piscine"},
		{"staff", user(22, func(u, cu core.Raw) { u["staff?"] = true }), Viewer, ""},
		{"blackholed", user(22, func(u, cu core.Raw) { cu["end_at"] = "2025-01-01T00:00:00.000Z" }), Voter, ""},
		{"frozen", user(22, func(u, cu core.Raw) { u["active?"] = false }), Voter, ""},
		{"alumni", user(22, func(u, cu core.Raw) { u["alumni?"] = true }), Voter, ""},
	}
	for _, c := range cases {
		role, _, reason := Who(c.u, now)
		if role != c.role || reason != c.reason {
			t.Errorf("%s: got %v %q, want %v %q", c.name, role, reason, c.role, c.reason)
		}
	}
}

func TestPhaseOf(t *testing.T) {
	h := time.Hour
	if p := PhaseOf(now, time.Time{}, now.Add(h)); p != Soon {
		t.Error("unset window", p)
	}
	if p := PhaseOf(now, now.Add(h), now.Add(2*h)); p != Soon {
		t.Error("before", p)
	}
	if p := PhaseOf(now, now, now.Add(h)); p != Open {
		t.Error("at start", p)
	}
	if p := PhaseOf(now, now.Add(-h), now); p != Closed {
		t.Error("at end", p)
	}
}
