package web

import (
	"errors"
	"net/http"
	"strconv"

	"ravazque.info/awards/internal/rules"
	"ravazque.info/awards/internal/store"
)

func (s *Server) landing(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	s.render(w, r, s.whoIs(r), "landing", http.StatusOK, map[string]any{
		"Open": s.siteOpen(), "Opened": !s.siteOpen().IsZero() && !s.now().Before(s.siteOpen()), "Error": q.Get("error"), "Deleted": q.Has("deleted"),
	})
}

func (s *Server) privacy(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, s.whoIs(r), "privacy", http.StatusOK, map[string]any{"Retention": s.C.RetentionDays})
}

func (s *Server) refused(w http.ResponseWriter, r *http.Request) {
	reason := r.URL.Query().Get("reason")
	if reason != "campus" && reason != "piscine" {
		reason = "other"
	}
	s.render(w, r, who{}, "message", http.StatusForbidden, map[string]any{"Key": "refused." + reason})
}

// catView is a category as one person sees it: its phase and their vote.
type catView struct {
	store.Category
	Phase rules.Phase
	Mine  string
}

type sectionView struct {
	store.Section
	Cats []catView
}

func (s *Server) sectionViews(login string, keep func(store.Category) bool) ([]sectionView, error) {
	secs, err := s.DB.Sections()
	if err != nil {
		return nil, err
	}
	mine := map[int64]string{}
	if login != "" {
		if mine, err = s.DB.MyVotes(login); err != nil {
			return nil, err
		}
	}
	now := s.now()
	out := []sectionView{}
	for _, sec := range secs {
		v := sectionView{Section: sec}
		for _, c := range sec.Categories {
			if keep == nil || keep(c) {
				v.Cats = append(v.Cats, catView{c, c.Phase(now), mine[c.ID]})
			}
		}
		if len(v.Cats) > 0 {
			out = append(out, v)
		}
	}
	return out, nil
}

func (s *Server) voteIndex(w http.ResponseWriter, r *http.Request, wh who) {
	secs, err := s.sectionViews(wh.user.Login, nil)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	s.render(w, r, wh, "vote", http.StatusOK, map[string]any{"Sections": secs, "Staff": wh.user.Kind == "staff"})
}

func (s *Server) loadCategory(w http.ResponseWriter, r *http.Request, wh who) *store.Category {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	c, err := s.DB.Category(id)
	if errors.Is(err, store.ErrNotFound) {
		s.fail(w, r, wh, http.StatusNotFound, "err.notfound")
		return nil
	} else if err != nil {
		s.oops(w, r, wh, err)
		return nil
	}
	return c
}

func (s *Server) category(w http.ResponseWriter, r *http.Request, wh who) {
	c := s.loadCategory(w, r, wh)
	if c == nil {
		return
	}
	mine, err := s.DB.MyVotes(wh.user.Login)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	v := catView{*c, c.Phase(s.now()), mine[c.ID]}
	staff := wh.user.Kind == "staff"
	canVote := !staff && v.Phase == rules.Open && (v.Mine == "" || c.AllowChange)
	var pool []store.Person
	if canVote || staff {
		if pool, err = s.DB.Candidates(*c, wh.user.Login); err != nil {
			s.oops(w, r, wh, err)
			return
		}
	}
	s.render(w, r, wh, "category", http.StatusOK, map[string]any{
		"C": v, "Pool": pool, "CanVote": canVote, "Staff": staff, "Err": r.URL.Query().Get("err"), "OK": r.URL.Query().Has("ok"),
	})
}

var voteErrors = map[error]string{store.ErrNotOpen: "closed", store.ErrSelf: "self", store.ErrLocked: "locked",
	store.ErrNotCandidate: "nominee", store.ErrNotFound: "nominee"}

func (s *Server) castVote(w http.ResponseWriter, r *http.Request, wh who) {
	id := r.PathValue("id")
	if wh.user.Kind == "staff" {
		s.fail(w, r, wh, http.StatusForbidden, "vote.staff")
		return
	}
	cid, _ := strconv.ParseInt(id, 10, 64)
	err := s.DB.Vote(cid, wh.user.Login, wh.user.Kind, r.PostFormValue("nominee"), s.now())
	if err == nil {
		http.Redirect(w, r, "/vote/"+id+"?ok=1", http.StatusSeeOther)
		return
	}
	for e, key := range voteErrors {
		if errors.Is(err, e) {
			http.Redirect(w, r, "/vote/"+id+"?err="+key, http.StatusSeeOther)
			return
		}
	}
	s.oops(w, r, wh, err)
}

type resultView struct {
	catView
	Rows  []store.Tally
	Total int
}

func (s *Server) resultViews(released bool) ([]sectionView, map[int64]resultView, error) {
	now := s.now()
	secs, err := s.sectionViews("", func(c store.Category) bool { return !released || c.Released && c.Phase(now) == rules.Closed })
	if err != nil {
		return nil, nil, err
	}
	res := map[int64]resultView{}
	for _, sec := range secs {
		for _, c := range sec.Cats {
			rows, total, err := s.DB.Result(c.ID)
			if err != nil {
				return nil, nil, err
			}
			res[c.ID] = resultView{c, rows, total}
		}
	}
	return secs, res, nil
}

// results: released categories that have closed (moving a released one's dates to reopen it hides it again), to signed-in people; ranking alone unless the admin released percentages too.
func (s *Server) results(w http.ResponseWriter, r *http.Request) {
	wh := s.whoIs(r)
	if wh.user == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	secs, res, err := s.resultViews(true)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	s.render(w, r, wh, "results", http.StatusOK, map[string]any{"Sections": secs, "Results": res})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, wh who) {
	secs, err := s.sectionViews(wh.user.Login, func(c store.Category) bool { return true })
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	voted := false
	for _, sec := range secs {
		for _, c := range sec.Cats {
			voted = voted || c.Mine != ""
		}
	}
	s.render(w, r, wh, "me", http.StatusOK, map[string]any{"Sections": secs, "Voted": voted})
}

func (s *Server) deleteMe(w http.ResponseWriter, r *http.Request, wh who) {
	if err := s.DB.DeleteUser(wh.user.Login, s.now()); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	s.setCookie(w, sessionCookie, "", -1)
	http.Redirect(w, r, "/?deleted=1", http.StatusSeeOther)
}
