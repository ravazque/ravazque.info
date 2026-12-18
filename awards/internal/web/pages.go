package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"ravazque.info/awards/internal/rules"
	"ravazque.info/awards/internal/store"
)

func (s *Server) landing(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	ev := s.shown()
	now := s.now()
	collab, err := s.DB.Collaborators()
	if err != nil {
		s.oops(w, r, who{}, err)
		return
	}
	if ev.HideCredits {
		collab = nil
	}
	shown := collab[:0]
	for _, c := range collab {
		if !c.Hidden {
			shown = append(shown, c)
		}
	}
	collab = shown
	// the countdown: to the opening, then to the end of voting, then up from it with a minus
	var until time.Time
	if !ev.Open.IsZero() && now.Before(ev.Open) {
		until = ev.Open
	} else if !ev.Open.IsZero() && !ev.Close.IsZero() {
		until = ev.Close
	}
	past := !until.IsZero() && !now.Before(until)
	toResults := false // the signed in's button: the results once voting is over and any are out, else the categories
	if past {
		secs, err := s.DB.Sections()
		if err != nil {
			s.oops(w, r, who{}, err)
			return
		}
		for _, x := range secs {
			toResults = toResults || slices.ContainsFunc(x.Categories, func(c store.Category) bool { return !c.Draft && c.Visible(now) })
		}
	}
	if ev.HideCountdown {
		until = time.Time{}
	}
	s.render(w, r, s.whoIs(r), "landing", http.StatusOK, map[string]any{
		"Open": ev.Open, "Opened": !ev.Open.IsZero() && !now.Before(ev.Open), "Error": q.Get("error"), "Deleted": q.Has("deleted"),
		"Event": ev, "Until": until, "Past": past, "ToResults": toResults, "Left": left(until.Sub(now).Abs()), "Collaborators": collab,
	})
}

// left splits d into days, hours, minutes and seconds for the countdown's first paint (app.js ticks it).
// next is what comes for a category and in how long: its label, the time (RFC 3339, for app.js) and days, hours,
// minutes and seconds left.
type next struct {
	Label, At string
	L         [4]int
}

// Next: the countdown to a category's opening, then to its closing; nil once closed or without dates.
func (p page) Next(c catView) *next {
	at, key := c.From, "cd.opens_in"
	if c.Phase == rules.Open {
		at, key = c.To, "cd.closes_in"
	}
	if c.Phase == rules.Closed || at.IsZero() {
		return nil
	}
	return &next{p.T(key), at.UTC().Format(time.RFC3339), left(at.Sub(p.now))}
}

func left(d time.Duration) [4]int {
	n := int(max(d, 0) / time.Second)
	return [4]int{n / 86400, n % 86400 / 3600, n % 3600 / 60, n % 60}
}

// event is what the owner set in the admin's Site section; Close falls back to the latest end of voting.
type event struct {
	NameEN, NameES         string
	AnnounceEN, AnnounceES string
	LeadEN, LeadES         string // the landing's own texts; empty = the site's
	LeadInEN, LeadInES     string // the landing's lead for the signed in; empty = none
	// After*: the same three once the last category has closed (shown); empty = the usual one
	AfterAnnounceEN, AfterAnnounceES, AfterLeadEN, AfterLeadES, AfterLeadInEN, AfterLeadInES string
	CTAEN, CTAES                                                                             string
	WhoEN, WhoES                                                                             string
	TickerEN, TickerES                                                                       string // the ticker's phrases, one a line
	Theme                                                                                    string // the palette: one of themes
	Open, Close                                                                              time.Time
	Notice                                                                                   bool
	// the landing's blocks the owner hid
	HideCountdown, HideWho, HideCredits, HideTicker bool
	PhotoRound                                      bool   // the collaborators' photos round, else square
	Hero                                            string // the landing's head: split | ribbon | center (heroes)
}

// themes: the palettes in site.css (html[data-theme]); the first is the default.
var themes = []string{"gala", "noche", "grafito"}

func theme(v string) string { return pick(themes, v) }

// heroes: the landing head's layouts (site.css .hero-*); the first is the default.
var heroes = []string{"split", "ribbon", "center"}

// pick: v when it is one of opts, else the first.
func pick(opts []string, v string) string {
	if slices.Contains(opts, v) {
		return v
	}
	return opts[0]
}

// lines: v's non-blank lines, trimmed.
func lines(v string) []string {
	var out []string
	for _, l := range strings.Split(v, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (s *Server) event() event {
	t := func(k string) time.Time { v, _ := time.Parse(time.RFC3339, s.DB.Setting(k)); return v }
	g, on := s.DB.Setting, func(k string) bool { return s.DB.Setting(k) == "1" }
	e := event{NameEN: g("name_en"), NameES: g("name_es"), AnnounceEN: g("announce_en"), AnnounceES: g("announce_es"),
		LeadEN: g("lead_en"), LeadES: g("lead_es"), LeadInEN: g("lead_in_en"), LeadInES: g("lead_in_es"),
		AfterAnnounceEN: g("after_announce_en"), AfterAnnounceES: g("after_announce_es"), AfterLeadEN: g("after_lead_en"), AfterLeadES: g("after_lead_es"),
		AfterLeadInEN: g("after_lead_in_en"), AfterLeadInES: g("after_lead_in_es"), CTAEN: g("cta_en"), CTAES: g("cta_es"), WhoEN: g("who_en"), WhoES: g("who_es"),
		TickerEN: g("ticker_en"), TickerES: g("ticker_es"), Theme: theme(g("theme")), Open: t("open_at"), Close: t("close_at"),
		Notice: on("notice"), HideCountdown: on("hide_countdown"), HideWho: on("hide_who"), HideCredits: on("hide_credits"), HideTicker: on("hide_ticker"),
		PhotoRound: g("photo_shape") == "round", Hero: pick(heroes, g("hero"))}
	if e.Close.IsZero() {
		e.Close = s.DB.LastVoteTo()
	}
	return e
}

// shown: the event as visitors see it: once the last category has closed, its After* texts replace the usual ones.
func (s *Server) shown() event {
	e := s.event()
	last := s.DB.LastVoteTo()
	if last.After(e.Close) {
		e.Close = last // a category opened after the event's own end: the landing and ravazque.info's notice follow it
	}
	if last.IsZero() || s.now().Before(last) {
		return e
	}
	for _, f := range [][2]*string{{&e.AnnounceEN, &e.AfterAnnounceEN}, {&e.AnnounceES, &e.AfterAnnounceES}, {&e.LeadEN, &e.AfterLeadEN},
		{&e.LeadES, &e.AfterLeadES}, {&e.LeadInEN, &e.AfterLeadInEN}, {&e.LeadInES, &e.AfterLeadInES}} {
		if *f[1] != "" {
			*f[0] = *f[1]
		}
	}
	return e
}

// announce: the public facts ravazque.info reads for its notice. Nothing personal.
func (s *Server) announce(w http.ResponseWriter, r *http.Request) {
	e := s.shown()
	name := func(v string) string {
		if v == "" {
			return s.C.Name
		}
		return v
	}
	ts := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.UTC().Format(time.RFC3339)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")
	json.NewEncoder(w).Encode(map[string]any{"name_en": name(e.NameEN), "name_es": name(e.NameES), "announce_en": e.AnnounceEN,
		"announce_es": e.AnnounceES, "open_at": ts(e.Open), "close_at": ts(e.Close), "notice": e.Notice, "url": s.C.BaseURL})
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
	Shown bool // its results are out
}

type sectionView struct {
	store.Section
	Cats []catView
}

// sectionViews: the sections with their categories kept by keep (nil = all); empty sections and drafts only for the admin.
func (s *Server) sectionViews(login string, keep func(store.Category) bool, admin bool) ([]sectionView, error) {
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
			if (admin || !c.Draft) && (keep == nil || keep(c)) {
				v.Cats = append(v.Cats, catView{c, c.Phase(now), mine[c.ID], c.Visible(now)})
			}
		}
		if admin || len(v.Cats) > 0 {
			out = append(out, v)
		}
	}
	return out, nil
}

func (s *Server) voteIndex(w http.ResponseWriter, r *http.Request, wh who) {
	secs, err := s.sectionViews(wh.user.Login, nil, false)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	s.render(w, r, wh, "vote", http.StatusOK, map[string]any{"Sections": secs,
		"Banners": bannerURLs(s.DB.ImagesAt("banner:")), "OK": r.URL.Query().Has("ok")})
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
	if c.Draft {
		s.fail(w, r, wh, http.StatusNotFound, "err.notfound")
		return
	}
	mine, err := s.DB.MyVotes(wh.user.Login)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	v := catView{*c, c.Phase(s.now()), mine[c.ID], c.Visible(s.now())}
	canVote := v.Phase == rules.Open && (v.Mine == "" || c.AllowChange)
	preview := v.Phase == rules.Soon // who could be voted for, before it opens
	var pool, vetoed []store.Person
	var self *store.Person // you, when you are a nominee: shown, never votable
	var photos map[string]int64
	if canVote || preview {
		if pool, err = s.DB.Candidates(*c, ""); err == nil && c.StrikeVetoed {
			vetoed, err = s.DB.Vetoed(*c, wh.user.Login)
		}
		if err != nil {
			s.oops(w, r, wh, err)
			return
		}
		if i := slices.IndexFunc(pool, func(p store.Person) bool { return p.Login == wh.user.Login }); i >= 0 {
			self, pool = &pool[i], slices.Delete(slices.Clone(pool), i, i+1)
		}
		if c.ShowPhotos {
			photos = s.DB.ImagesAt("user:")
		}
	}
	split := -1 // a staff category's pool: the active staff first, the rest from split on
	if active := strings.Fields(strings.ToLower(s.DB.Setting("staff_active"))); c.StaffOnly && len(active) > 0 && len(pool) > 0 {
		on := func(p store.Person) bool { return slices.Contains(active, p.Login) }
		pool = append(slices.Clone(slices.DeleteFunc(slices.Clone(pool), func(p store.Person) bool { return !on(p) })),
			slices.DeleteFunc(slices.Clone(pool), on)...)
		split = slices.IndexFunc(pool, func(p store.Person) bool { return !on(p) })
		if split < 0 {
			split = len(pool)
		}
	}
	s.render(w, r, wh, "category", http.StatusOK, map[string]any{
		"C": v, "Pool": pool, "Split": split, "Self": self, "Vetoed": vetoed, "Photos": photos, "Banner": s.DB.ImageAt(store.Banner(c.ID)), "CanVote": canVote,
		"Preview": preview, "Err": r.URL.Query().Get("err"), "OK": r.URL.Query().Has("ok"),
	})
}

var voteErrors = map[error]string{store.ErrNotOpen: "closed", store.ErrSelf: "self", store.ErrLocked: "locked",
	store.ErrNotCandidate: "nominee", store.ErrNotFound: "nominee"}

func (s *Server) castVote(w http.ResponseWriter, r *http.Request, wh who) {
	id := r.PathValue("id")
	cid, _ := strconv.ParseInt(id, 10, 64)
	err := s.DB.Vote(cid, wh.user.Login, wh.user.Kind, r.PostFormValue("nominee"), s.now())
	if err == nil {
		http.Redirect(w, r, "/vote?ok=1", http.StatusSeeOther) // out of the category, even when the vote may change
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

func (s *Server) resultViews(released, staff bool) ([]sectionView, map[int64]resultView, error) {
	now := s.now()
	secs, err := s.sectionViews("", nil, false) // released: every category, those not out yet shown pending (results.html)
	if err != nil {
		return nil, nil, err
	}
	res := map[int64]resultView{}
	for _, sec := range secs {
		for _, c := range sec.Cats {
			if released && !c.Visible(now) {
				continue
			}
			rows, total, err := s.DB.Result(c.ID, staff)
			if err != nil {
				return nil, nil, err
			}
			if top := c.Reveal.Top; released && top > 0 { // the winner or the podium: ties at the edge come too
				rows = slices.DeleteFunc(rows, func(t store.Tally) bool { return t.Rank > top })
			}
			res[c.ID] = resultView{c, rows, total}
		}
	}
	return secs, res, nil
}

// results: the categories whose results are out (Visible: moving one's dates to reopen it hides them again), to
// signed-in people, showing what the admin chose: places, shares, counts, names.
func (s *Server) results(w http.ResponseWriter, r *http.Request) {
	wh := s.whoIs(r)
	if wh.user == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	secs, res, err := s.resultViews(true, true)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	s.render(w, r, wh, "results", http.StatusOK, map[string]any{"Sections": secs, "Results": res})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, wh who) {
	secs, err := s.sectionViews(wh.user.Login, func(c store.Category) bool { return true }, false)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	cast, total, open := 0, 0, 0
	for _, sec := range secs {
		for _, c := range sec.Cats {
			total++
			if c.Mine != "" {
				cast++
			} else if c.Phase == rules.Open {
				open++
			}
		}
	}
	s.render(w, r, wh, "me", http.StatusOK, map[string]any{"Sections": secs, "Voted": cast > 0, "Cast": cast, "Total": total,
		"ToVote": open, "Photo": s.DB.ImageAt(store.UserPhoto(wh.user.Login))})
}

func (s *Server) deleteMe(w http.ResponseWriter, r *http.Request, wh who) {
	if err := s.DB.DeleteUser(wh.user.Login, s.now()); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	s.setCookie(w, sessionCookie, "", -1)
	http.Redirect(w, r, "/?deleted=1", http.StatusSeeOther)
}

// bannerURLs: each category's banner as its /media/banner/ path tail ("<id>?v=<at>"), by images key.
func bannerURLs(at map[string]int64) map[string]string {
	out := make(map[string]string, len(at))
	for k, v := range at {
		out[k] = strings.TrimPrefix(k, "banner:") + "?v=" + strconv.FormatInt(v, 10)
	}
	return out
}
