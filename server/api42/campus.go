package api42

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"ravazque.info/server/core"
)

// MadridCampus is 42 Madrid Fundación Telefónica's campus id.
const MadridCampus = 22

// Pages folds every page of a list, sorted by id (pages that don't overlap while the list changes), with `workers`
// requests at a time: the limiter hands each one to whichever app has a slot, so more apps go faster. gate runs before
// every request (the campus job's pace and its reserve for people signing in); its error stops the whole list.
func (c *Client) Pages(ctx context.Context, path string, params url.Values, workers int, gate func(context.Context) error, fold func([]any)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	get := func(page int) ([]any, int, error) {
		if err := gate(ctx); err != nil {
			return nil, 0, err
		}
		p := url.Values{}
		for k, v := range params {
			p[k] = v
		}
		p.Set("sort", "id")
		p.Set("page[size]", strconv.Itoa(pageSize))
		p.Set("page[number]", strconv.Itoa(page))
		r, body, err := c.do(ctx, path, p, "")
		if err != nil {
			return nil, 0, err
		}
		var batch []any
		if err := json.Unmarshal(body, &batch); err != nil {
			return nil, 0, &Error{r.StatusCode, path}
		}
		total, _ := strconv.Atoi(r.Header.Get("X-Total"))
		return batch, total, nil
	}
	// a page the client gave up on after its own retries (a timeout, a run of 5xx) is asked twice more, a while apart:
	// one bad answer in ~1,770 must not end the whole count
	getAgain := func(page int) ([]any, int, error) {
		for try := 0; ; try++ {
			batch, total, err := get(page)
			var e *Error
			if err == nil || try == 2 || !errors.As(err, &e) || (e.Status != 0 && e.Status != 429 && e.Status < 500) {
				return batch, total, err
			}
			if err := c.sleep(ctx, 30*time.Second); err != nil {
				return nil, 0, err
			}
		}
	}
	first, total, err := getAgain(1)
	if err != nil {
		return err
	}
	fold(first)
	if total == 0 { // no total in the answer: one page after another until a short one
		for page, batch := 2, first; len(batch) == pageSize; page++ {
			if batch, _, err = getAgain(page); err != nil {
				return err
			}
			fold(batch)
		}
		return nil
	}
	next := make(chan int)
	var wg sync.WaitGroup
	var once sync.Once
	var failed error
	for range max(workers, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for page := range next {
				batch, _, err := getAgain(page)
				if err != nil {
					once.Do(func() { failed = err; cancel() })
					return
				}
				fold(batch)
			}
		}()
	}
	pages := (total + pageSize - 1) / pageSize
feed:
	for page := 2; page <= pages; page++ {
		select {
		case next <- page:
		case <-ctx.Done():
			break feed
		}
	}
	close(next)
	wg.Wait()
	if failed != nil {
		return failed
	}
	return ctx.Err()
}

type list struct {
	path   string
	params url.Values
	fold   func([]any)
}

// lists folds several lists at once; the first error stops them all.
func lists(ctx context.Context, c *Client, workers int, gate func(context.Context) error, ls []list) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errs := make([]error, len(ls))
	var wg sync.WaitGroup
	for i, l := range ls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if errs[i] = c.Pages(ctx, l.path, l.params, workers, gate, l.fold); errs[i] != nil {
				cancel()
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
	}
	return ctx.Err()
}

// Campus reads the three campus-wide lists of 42 Madrid's 42cursus (enrolments, project attempts, evaluations) at once
// and folds them into count: ~1,770 requests in all (2026-11-25).
func Campus(ctx context.Context, c *Client, count *core.CampusCount, workers int, gate func(context.Context) error) error {
	ctx = Patient(ctx) // hours of requests: a dropped connection is waited out
	campus, cursus := strconv.Itoa(MadridCampus), strconv.Itoa(core.MainCursus)
	return lists(ctx, c, workers, gate, []list{
		{"/v2/cursus/" + cursus + "/cursus_users", url.Values{"filter[campus_id]": {campus}}, count.People},
		{"/v2/projects_users", url.Values{"filter[campus]": {campus}, "filter[cursus]": {cursus}}, count.Attempts},
		{"/v2/scale_teams", url.Values{"filter[campus_id]": {campus}, "filter[cursus_id]": {cursus}}, count.Evaluations},
	})
}

// Piscine reads the C Piscine of 42 Madrid: its projects' ids (the API's cursus filter on attempts lets other cursus
// through, the project filter doesn't), then everyone who did it, their attempts and the Piscine's evaluations:
// ~2,700 requests (2026-11-25: 48 + 844 + 1,808).
func Piscine(ctx context.Context, c *Client, count *core.PiscineCount, workers int, gate func(context.Context) error) error {
	ctx = Patient(ctx) // hours of requests: a dropped connection is waited out
	campus, cursus := strconv.Itoa(MadridCampus), strconv.Itoa(core.PiscineCursus)
	var ids []string
	err := c.Pages(ctx, "/v2/cursus/"+cursus+"/projects", nil, 1, gate, func(batch []any) {
		for _, x := range batch {
			p, _ := x.(map[string]any)
			if slug := core.Str(p, "slug"); strings.HasPrefix(slug, "c-piscine-") && !strings.Contains(slug, "checkpoint") {
				ids = append(ids, strconv.Itoa(int(core.Num(p, "id"))))
			}
		}
	})
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return &Error{0, "/v2/cursus/" + cursus + "/projects"}
	}
	return lists(ctx, c, workers, gate, []list{
		{"/v2/cursus/" + cursus + "/cursus_users", url.Values{"filter[campus_id]": {campus}}, count.People},
		{"/v2/projects_users", url.Values{"filter[campus]": {campus}, "filter[project_id]": {strings.Join(ids, ",")}}, count.Attempts},
		{"/v2/scale_teams", url.Values{"filter[campus_id]": {campus}, "filter[cursus_id]": {cursus}}, count.Evaluations},
	})
}

// PiscineEnded tells whether a C Piscine of 42 Madrid ended between from and to: one request, its enrolments by end_at
// (everyone of a Piscine ends it the same day; measured 2026-11-26: range[end_at] filters them).
func PiscineEnded(ctx context.Context, c *Client, gate func(context.Context) error, from, to time.Time) (bool, error) {
	if err := gate(ctx); err != nil {
		return false, err
	}
	path := "/v2/cursus/" + strconv.Itoa(core.PiscineCursus) + "/cursus_users"
	r, body, err := c.do(ctx, path, url.Values{"filter[campus_id]": {strconv.Itoa(MadridCampus)}, "page[size]": {"1"},
		"range[end_at]": {from.UTC().Format(time.RFC3339) + "," + to.UTC().Format(time.RFC3339)}}, "")
	if err != nil {
		return false, err
	}
	var rows []any
	if err := json.Unmarshal(body, &rows); err != nil {
		return false, &Error{r.StatusCode, path}
	}
	return len(rows) > 0, nil
}

// Pool reads everyone in 42 Madrid's 42cursus, then each one's pool rows (gifts to the evaluation points pool and
// refunds during its sales; both reasons in one filter): one request per person, ~2,600 in all.
func Pool(ctx context.Context, c *Client, count *core.PoolCount, workers int, gate func(context.Context) error) error {
	ctx = Patient(ctx) // hours of requests: a dropped connection is waited out
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if err := c.Pages(ctx, "/v2/cursus/"+strconv.Itoa(core.MainCursus)+"/cursus_users", url.Values{"filter[campus_id]": {strconv.Itoa(MadridCampus)}}, workers, gate, count.People); err != nil {
		return err
	}
	ids := make(chan int)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for range max(workers, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range ids {
				err := c.Pages(ctx, "/v2/users/"+strconv.Itoa(id)+"/correction_point_historics",
					url.Values{"filter[reason]": {core.PoolDonation + "," + core.PoolRefund}}, 1, gate, func(b []any) { count.Rows(id, b) })
				var e *Error
				if errors.As(err, &e) && (e.Status == 403 || e.Status == 404) {
					count.Missing()
				} else if err != nil {
					errs <- err
					return
				}
			}
		}()
	}
feed:
	for _, id := range count.IDs() {
		select {
		case ids <- id:
		case err := <-errs:
			cancel()
			close(ids)
			wg.Wait()
			return err
		case <-ctx.Done():
			break feed
		}
	}
	close(ids)
	wg.Wait()
	select {
	case err := <-errs:
		return err
	default:
		return ctx.Err()
	}
}

// SaleSamples reads what tells a sale's end (owner, 2026-12-02): the evaluations booked at 42 Madrid between from and to
// (Cursus, the booking time and the evaluation's length), then each one's corrector's points of those days and six more
// (a long one booked before the end is paid later), joined by evaluation. Ids and logins only while it reads: the
// samples carry times, lengths and points.
func SaleSamples(ctx context.Context, c *Client, workers int, gate func(context.Context) error, from, to time.Time) ([]core.SaleSample, error) {
	ctx = Patient(ctx)
	type booking struct {
		at       time.Time
		duration float64
	}
	var mu sync.Mutex
	booked, correctors := map[int]booking{}, map[int]bool{}
	span := from.UTC().Format(time.RFC3339) + "," + to.UTC().Format(time.RFC3339)
	err := c.Pages(ctx, "/v2/scale_teams", url.Values{"filter[campus_id]": {strconv.Itoa(MadridCampus)}, "filter[cursus_id]": {strconv.Itoa(core.MainCursus)},
		"range[created_at]": {span}}, workers, gate, func(batch []any) {
		mu.Lock()
		defer mu.Unlock()
		for _, x := range batch {
			st, _ := x.(map[string]any)
			corrector, _ := st["corrector"].(map[string]any) // "invisible" for one not yet held: no points to read
			if st == nil || corrector == nil {
				continue
			}
			booked[int(core.Num(st, "id"))] = booking{core.TS(core.Str(st, "created_at")), core.Num(core.Obj(st, "scale"), "duration")}
			correctors[int(core.Num(corrector, "id"))] = true
		}
	})
	if err != nil {
		return nil, err
	}
	var out []core.SaleSample
	paid := from.UTC().Format(time.RFC3339) + "," + to.AddDate(0, 0, 6).UTC().Format(time.RFC3339)
	for id := range correctors {
		err := c.Pages(ctx, "/v2/users/"+strconv.Itoa(id)+"/correction_point_historics", url.Values{"filter[reason]": {core.PoolEarning}, "range[created_at]": {paid}},
			1, gate, func(batch []any) {
				for _, x := range batch {
					r, _ := x.(map[string]any)
					if b, ok := booked[int(core.Num(r, "scale_team_id"))]; ok {
						out = append(out, core.SaleSample{Booked: b.at, Earned: core.TS(core.Str(r, "created_at")), Duration: b.duration, Sum: core.Num(r, "sum")})
					}
				}
			})
		var e *Error
		if errors.As(err, &e) && (e.Status == 403 || e.Status == 404) {
			continue // an account closed since
		} else if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// SaleEnds: each announced sale (core.PoolStarts) with its end told two ways from the bookings around its last refund
// day (core.SaleEnd), newest first; the one going on says so. On an error it gives what it has with the error.
func SaleEnds(ctx context.Context, c *Client, workers int, gate func(context.Context) error, pool map[string]any) ([]any, error) {
	var out []any
	for _, w := range core.SaleWindows(pool, core.PoolStarts()) {
		e := map[string]any{"start": w.Start, "ongoing": w.Ongoing}
		if !w.Ongoing {
			end, err := time.ParseInLocation("2006-01-02", w.RefundEnd, core.Madrid)
			if err != nil {
				continue
			}
			samples, err := SaleSamples(ctx, c, workers, gate, end.AddDate(0, 0, -3), end.AddDate(0, 0, 4))
			if err != nil {
				return out, err
			}
			e["refund_end"] = w.RefundEnd
			for k, v := range core.SaleEnd(samples) {
				e[k] = v
			}
		}
		out = append(out, e)
	}
	return out, nil
}
