package core

import (
	"fmt"
	"testing"
	"time"
)

// The end of a sale (owner, 2026-12-02), two ways shown side by side: the last booking that still paid the corrector
// double, to the minute; and the owner's way, the last day an evaluation under an hour still paid double, with at least
// ten of them that day. Evaluations booked after the end pay single; long ones booked before still pay double later.
func TestSaleEnd(t *testing.T) {
	at := func(s string) time.Time { v, _ := time.ParseInLocation("2006-01-02 15:04", s, Madrid); return v }
	var samples []SaleSample
	add := func(n int, booked, earned string, dur float64, sum float64) {
		for range n {
			samples = append(samples, SaleSample{Booked: at(booked), Earned: at(earned), Duration: dur, Sum: sum})
		}
	}
	add(12, "2026-10-03 10:00", "2026-10-03 11:00", 1800, 2) // short ones, the day before the end
	add(11, "2026-10-04 09:00", "2026-10-04 10:00", 900, 2)  // short ones on the last day
	add(1, "2026-10-04 18:12", "2026-10-09 15:00", 5400, 2)  // the last booking that paid double: a long one, earned days later
	add(3, "2026-10-05 08:00", "2026-10-05 09:00", 900, 2)   // a few slips paid double after the end: left aside, too few for a day
	add(20, "2026-10-04 18:30", "2026-10-04 19:30", 1800, 1) // booked after the end: single
	got := fmt.Sprint(SaleEnd(samples))
	want := "map[booked_end:2026-10-04 18:12 samples:47 short_end:2026-10-04 short_n:11]"
	if got != want {
		t.Fatalf("SaleEnd = %s, want %s", got, want)
	}
	if SaleEnd(nil) != nil {
		t.Fatal("no samples: nothing to say")
	}
}

func TestPoolStartsFromTheOwnersNotices(t *testing.T) {
	s := PoolStarts()
	if len(s) < 3 || s[len(s)-1].In(Madrid).Format("2006-01-02 15:04") != "2026-11-22 12:37" {
		t.Fatalf("starts %v", s)
	}
}

// Each sale the intra announced matched with the one the refunds show (its start within three days): an ended one gives
// the window its end is read in (three days each side of its last refund day), the one going on says so.
func TestSaleWindows(t *testing.T) {
	at := func(s string) time.Time { v, _ := time.ParseInLocation("2006-01-02 15:04", s, Madrid); return v }
	pool := map[string]any{"state": "sale", "sale": map[string]any{"start": "2026-11-22", "end": "2026-12-02"},
		"sales": []any{map[string]any{"start": "2026-06-02", "end": "2026-06-23"}, map[string]any{"start": "2026-09-07", "end": "2026-10-04"}, map[string]any{"start": "2026-11-22", "end": "2026-12-02"}}}
	got := fmt.Sprint(SaleWindows(pool, []time.Time{at("2026-03-01 10:00"), at("2026-06-01 20:48"), at("2026-09-06 21:51"), at("2026-11-22 12:37")}))
	want := "[{2026-11-22 12:37  true} {2026-09-06 21:51 2026-10-04 false} {2026-06-01 20:48 2026-06-23 false}]" // newest first; one the refunds never showed is left out
	if got != want {
		t.Fatalf("SaleWindows = %s, want %s", got, want)
	}
}
