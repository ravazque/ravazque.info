package core

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

// The two correction point reasons that move 42 Madrid's 42cursus evaluation points pool: a student gives points
// above 5 to it, and during the sales that open two days after it fills, booking an evaluation is refunded from it.
const (
	PoolDonation = "Provided points to the pool."
	PoolRefund   = "Refund during sales"
)

type poolDay struct {
	donated, donations, refunded, refunds float64
	donors, refundedPeople                map[int]bool
}

// PoolCount folds everyone's pool rows into totals per Madrid day: no one's rows are kept.
type PoolCount struct {
	mu      sync.Mutex
	optout  map[string]bool
	ids     map[int]bool
	kickoff map[int]time.Time // rows before it are the C Piscine's, whose hucha is its own
	days    map[string]*poolDay
	missing int
}

func NewPoolCount(optout []string) *PoolCount {
	p := &PoolCount{optout: map[string]bool{}, ids: map[int]bool{}, kickoff: map[int]time.Time{}, days: map[string]*poolDay{}}
	for _, l := range optout {
		p.optout[strings.ToLower(l)] = true
	}
	return p
}

// People folds a page of /cursus/21/cursus_users: staff and opted-out students are left out; each one's kickoff is kept.
func (p *PoolCount) People(batch []any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, x := range batch {
		u := Obj(x.(map[string]any), "user")
		if u == nil || Bool(u, "staff?") || p.optout[strings.ToLower(Str(u, "login"))] {
			continue
		}
		id := intOf(u["id"])
		p.ids[id] = true
		p.kickoff[id] = TS(Str(x.(map[string]any), "begin_at"))
	}
}

func (p *PoolCount) IDs() []int {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]int, 0, len(p.ids))
	for id := range p.ids {
		out = append(out, id)
	}
	sort.Ints(out)
	return out
}

// Rows folds a page of one person's /correction_point_historics.
func (p *PoolCount) Rows(uid int, batch []any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, x := range batch {
		r, _ := x.(map[string]any)
		reason := Str(r, "reason")
		if reason != PoolDonation && reason != PoolRefund {
			continue
		}
		at := TS(Str(r, "created_at"))
		if at.Before(p.kickoff[uid]) {
			continue
		}
		day := at.In(Madrid).Format("2006-01-02")
		d := p.days[day]
		if d == nil {
			d = &poolDay{donors: map[int]bool{}, refundedPeople: map[int]bool{}}
			p.days[day] = d
		}
		if reason == PoolDonation {
			d.donated -= Num(r, "sum")
			d.donations++
			d.donors[uid] = true
		} else {
			d.refunded += Num(r, "sum")
			d.refunds++
			d.refundedPeople[uid] = true
		}
	}
}

// Missing counts a person whose history the API would not give (an account closed since).
func (p *PoolCount) Missing() { p.mu.Lock(); p.missing++; p.mu.Unlock() }

// Days: every day's totals, oldest first (devtools keeps them to study the hucha; the site shows PoolSummary).
func (p *PoolCount) Days() []any {
	p.mu.Lock()
	defer p.mu.Unlock()
	keys := make([]string, 0, len(p.days))
	for k := range p.days {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	days := make([]any, len(keys))
	for i, k := range keys {
		d := p.days[k]
		days[i] = M("day", k, "donated", d.donated, "donations", d.donations, "donors", len(d.donors),
			"refunded", d.refunded, "refunds", d.refunds, "refunded_people", len(d.refundedPeople))
	}
	return days
}

// Result: what the campus count keeps, PoolSummary with how many people were read.
func (p *PoolCount) Result(now time.Time) map[string]any {
	p.mu.Lock()
	days := make([]PoolDay, 0, len(p.days))
	for k, d := range p.days {
		days = append(days, PoolDay{k, d.donated, d.refunded})
	}
	people, missing := len(p.ids), p.missing
	p.mu.Unlock()
	sort.Slice(days, func(i, j int) bool { return days[i].Day < days[j].Day })
	s := PoolSummary(days, now)
	s["people"], s["missing"] = people, missing
	return s
}

// PoolDay: one Madrid day's points given to the hucha and refunded from it.
type PoolDay struct {
	Day               string
	Donated, Refunded float64
}

// How a sale shows in the refunds (measured on 42 Madrid 2019–2026, owner's notices 2026-03-22 and 2026-09-06): refund
// days at most poolGap apart, poolSale points in all; one still going (a refund in the last two days) counts from
// poolOpen points on its busiest day. A smaller run is something else, and its refunds still come out of the hucha.
const (
	poolGap    = 3
	poolSale   = 300.0
	poolOpen   = 40.0
	poolCycles = 2  // the capacity and a sale's drain: the last two cycles only (owner, 2026-12-02: sales before them could be stretched by giving points during them; the one going on is cut)
	poolRate   = 28 // days the pace is measured over
)

// PoolSummary infers the hucha from its flows (42 shows neither its level nor its size): the sales, its capacity (the
// net given between a sale's end and the day before it filled, two days before the next sale), how full it is now,
// when it fills at the last four weeks' pace, and last week and the 26 before it.
func PoolSummary(days []PoolDay, now time.Time) map[string]any {
	date := func(s string) time.Time { t, _ := time.ParseInLocation("2006-01-02", s, Madrid); return t }
	str := func(t time.Time) string { return t.Format("2006-01-02") }
	m := now.In(Madrid)
	today := time.Date(m.Year(), m.Month(), m.Day(), 0, 0, 0, 0, Madrid)
	type run struct {
		start, end     time.Time
		refunded, peak float64
	}
	var runs []run
	for _, d := range days {
		if d.Refunded <= 0 {
			continue
		}
		t := date(d.Day)
		if n := len(runs); n > 0 && !t.After(runs[n-1].end.AddDate(0, 0, poolGap)) {
			runs[n-1].end, runs[n-1].refunded, runs[n-1].peak = t, runs[n-1].refunded+d.Refunded, max(runs[n-1].peak, d.Refunded)
		} else {
			runs = append(runs, run{t, t, d.Refunded, d.Refunded})
		}
	}
	var sales []run
	for i, r := range runs {
		open := i == len(runs)-1 && !today.After(r.end.AddDate(0, 0, 2))
		if r.refunded >= poolSale || (open && r.peak >= poolOpen) {
			sales = append(sales, r)
		}
	}
	net := func(from, to time.Time) float64 { // given minus refunded, both days included
		n := 0.0
		for _, d := range days {
			if t := date(d.Day); !t.Before(from) && !t.After(to) {
				n += d.Donated - d.Refunded
			}
		}
		return n
	}
	full := func(r run) time.Time { return r.start.AddDate(0, 0, -2) }
	out := map[string]any{"state": "filling"}
	list, filled := []any{}, []float64{}
	for i, r := range sales {
		row := map[string]any{"start": str(r.start), "end": str(r.end), "full": str(full(r)), "refunded": r.refunded}
		if i > 0 {
			c := net(sales[i-1].end.AddDate(0, 0, 1), full(r))
			row["filled"] = c
			if m := full(r).Month(); m < time.July || m > time.September { // summer kickoffs reset new students' points into it
				filled = append(filled, c)
			}
		}
		list = append(list, row)
	}
	if len(list) > 8 {
		list = list[len(list)-8:]
	}
	out["sales"] = list
	last := -1
	if n := len(sales); n > 0 {
		last = n - 1
		if !today.After(sales[n-1].end.AddDate(0, 0, 2)) { // a sale still going
			r := sales[n-1]
			sale := map[string]any{"start": str(r.start), "end": str(r.end), "full": str(full(r)), "refunded": r.refunded}
			out["state"], out["sale"] = "sale", sale
			last = n - 2
			// it ends once it has paid out about what the last ones did (measured 2024-12 → 2026-09: 761 to 861), at
			// the pace of its whole days so far
			var paid []float64
			for _, p := range sales[max(0, n-1-poolCycles) : n-1] {
				paid = append(paid, p.refunded)
			}
			whole := int(math.Round(today.Sub(r.start).Hours() / 24))
			if so := net(r.start, today.AddDate(0, 0, -1)); len(paid) > 0 && whole > 0 && so < 0 {
				so = -so
				lo, med, hi := spread(paid)
				sale["drain"] = map[string]any{"median": med, "low": lo, "high": hi}
				end := func(c float64) string {
					if so >= c {
						return str(today)
					}
					return str(today.AddDate(0, 0, int(math.Ceil((c-so)/(so/float64(whole))))-1))
				}
				sale["eta_end"] = map[string]any{"early": end(lo), "end": end(med), "late": end(hi)}
			}
		}
	}
	if len(filled) > poolCycles {
		filled = filled[len(filled)-poolCycles:]
	}
	if len(filled) > 0 {
		lo, med, hi := spread(filled)
		c := []float64{lo, hi}
		out["capacity"] = map[string]any{"median": med, "low": lo, "high": hi, "cycles": len(filled)}
		if out["state"] == "filling" && last >= 0 {
			since := sales[last].end
			have := net(since.AddDate(0, 0, 1), today)
			out["since"], out["net"], out["share"] = str(since), have, have/med
			// the pace: the net of the last poolRate days the hucha was filling (sale days left out)
			from, given, n := today.AddDate(0, 0, -poolRate), 0.0, 0
			for t := from; t.Before(today); t = t.AddDate(0, 0, 1) {
				on := false
				for _, r := range sales {
					on = on || (!t.Before(r.start) && !t.After(r.end))
				}
				if !on {
					given += net(t, t)
					n++
				}
			}
			if n > 0 && given > 0 {
				rate := given / float64(n)
				out["rate"] = rate
				eta := func(c float64) string {
					if have >= c {
						return str(today)
					}
					return str(today.AddDate(0, 0, int(math.Ceil((c-have)/rate))))
				}
				out["eta"] = map[string]any{"early": eta(c[0]), "full": eta(med), "late": eta(c[len(c)-1])}
			}
		}
	}
	inSale := func(t time.Time) bool {
		for _, r := range sales {
			if !t.Before(r.start) && !t.After(r.end) {
				return true
			}
		}
		return false
	}
	byDay := map[string]PoolDay{}
	for _, d := range days {
		byDay[d.Day] = d
	}
	mon := weekStart(now)
	week := []any{}
	for i := range 7 {
		t := mon.AddDate(0, 0, i-7)
		d := byDay[str(t)]
		week = append(week, map[string]any{"day": str(t), "donated": d.Donated, "refunded": d.Refunded, "sale": inSale(t)})
	}
	out["week"] = week
	weeks := []any{}
	for k := 26; k >= 1; k-- {
		from := mon.AddDate(0, 0, -7*k)
		g, r := 0.0, 0.0
		for i := range 7 {
			d := byDay[str(from.AddDate(0, 0, i))]
			g, r = g+d.Donated, r+d.Refunded
		}
		weeks = append(weeks, map[string]any{"from": str(from), "donated": g, "refunded": r})
	}
	out["weeks"] = weeks
	return out
}

// spread: the lowest, the median and the highest of xs (not empty).
func spread(xs []float64) (lo, med, hi float64) {
	c := append([]float64(nil), xs...)
	sort.Float64s(c)
	med = c[len(c)/2]
	if len(c)%2 == 0 {
		med = (c[len(c)/2-1] + c[len(c)/2]) / 2
	}
	return c[0], med, c[len(c)-1]
}
