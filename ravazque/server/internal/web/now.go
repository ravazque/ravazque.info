package web

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"time"

	"ravazque.info/server/api42"
	"ravazque.info/server/core"
	"ravazque.info/server/internal/app"
)

// The simple profile (owner, 2026-11-29): your light summary, read when you sign in and again on a visit once it is
// over an hour old (about ten requests, kept in memory for two hours), beside 42 Madrid's hourly figures.

const nowKeep = 2 * time.Hour

func nowJobID(uid int) string           { return "now:" + strconv.Itoa(uid) }
func (s *Server) nowKey(uid int) string { return "now:" + s.Store.Digest(uid) }

// enqueueNow starts a light read unless one began in the last minute (a failing one is not retried at every poll) or
// the hourly budget is nearly spent.
func (s *Server) enqueueNow(uid int) bool {
	if s.frozen(uid) || !s.Lim.BudgetOK() || !s.M.Set("now-try:"+s.Store.Digest(uid), []byte("1"), time.Minute, true) {
		return false
	}
	s.NowJobs.Enqueue(nowJobID(uid), uid, 0)
	return true
}

// nowJob is the queued light read; a refusal goes to the status, as an extraction's does.
func (s *Server) nowJob(ctx context.Context, uid int) error {
	now, before := s.now(), s.API.Requests()
	d, err := api42.ExtractNow(ctx, s.API, uid, now)
	n := s.API.Requests() - before
	var refused core.AccessRefused
	switch {
	case errors.As(err, &refused):
		s.Store.SetStatus(uid, app.Status{State: "refused", Message: refused.Reason})
		return nil
	case err != nil:
		slog.Warn("light read failed", "requests", n)
		return err
	}
	slog.Info("light read", "requests", n) // never the user: counts only
	if s.Store.Deleted(uid) {
		return nil
	}
	b, err := json.Marshal(core.Now(d, s.API.LastBloc(), now))
	if err == nil {
		s.M.Set(s.nowKey(uid), b, nowKeep, false)
	}
	return err
}

// nowAPI: your summary (null until the first read lands) and whether a read is under way, with 42 Madrid's figures.
func (s *Server) nowAPI(w http.ResponseWriter, r *http.Request, si signedIn) {
	if !app.ConsentCurrent(s.Store, si.u.ID) {
		writeJSON(w, 409, errBody("consent"))
		return
	}
	out := map[string]any{"now": nil, "refreshing": false, "madrid": s.madridNow(!s.devQuiet(r))}
	if s.frozen(si.u.ID) { // make dev's saved profiles are never read again: from the report
		if data, err := core.ParseOrdered(s.Store.LoadRaw(si.u.ID)); err == nil {
			ps := data.Obj("periods")
			p := ps.Obj("all")
			if p == nil && len(ps.Keys()) > 0 {
				p = ps.Obj(ps.Keys()[0])
			}
			if p != nil {
				out["now"] = core.NowFromReport(p, s.API.LastBloc(), s.now())
			}
		}
		writeJSON(w, 200, out)
		return
	}
	k := s.nowKey(si.u.ID)
	b, ok := s.M.Get(k)
	if ok {
		out["now"] = json.RawMessage(b)
	}
	if (!ok || s.M.TTL(k) < nowKeep-time.Hour) && !s.devQuiet(r) {
		s.enqueueNow(si.u.ID)
	}
	out["refreshing"] = s.NowJobs.Busy(nowJobID(si.u.ID))
	writeJSON(w, 200, out)
}

// madridNow: 42 Madrid's hourly figures for the simple profile, beside the weekly count: the level median of its
// students, transcenders and alumni, and how many are on campus now (numbers only). Read in the background when not
// asked for this hour; production also reads them at every hour (FollowMadrid).
func (s *Server) madridNow(read bool) map[string]any {
	out := map[string]any{"students": nil, "level_median": nil, "on_campus": nil}
	if levels := s.madridLevels(read); len(levels) > 0 {
		lv := slices.Sorted(slices.Values(levels))
		med := lv[len(lv)/2]
		if len(lv)%2 == 0 {
			med = (lv[len(lv)/2-1] + med) / 2
		}
		out["students"], out["level_median"] = len(lv), med
	}
	now := s.now() // read here: the count below runs on its own and must not touch the server's clock
	n, ok, fresh := s.API.LastOnCampus(now)
	if read && !fresh && !s.S.CursusOnly && s.onCampusOn.CompareAndSwap(false, true) {
		go func() {
			defer s.onCampusOn.Store(false)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			if _, err := s.API.OnCampus(ctx, now); err != nil {
				slog.Warn("on campus", "error", err.Error())
			}
		}()
	}
	if ok {
		out["on_campus"] = n
	}
	return out
}

// FollowMadrid reads 42 Madrid's hourly figures a minute into every hour, so the simple profile has them before anyone
// asks (production; make dev reads them when a page asks), until Close.
func (s *Server) FollowMadrid() {
	if s.S.DevProfiles != "" {
		return
	}
	for {
		now := s.now()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		if _, err := s.API.Madrid(ctx, now); err != nil {
			slog.Warn("madrid levels", "error", err.Error())
		}
		if !s.S.CursusOnly {
			if _, err := s.API.OnCampus(ctx, now); err != nil {
				slog.Warn("on campus", "error", err.Error())
			}
		}
		cancel()
		select {
		case <-s.stop:
			return
		case <-time.After(now.Truncate(time.Hour).Add(time.Hour + time.Minute).Sub(s.now())):
		}
	}
}
