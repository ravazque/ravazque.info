package api42

import (
	"context"
	"net/url"
	"strconv"
	"sync"
	"time"

	"ravazque.info/server/core"
)

// ExtractNow reads what the simple profile needs, about ten requests: the user (cursus, whether they are on campus),
// their projects, the coalition and its recent scores, the last days' sessions, the evaluations ahead on both sides, the recent
// correction points and the quests. core.Now filters every range again.
func ExtractNow(ctx context.Context, c *Client, uid int, now time.Time) (core.Raw, error) {
	id := "/v2/users/" + strconv.Itoa(uid)
	user, err := c.Get(ctx, id, nil)
	if err != nil {
		return nil, err
	}
	if ok, reason := core.Access(user.(raw), now); !ok && !c.AnyAccount {
		return nil, core.AccessRefused{Reason: reason}
	}
	span := func(from, to time.Time) string {
		return from.UTC().Format(time.RFC3339) + "," + to.UTC().Format(time.RFC3339)
	}
	back := func(days int) string { return span(now.AddDate(0, 0, -days), now) }
	d := raw{"user": user}
	var mu sync.Mutex
	g := &group{}
	get := func(key, path string, params url.Values) {
		g.Go(func() error {
			v, err := c.GetAll(ctx, path, params)
			mu.Lock()
			d[key] = v
			mu.Unlock()
			return err
		})
	}
	g.Go(func() error {
		v, err := c.Get(ctx, id+"/coalitions", nil)
		mu.Lock()
		d["coalitions"] = v
		mu.Unlock()
		return err
	})
	get("coalitions_users", id+"/coalitions_users", nil)
	get("projects_users", id+"/projects_users", nil)
	get("locations", id+"/locations", vals("range[begin_at]", back(core.NowLocationDays)))
	ahead := vals("range[begin_at]", span(now, now.AddDate(0, 0, core.NowAheadDays)))
	get("ahead_corrector", id+"/scale_teams/as_corrector", ahead)
	get("ahead_corrected", id+"/scale_teams/as_corrected", ahead)
	get("correction_points", id+"/correction_point_historics", vals("range[created_at]", back(core.NowPointDays)))
	get("quests_users", id+"/quests_users", nil)
	if err := g.Wait(); err != nil {
		return nil, err
	}
	d["coalition_scores"] = []any{} // the main coalition's: the logtime bonus
	if mc := core.MainCoalition(core.Objs(d, "coalitions")); mc != nil {
		for _, cu := range core.Objs(d, "coalitions_users") {
			if cu["coalition_id"] == mc["id"] {
				// newest first, one page: the API ignores a range here (170 rows for a range of 15 days, measured)
				if d["coalition_scores"], err = c.Get(ctx, "/v2/coalitions_users/"+idStr(cu["id"])+"/scores", vals("sort", "-created_at", "page[size]", "100")); err != nil {
					return nil, err
				}
			}
		}
	}
	return d, nil
}

// OnCampus counts who is logged in at 42 Madrid now (a number, nobody kept), at most once per hour: about four
// requests. A failed count waits for the next hour.
func (c *Client) OnCampus(ctx context.Context, now time.Time) (int, error) {
	c.campusMu.Lock()
	defer c.campusMu.Unlock()
	if h := now.Truncate(time.Hour).Unix(); c.campusAt.Swap(h) == h {
		n, _, _ := c.LastOnCampus(now)
		return n, nil
	}
	rows, err := c.GetAll(ctx, "/v2/campus/"+strconv.Itoa(MadridCampus)+"/locations", vals("filter[active]", "true"))
	if err != nil {
		return 0, err
	}
	c.campusNow.Store(int64(len(rows)) + 1)
	return len(rows), nil
}

// LastOnCampus is the last count, whether there is one, and whether it was asked for this hour.
func (c *Client) LastOnCampus(now time.Time) (n int, ok, fresh bool) {
	v := c.campusNow.Load()
	return int(v - 1), v > 0, c.campusAt.Load() == now.Truncate(time.Hour).Unix()
}
