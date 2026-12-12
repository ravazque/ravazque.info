package web

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"ravazque.info/awards/internal/store"
)

// Dev mode (AWARDS_DEV=1, localhost only; main refuses it elsewhere): three synthetic profiles to enter without 42 and,
// on an empty database, synthetic peers, categories in every phase and votes.

var devProfiles = map[string]store.User{
	"dev-admin":   {ID: 800001, Login: "dev-admin", Name: "Dev Admin", Kind: "student"},
	"dev-student": {ID: 800002, Login: "dev-student", Name: "Dev Student", Kind: "student"},
	"dev-staff":   {ID: 800003, Login: "dev-staff", Name: "Dev Staff", Kind: "staff"},
}

func (s *Server) devLogin(w http.ResponseWriter, r *http.Request) {
	u, ok := devProfiles[r.URL.Query().Get("as")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	now := s.now()
	u.ConsentVersion, u.ConsentAt, u.FirstSeen = PolicyVersion, now, now
	if err := s.DB.SaveUser(u); err != nil {
		s.oops(w, r, who{}, err)
		return
	}
	sid, err := s.DB.CreateSession(u.Login, sessionTTL, now)
	if err != nil {
		s.oops(w, r, who{}, err)
		return
	}
	s.setCookie(w, sessionCookie, sid, int(sessionTTL.Seconds()))
	http.Redirect(w, r, "/vote", http.StatusSeeOther)
}

func (s *Server) seedDev() error {
	secs, err := s.DB.Sections()
	if err != nil || len(secs) > 0 {
		return err
	}
	now := s.now()
	if err := s.DB.SetSetting("open_at", now.Add(-24*time.Hour).Format(time.RFC3339)); err != nil {
		return err
	}
	for k, v := range map[string]string{"announce_en": "Voting is open: pick your peers in every category.",
		"announce_es": "La votación está abierta: elige a tus compañeros en cada categoría.", "notice": "1",
		"ticker_en": "Voting is open\nOne vote per category\nResults after the gala", "ticker_es": "La votación está abierta\nUn voto por categoría\nResultados tras la gala"} {
		if err := s.DB.SetSetting(k, v); err != nil {
			return err
		}
	}
	for i, c := range []*store.Collaborator{{Name: "Peer 01", Login: "peer01", RoleEN: "Design", RoleES: "Diseño", Links: "https://github.com/peer01\nhttps://example.invalid/peer01"},
		{Name: "Peer 02", RoleEN: "Categories", RoleES: "Categorías"}, {Name: "dev-student", Login: "dev-student", RoleEN: "Co-admin", RoleES: "Co-admin"}} {
		c.Position = i
		if err := s.DB.SaveCollaborator(c); err != nil {
			return err
		}
	}
	if err := s.DB.SetAdmin("dev-student", "co_admin"); err != nil {
		return err
	}
	peer := func(i int) string { return fmt.Sprintf("peer%02d", i) }
	for i := 1; i <= 24; i++ {
		if err := s.DB.SaveUser(store.User{ID: int64(900000 + i), Login: peer(i), Name: fmt.Sprintf("Peer %02d", i), Kind: "student",
			ConsentVersion: PolicyVersion, ConsentAt: now, FirstSeen: now}); err != nil {
			return err
		}
	}
	community := &store.Section{TitleEN: "Community", TitleES: "Comunidad"}
	code := &store.Section{TitleEN: "Code", TitleES: "Código", Position: 1}
	for _, x := range []*store.Section{community, code} {
		if err := s.DB.SaveSection(x); err != nil {
			return err
		}
	}
	h := time.Hour
	open := &store.Category{SectionID: community.ID, TitleEN: "Best evaluator", TitleES: "Mejor evaluador",
		DescEN: "The peer whose evaluations taught you the most.", DescES: "El compañero cuyas evaluaciones más te enseñaron.",
		From: now.Add(-h), To: now.Add(7 * 24 * h)}
	change := &store.Category{SectionID: community.ID, TitleEN: "Kindest peer", TitleES: "Compañero más amable", Position: 1,
		From: now.Add(-h), To: now.Add(7 * 24 * h), AllowChange: true}
	soon := &store.Category{SectionID: community.ID, TitleEN: "Best team", TitleES: "Mejor equipo", Position: 2, Mode: "list",
		From: now.Add(3 * 24 * h), To: now.Add(5 * 24 * h)}
	closed := &store.Category{SectionID: code.ID, TitleEN: "Cleanest minishell", TitleES: "Minishell más limpia",
		From: now.Add(-72 * h), To: now.Add(-h)}
	hidden := &store.Category{SectionID: code.ID, TitleEN: "Best ft_transcendence", TitleES: "Mejor ft_transcendence", Position: 1,
		From: now.Add(-72 * h), To: now.Add(-h)}
	for _, c := range []*store.Category{open, change, soon, closed, hidden} {
		if err := s.DB.SaveCategory(c); err != nil {
			return err
		}
	}
	for _, p := range []string{peer(3), peer(8), peer(15)} {
		if err := s.DB.AddNominee(soon.ID, store.Person{Login: p, Name: "Peer " + p[4:]}); err != nil {
			return err
		}
	}
	at := now.Add(-2 * h) // inside the closed windows
	for i := 1; i <= 24; i++ {
		if err := s.DB.Vote(open.ID, peer(i), "student", peer(1+i%5), now); err != nil {
			return err
		}
		if i <= 20 {
			kind := "student"
			if i%6 == 0 {
				kind = "blackholed"
			}
			if err := s.devVote(closed.ID, peer(i), kind, peer(1+(i*i)%4), at); err != nil {
				return err
			}
			if err := s.devVote(hidden.ID, peer(i), kind, peer(1+(i*3)%7), at); err != nil {
				return err
			}
		}
	}
	_, err = s.DB.Release(closed.ID, 0, true, store.Reveal{Pct: true, Names: true}, now)
	return err
}

// devVote votes in a category whose window has closed, at a time inside it.
func (s *Server) devVote(cat int64, voter, kind, nominee string, at time.Time) error {
	if voter == nominee {
		return nil
	}
	return s.DB.Vote(cat, voter, kind, nominee, at)
}

// devNotice (dev only): how the event's notice looks on ravazque.info, on its landing and inside it, light and dark, from
// what /announce.json says now. A copy of that site's look (web/src/components/AwardsNotice.vue and v2.css's
// .awards-*): change both together.
func (s *Server) devNotice(w http.ResponseWriter, r *http.Request) {
	e, now := s.event(), s.now()
	short := func(d time.Duration) string {
		n := int(max(d, 0) / time.Minute)
		if n >= 1440 {
			return fmt.Sprintf("%dd %dh", n/1440, n%1440/60)
		}
		return fmt.Sprintf("%dh %dm", n/60, n%60)
	}
	label, left := "dev.n_open", ""
	switch {
	case e.Open.IsZero():
		label = "dev.n_tbd"
	case now.Before(e.Open):
		label, left = "dev.n_opens", short(e.Open.Sub(now))
	case !e.Close.IsZero():
		label, left = "dev.n_closes", short(e.Close.Sub(now))
	}
	s.render(w, r, s.whoIs(r), "devnotice", http.StatusOK, map[string]any{"Label": label, "Left": left,
		"Shown": e.Notice && (e.Close.IsZero() || now.Before(e.Close))})
}

// boot names this run of the server: make awards-dev-live restarts it on every change, and pages reload when it differs.
var boot = strconv.FormatInt(time.Now().UnixNano(), 36)

// devLive (make awards-dev-live only): an event stream that says which run of the server it is, then stays open; a page
// whose stream comes back from another run reloads (static/live.js).
func (s *Server) devLive(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintf(w, "data: %s\n\n", boot)
	f.Flush()
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-t.C:
			fmt.Fprint(w, ": keep\n\n")
			f.Flush()
		}
	}
}
