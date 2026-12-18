package core

import (
	"sort"
	"time"
)

// The light summary behind the simple profile («Lo próximo», owner 2026-11-29): what about ten requests tell
// (api42.ExtractNow), never a total over a history it did not read. Nobody else appears in it: an evaluation ahead
// keeps its time, your side and the project.

// What ExtractNow asks for, in days back (ahead: forward).
const (
	NowLocationDays = 15 // the bonus's week, and the week before it to tell whether a logout should have earned it
	NowScoreDays    = 15
	NowPointDays    = 14
	NowAheadDays    = 30
)

const earning = "Earning after defense"

// PoolEarning: the reason of a corrector's points for an evaluation (2 during a sale, 1 otherwise).
const PoolEarning = earning

// Now builds the summary from ExtractNow's lists; bloc (the Madrid coalitions, may be nil) gives the coalition's place.
func Now(d Raw, bloc Raw, now time.Time) *OMap {
	u := Obj(d, "user")
	main := mainCursus(u)
	cursus, quests, projects := []any{}, []any{}, []any{}
	for _, c := range Objs(u, "cursus_users") {
		cursus = append(cursus, M("name", Str(Obj(c, "cursus"), "name"), "grade", nilIfEmpty(c, "grade"), "level", c["level"]))
	}
	for _, q := range Objs(d, "quests_users") {
		quests = append(quests, M("name", Str(Obj(q, "quest"), "name"), "validated", fmtT(tsAny(q["validated_at"]))))
	}
	names := map[float64]any{}
	pus := Objs(d, "projects_users")
	if _, ok := d["projects_users"]; !ok { // the user's own list, when read apart
		pus = Objs(u, "projects_users")
	}
	for _, p := range pus {
		pr := Obj(p, "project")
		names[Num(pr, "id")] = pr["name"]
		projects = append(projects, M("id", pr["id"], "name", pr["name"], "slug", pr["slug"], "status", p["status"], "validated", p["validated?"],
			"mark", p["final_mark"], "marked", fmtT(tsAny(p["marked_at"])), "occurrence", p["occurrence"], "attempts", []any{}))
	}

	var coalition any
	if c := MainCoalition(Objs(d, "coalitions")); c != nil {
		e := M("name", c["name"], "slug", c["slug"], "color", c["color"], "score", nil, "place", nil, "of", nil)
		for _, cu := range Objs(d, "coalitions_users") {
			if cu["coalition_id"] == c["id"] {
				e.Set("score", cu["score"])
			}
		}
		if bc := Objs(bloc, "coalitions"); len(bc) > 0 {
			sort.SliceStable(bc, func(i, j int) bool { return Num(bc[i], "score") > Num(bc[j], "score") })
			for i, x := range bc {
				if x["id"] == c["id"] {
					e.Set("place", i+1)
					e.Set("of", len(bc))
				}
			}
		}
		coalition = e
	}

	ahead := []*OMap{}
	for _, side := range []struct{ key, role string }{{"ahead_corrector", "corrector"}, {"ahead_corrected", "corrected"}} {
		for _, st := range Objs(d, side.key) {
			if at := tsAny(st["begin_at"]); at.After(now) && !at.After(now.AddDate(0, 0, NowAheadDays)) {
				ahead = append(ahead, M("at", fmtT(at), "at_ms", msT(at), "role", side.role, "project", names[Num(Obj(st, "team"), "project_id")]))
			}
		}
	}
	sort.SliceStable(ahead, func(i, j int) bool { return ahead[i].V("at_ms").(int64) < ahead[j].V("at_ms").(int64) })

	// the last whole week, Monday to Sunday in Madrid: the weekly campus count's own week, to stand beside it
	given, doubles, inWeek, to := 0, 0, 0, weekStart(now)
	from := to.AddDate(0, 0, -7)
	var sale time.Time
	for _, r := range Objs(d, "correction_points") {
		at := tsAny(r["created_at"])
		switch Str(r, "reason") {
		case earning:
			if at.After(now.Add(-week)) {
				given++
			}
			if !at.Before(from) && at.Before(to) {
				inWeek++
			}
			if Num(r, "sum") >= 2 && at.After(now.Add(-3*24*time.Hour)) { // sales double what an evaluation earns
				doubles++
			}
		case PoolRefund:
			if at.After(sale) {
				sale = at
			}
		}
	}

	locations, scores := Objs(d, "locations"), Objs(d, "coalition_scores")
	return M("generated", pyISO(now),
		"profile", M("login", u["login"], "name", u["displayname"], "level", main["level"], "grade", main["grade"], "wallet", u["wallet"],
			"correction_point", u["correction_point"], "on_campus", truthy(u["location"]), "kind", string(ProfileKind(u, now))),
		"extras", M("cursus", cursus, "quests", quests),
		"projects", projects,
		"coalition", coalition,
		"bonus", LogtimeBonus(BonusWindow(locations, scores, now), now),
		"bonus_paused", bonusPaused(locations, scores, now),
		"ahead", ahead,
		"points", M("given_7d", given, "given_week", inWeek, "week_from", from.Format("2006-01-02"), "doubles_3d", doubles, "sale_at", fmtT(sale)))
}

// bonusPaused: a logout of the last eight days had the 50 h (half an hour over, for the rounding seen in the awards)
// and no bonus in the week before it nor within the hour after; 42 switched it off from 2025-05 to 2026-10.
func bonusPaused(locations, scores []Raw, now time.Time) bool {
	var ss []span
	for _, l := range locations {
		if b, e := tsAny(l["begin_at"]), tsAny(l["end_at"]); !b.IsZero() && !e.IsZero() {
			ss = append(ss, span{b, e})
		}
	}
	tier := bonusTiers[0]
	var awards []time.Time
	for _, s := range scores {
		if Str(s, "scoreable_type") == "Location" && Num(s, "calculation_id") == float64(tier.calc) {
			awards = append(awards, tsAny(s["created_at"]))
		}
	}
	for _, x := range ss {
		e := x.e
		if e.Before(now.AddDate(0, 0, -8)) || e.After(now.Add(-time.Hour)) {
			continue
		}
		h := 0.0
		for _, y := range ss {
			h += max(0, totalSeconds(minT(y.e, e).Sub(maxT(y.b, e.Add(-week)))))
		}
		if h/3600 < float64(tier.hours)+0.5 {
			continue
		}
		owed := true
		for _, a := range awards {
			if !a.Before(e.Add(-week)) && !a.After(e.Add(time.Hour)) {
				owed = false
			}
		}
		if owed {
			return true
		}
	}
	return false
}

// NowFromReport: the same summary from a period of a saved report (make dev's profiles, never extracted again), without
// the evaluations ahead or the recent points the report does not keep apart.
func NowFromReport(rep *OMap, bloc Raw, now time.Time) *OMap {
	p, x := rep.Obj("profile"), rep.Obj("extras")
	cursus, quests, projects := []any{}, []any{}, []any{}
	var level, grade any
	for _, c := range x.Os("cursus") {
		cursus = append(cursus, M("name", c.V("name"), "grade", c.V("grade"), "level", c.V("level")))
		if c.S("name") == "42cursus" {
			level, grade = c.V("level"), c.V("grade")
		}
	}
	for _, q := range x.Os("quests") {
		quests = append(quests, M("name", q.V("name"), "validated", q.V("validated")))
	}
	for _, pr := range rep.Os("projects") {
		projects = append(projects, M("id", pr.V("id"), "name", pr.V("name"), "slug", pr.V("slug"), "status", pr.V("status"), "validated", pr.V("validated"),
			"mark", pr.V("mark"), "marked", pr.V("marked"), "occurrence", pr.V("occurrence"), "attempts", pr.V("attempts")))
	}
	var coalition any
	if c := p.Obj("coalition"); c != nil && c.S("name") != "" {
		e := M("name", c.V("name"), "slug", nil, "color", c.V("color"), "score", c.V("score"), "place", nil, "of", nil)
		if bc := Objs(bloc, "coalitions"); len(bc) > 0 {
			sort.SliceStable(bc, func(i, j int) bool { return Num(bc[i], "score") > Num(bc[j], "score") })
			for i, b := range bc {
				if Str(b, "name") == c.S("name") {
					e.Set("place", i+1)
					e.Set("of", len(bc))
				}
			}
		}
		coalition = e
	}
	w := rep.Obj("logtime_bonus")
	return M("generated", pyISO(now),
		"profile", M("login", p.V("login"), "name", p.V("name"), "level", level, "grade", grade, "wallet", p.V("wallet"),
			"correction_point", p.V("correction_point"), "on_campus", w.B("open"), "kind", nil),
		"extras", M("cursus", cursus, "quests", quests),
		"projects", projects,
		"coalition", coalition,
		"bonus", LogtimeBonus(w, now),
		"bonus_paused", false,
		"ahead", []any{},
		"points", nil)
}
