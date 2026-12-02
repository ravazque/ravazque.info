package core

import (
	"encoding/json"
	"sort"
	"time"
)

// SaleSample: one evaluation around a sale's end, as its corrector was paid for it: when it was booked and when the
// points came, how long the evaluation is, and the points (2 during a sale, 1 otherwise). Nobody's id or login.
type SaleSample struct {
	Booked, Earned time.Time
	Duration       float64 // seconds
	Sum            float64
}

// saleShortDay: enough evaluations under an hour paid double on one day to call it a day of the sale (owner, 2026-12-02).
const saleShortDay = 10

// saleRun: bookings in a row paid single that mark a sale over.
const saleRun = 5

// SaleEnd tells a sale's end two ways (owner, 2026-12-02): the last booking that still paid its corrector double (the
// sale counts from the booking; a long evaluation booked before the end pays double days later), and the owner's way,
// the last day on which at least saleShortDay evaluations under an hour paid double. Nil without samples.
func SaleEnd(samples []SaleSample) map[string]any {
	if len(samples) == 0 {
		return nil
	}
	// the end: the last booking paid double before the first run of saleRun bookings paid single (a slip paid double after
	// it is left aside); with no such run (the sale going on), the last booking paid double
	byBooking := append([]SaleSample(nil), samples...)
	sort.SliceStable(byBooking, func(i, j int) bool { return byBooking[i].Booked.Before(byBooking[j].Booked) })
	cut := len(byBooking)
	for i := 0; i+saleRun <= len(byBooking); i++ {
		run := true
		for _, s := range byBooking[i : i+saleRun] {
			run = run && s.Sum < 2
		}
		if run {
			cut = i
			break
		}
	}
	var last time.Time
	for _, s := range byBooking[:cut] {
		if s.Sum >= 2 && s.Booked.After(last) {
			last = s.Booked
		}
	}
	short := map[string]int{}
	for _, s := range samples {
		if s.Sum >= 2 && s.Duration > 0 && s.Duration < 3600 {
			short[s.Earned.In(Madrid).Format("2006-01-02")]++
		}
	}
	out := map[string]any{"samples": len(samples), "booked_end": nil, "short_end": nil, "short_n": 0}
	if !last.IsZero() {
		out["booked_end"] = last.In(Madrid).Format("2006-01-02 15:04")
	}
	days := make([]string, 0, len(short))
	for d, n := range short {
		if n >= saleShortDay {
			days = append(days, d)
		}
	}
	sort.Strings(days)
	if len(days) > 0 {
		d := days[len(days)-1]
		out["short_end"], out["short_n"] = d, short[d]
	}
	return out
}

// PoolStarts: when the sales began (data/pool_sales.json, the intra's notices), oldest first.
func PoolStarts() []time.Time {
	b, err := Data.ReadFile("data/pool_sales.json")
	var v struct{ Starts []string }
	if err != nil || json.Unmarshal(b, &v) != nil {
		return nil
	}
	var out []time.Time
	for _, s := range v.Starts {
		if t, err := time.ParseInLocation("2006-01-02 15:04", s, Madrid); err == nil {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

// SaleWindow: an announced sale (Start, Madrid time) and the last day the refunds show it (RefundEnd), or that it is
// still going.
type SaleWindow struct {
	Start     string
	RefundEnd string
	Ongoing   bool
}

// SaleWindows matches each announced start with the sale the refunds show (its first refund day within three days),
// newest first; one the refunds never showed is left out.
func SaleWindows(pool map[string]any, starts []time.Time) []SaleWindow {
	day := func(s string) time.Time { t, _ := time.ParseInLocation("2006-01-02", s, Madrid); return t }
	var going string
	if pool["state"] == "sale" {
		going, _ = pool["sale"].(map[string]any)["start"].(string)
	}
	var out []SaleWindow
	for i := len(starts) - 1; i >= 0; i-- {
		s := starts[i]
		for _, x := range List(pool, "sales") {
			r, _ := x.(map[string]any)
			first, _ := r["start"].(string)
			if d := day(first).Sub(time.Date(s.In(Madrid).Year(), s.In(Madrid).Month(), s.In(Madrid).Day(), 0, 0, 0, 0, Madrid)); d < 0 || d > 3*24*time.Hour {
				continue
			}
			w := SaleWindow{Start: s.In(Madrid).Format("2006-01-02 15:04")}
			if first == going {
				w.Ongoing = true
			} else {
				w.RefundEnd, _ = r["end"].(string)
			}
			out = append(out, w)
			break
		}
	}
	return out
}
