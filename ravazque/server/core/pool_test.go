package core

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestPoolCount(t *testing.T) {
	p := NewPoolCount([]string{"gone"})
	p.People([]any{
		map[string]any{"user": map[string]any{"id": 900001.0, "login": "peer01"}},
		map[string]any{"user": map[string]any{"id": 900002.0, "login": "peer02"}},
		map[string]any{"user": map[string]any{"id": 900003.0, "login": "staff1", "staff?": true}},
		map[string]any{"user": map[string]any{"id": 900004.0, "login": "Gone"}},
	})
	if got := p.IDs(); len(got) != 2 || got[0] != 900001 || got[1] != 900002 {
		t.Fatalf("IDs = %v, want the two students in order", got)
	}
	row := func(reason string, sum float64, at string) any {
		return map[string]any{"reason": reason, "sum": sum, "total": 9.0, "created_at": at}
	}
	p.Rows(900001, []any{
		row(PoolDonation, -10, "2026-09-28T13:25:00.000Z"),
		row(PoolDonation, -5, "2026-09-28T13:25:00.000Z"),
		row(PoolRefund, 1, "2026-09-07T23:30:00.000Z"), // 01:30 on the 8th in Madrid
		row("Earning after defense", 1, "2026-09-28T14:00:00.000Z"),
	})
	p.Rows(900002, []any{
		row(PoolDonation, -1, "2026-09-28T20:00:00.000Z"),
		row(PoolRefund, 1, "2026-09-08T10:00:00.000Z"),
	})
	p.Missing()
	b, _ := json.Marshal(map[string]any{"days": p.Days(), "missing": p.missing, "people": len(p.ids)})
	want := `{"days":[` +
		`{"day":"2026-09-08","donated":0,"donations":0,"donors":0,"refunded":2,"refunds":2,"refunded_people":2},` +
		`{"day":"2026-09-28","donated":16,"donations":3,"donors":2,"refunded":0,"refunds":0,"refunded_people":0}],` +
		`"missing":1,"people":2}`
	if string(b) != want {
		t.Fatalf("Result =\n%s\nwant\n%s", b, want)
	}
}

// The C Piscine has its own hucha and sales: a student's rows from before their 42cursus kickoff are left out.
func TestPoolCountKeepsThe42cursusOnly(t *testing.T) {
	p := NewPoolCount(nil)
	p.People([]any{
		map[string]any{"begin_at": "2026-09-14T07:00:00.000Z", "user": map[string]any{"id": 900001.0, "login": "peer01"}},
		map[string]any{"begin_at": "2099-01-01T07:00:00.000Z", "user": map[string]any{"id": 900002.0, "login": "peer02"}},
	})
	row := func(reason string, sum float64, at string) any {
		return map[string]any{"reason": reason, "sum": sum, "created_at": at}
	}
	p.Rows(900001, []any{
		row(PoolRefund, 1, "2026-08-20T10:00:00.000Z"), // the Piscine's sale
		row(PoolDonation, -3, "2026-09-14T06:59:00.000Z"),
		row(PoolRefund, 1, "2026-09-15T10:00:00.000Z"),
	})
	p.Rows(900002, []any{row(PoolRefund, 1, "2026-09-15T10:00:00.000Z")}) // kickoff still ahead: a pisciner
	b, _ := json.Marshal(p.Days())
	want := `[{"day":"2026-09-15","donated":0,"donations":0,"donors":0,"refunded":1,"refunds":1,"refunded_people":1}]`
	if string(b) != want {
		t.Fatalf("Days =\n%s\nwant\n%s", b, want)
	}
}

// three sales a cycle apart, then a filling hucha: the capacity is the net given between a sale's end and two days
// before the next one starts, the hucha's share is the net given since the last sale.
func TestPoolSummary(t *testing.T) {
	var days []PoolDay
	add := func(day string, donated, refunded float64) { days = append(days, PoolDay{day, donated, refunded}) }
	sale := func(from string, n int) {
		d, _ := time.Parse("2006-01-02", from)
		for i := range n {
			add(d.AddDate(0, 0, i).Format("2006-01-02"), 0, 100)
		}
	}
	sale("2026-01-01", 5)     // ends 01-05
	add("2026-01-10", 400, 0) // net 400 by 01-28 (full: two days before 01-30)
	add("2026-01-20", 410, 10)
	add("2026-01-29", 999, 0)  // the day before the sale: after the hucha was full, not counted
	sale("2026-01-30", 5)      // ends 02-03
	add("2026-02-10", 900, 0)  // net 900
	sale("2026-03-01", 5)      // ends 03-05
	add("2026-03-10", 200, 20) // single small refund day: not a sale
	add("2026-03-20", 220, 0)  // net since 03-05: 400; rate over the last 28 days but the sale: 400/23
	s := PoolSummary(days, time.Date(2026, 3, 24, 4, 0, 0, 0, Madrid))
	got := fmt.Sprintf("%v %v %v %v %v", s["state"], s["net"], s["capacity"], s["eta"], len(s["sales"].([]any)))
	want := "filling 400 map[cycles:2 high:900 low:800 median:850] map[early:2026-04-16 full:2026-04-19 late:2026-04-22] 3"
	if got != want {
		t.Fatalf("summary =\n%s\nwant\n%s", got, want)
	}
	if w := s["week"].([]any); len(w) != 7 || w[0].(map[string]any)["day"] != "2026-03-16" || w[4].(map[string]any)["donated"] != 220.0 {
		t.Fatalf("week = %v", w)
	}
	// during a sale: its start, the day it filled, what it has paid out so far and when it runs dry at its pace
	sale("2026-03-25", 2)
	s = PoolSummary(days, time.Date(2026, 3, 27, 4, 0, 0, 0, Madrid))
	if got := fmt.Sprintf("%v %v", s["state"], s["sale"]); got != "sale map[drain:map[high:500 low:500 median:500] end:2026-03-26 eta_end:map[early:2026-03-29 end:2026-03-29 late:2026-03-29] full:2026-03-23 refunded:200 start:2026-03-25]" {
		t.Fatalf("sale = %s", got)
	}
}

// A hucha that fills in July to September also takes the points of the summer's new students (their kickoff resets
// them): those cycles stay out of its size. A sale ends once it has paid out about what the last ones did.
func TestPoolSummarySummerAndSaleEnd(t *testing.T) {
	var days []PoolDay
	add := func(day string, donated, refunded float64) { days = append(days, PoolDay{day, donated, refunded}) }
	sale := func(from string, n int, each float64) {
		d, _ := time.Parse("2006-01-02", from)
		for i := range n {
			add(d.AddDate(0, 0, i).Format("2006-01-02"), 0, each)
		}
	}
	sale("2025-03-01", 5, 100)
	add("2025-03-10", 800, 0)
	sale("2025-04-01", 5, 100) // filled with 800
	add("2025-05-01", 300, 0)
	sale("2025-08-01", 5, 100) // filled on 07-30 with 300: summer, left out
	add("2025-09-01", 900, 0)
	sale("2025-11-01", 5, 120) // filled with 900, paid out 600
	add("2025-11-10", 700, 0)
	sale("2025-12-01", 3, 100) // filled with 700; three whole days at 100
	add("2025-12-04", 0, 20)   // today, still going
	s := PoolSummary(days, time.Date(2025, 12, 4, 12, 0, 0, 0, Madrid))
	got := fmt.Sprintf("%v %v %v", s["state"], s["capacity"], s["sale"])
	// the last two cycles only (owner, 2026-12-02: earlier sales could be stretched by giving points during them)
	want := "sale map[cycles:2 high:900 low:700 median:800] map[drain:map[high:600 low:500 median:550] end:2025-12-04 eta_end:map[early:2025-12-05 end:2025-12-06 late:2025-12-06] full:2025-11-29 refunded:320 start:2025-12-01]"
	if got != want {
		t.Fatalf("summary =\n%s\nwant\n%s", got, want)
	}
}
