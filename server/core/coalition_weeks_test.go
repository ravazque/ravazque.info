package core

import (
	"testing"
	"time"
)

// The coalitions' points by week (owner, 2026-12-03): the score of each, kept the first time the bloc is read in a week
// (from Monday 00:00 in Madrid), thirteen weeks at most; a week already kept is not taken again.
func TestCoalitionWeeks(t *testing.T) {
	bloc := func(a, b float64) Raw {
		return Raw{"coalitions": []any{map[string]any{"name": "Zefiria", "score": a}, map[string]any{"name": "Tiamant", "score": b}}}
	}
	mon := time.Date(2026, 11, 30, 0, 5, 0, 0, Madrid)
	got, changed := CoalitionWeeks(nil, bloc(100, 90), mon)
	if !changed || string(got) != `[{"from":"2026-11-30","scores":{"Tiamant":90,"Zefiria":100}}]` {
		t.Fatalf("first %v %s", changed, got)
	}
	if again, changed := CoalitionWeeks(got, bloc(150, 95), mon.Add(3*time.Hour)); changed || string(again) != string(got) {
		t.Fatalf("same week taken again: %s", again)
	}
	next, _ := CoalitionWeeks(got, bloc(400, 300), mon.AddDate(0, 0, 7).Add(-10*time.Minute)) // Sunday 23:55 still the week before
	if string(next) != string(got) {
		t.Fatalf("Sunday counted as Monday: %s", next)
	}
	next, _ = CoalitionWeeks(got, bloc(400, 300), mon.AddDate(0, 0, 7))
	if string(next) != `[{"from":"2026-11-30","scores":{"Tiamant":90,"Zefiria":100}},{"from":"2026-12-07","scores":{"Tiamant":300,"Zefiria":400}}]` {
		t.Fatalf("second %s", next)
	}
	if _, changed := CoalitionWeeks(got, Raw{}, mon.AddDate(0, 0, 7)); changed {
		t.Fatal("kept a week from an empty bloc")
	}
	// a week first read after its Monday (a start mid-week) says so: its scores aren't that Monday's (review 2026-12-04)
	if late, _ := CoalitionWeeks(nil, bloc(100, 90), mon.AddDate(0, 0, 2)); string(late) != `[{"from":"2026-11-30","late":true,"scores":{"Tiamant":90,"Zefiria":100}}]` {
		t.Fatalf("late %s", late)
	}
	var many []byte
	for i := range 15 {
		many, _ = CoalitionWeeks(many, bloc(float64(i), 0), mon.AddDate(0, 0, 7*i))
	}
	if w := ParseWeeks(many); len(w) != 13 || w[0]["from"] != "2026-12-14" {
		t.Fatalf("kept %d, first %v", len(w), w[0]["from"])
	}
}
