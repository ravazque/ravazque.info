package web

import (
	"context"
	"encoding/csv"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"ravazque.info/server/core"

	"ravazque.info/awards/internal/store"
)

var validLogin = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

func (s *Server) adminHome(w http.ResponseWriter, r *http.Request, wh who) {
	secs, err := s.sectionViews("", nil)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	vetoes, err := s.DB.Vetoes(0)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	states, err := s.DB.VoterStates(0)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	collab, err := s.DB.Collaborators()
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	s.render(w, r, wh, "admin", http.StatusOK, map[string]any{"Sections": secs, "Vetoes": vetoes, "States": states,
		"Event": s.event(), "Collaborators": collab, "Msg": r.URL.Query().Get("msg")})
}

func (s *Server) adminCategory(w http.ResponseWriter, r *http.Request, wh who) {
	c := s.loadCategory(w, r, wh)
	if c == nil {
		return
	}
	secs, err := s.DB.Sections()
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	nominees, err := s.DB.Nominees(c.ID)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	vetoes, err := s.DB.Vetoes(c.ID)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	pool, err := s.DB.Candidates(*c, "")
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	rows, total, err := s.DB.Result(c.ID)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	states, err := s.DB.VoterStates(c.ID)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	s.render(w, r, wh, "admin_category", http.StatusOK, map[string]any{
		"C": catView{*c, c.Phase(s.now()), ""}, "Sections": secs, "Nominees": nominees, "Vetoes": vetoes, "PoolSize": len(pool),
		"Rows": rows, "Total": total, "States": states, "Msg": r.URL.Query().Get("msg"),
	})
}

func back(w http.ResponseWriter, r *http.Request, to, msg string) {
	if msg != "" {
		to += "?msg=" + url.QueryEscape(msg)
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

// madridTime reads a datetime-local field as Madrid's time; empty = unset.
func madridTime(v string) (time.Time, bool) {
	if v == "" {
		return time.Time{}, true
	}
	t, err := time.ParseInLocation("2006-01-02T15:04", v, core.Madrid)
	return t.UTC(), err == nil
}

// adminSettings (owner only): the event's name and announcement in both languages, when it opens and ends, and
// whether ravazque.info shows its notice.
func (s *Server) adminSettings(w http.ResponseWriter, r *http.Request, wh who) {
	open, ok1 := madridTime(r.PostFormValue("open_at"))
	end, ok2 := madridTime(r.PostFormValue("close_at"))
	if !ok1 || !ok2 || !open.IsZero() && !end.IsZero() && !end.After(open) {
		back(w, r, "/admin", "bad_date")
		return
	}
	rfc := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Format(time.RFC3339)
	}
	notice := ""
	if r.PostFormValue("notice") == "1" {
		notice = "1"
	}
	kv := [][2]string{{"open_at", rfc(open)}, {"close_at", rfc(end)}, {"notice", notice}}
	for _, k := range []string{"name_en", "name_es", "announce_en", "announce_es"} {
		n := 600
		if strings.HasPrefix(k, "name") {
			n = 80
		}
		kv = append(kv, [2]string{k, clip(r.PostFormValue(k), n)})
	}
	for _, x := range kv {
		if err := s.DB.SetSetting(x[0], x[1]); err != nil {
			s.oops(w, r, wh, err)
			return
		}
	}
	back(w, r, "/admin", "saved")
}

// clip trims v and cuts it to n characters.
func clip(v string, n int) string {
	v = strings.TrimSpace(v)
	if r := []rune(v); len(r) > n {
		v = string(r[:n])
	}
	return v
}

func (s *Server) adminSaveCollaborator(w http.ResponseWriter, r *http.Request, wh who) {
	pos, _ := strconv.Atoi(r.PostFormValue("position"))
	c := &store.Collaborator{ID: pathID(r), Login: strings.ToLower(strings.TrimSpace(r.PostFormValue("login"))),
		Name: clip(r.PostFormValue("name"), 80), RoleEN: clip(r.PostFormValue("role_en"), 80), RoleES: clip(r.PostFormValue("role_es"), 80),
		URL: strings.TrimSpace(r.PostFormValue("url")), Position: pos, CoAdmin: r.PostFormValue("co_admin") == "1"}
	switch {
	case c.Name == "":
		back(w, r, "/admin", "no_name")
		return
	case c.Login != "" && !validLogin.MatchString(c.Login):
		back(w, r, "/admin", "bad_login")
		return
	case c.CoAdmin && c.Login == "":
		back(w, r, "/admin", "co_admin_login")
		return
	case c.URL != "":
		if u, err := url.Parse(c.URL); err != nil || u.Scheme != "https" || u.Host == "" || len(c.URL) > 300 {
			back(w, r, "/admin", "bad_url")
			return
		}
	}
	if err := s.DB.SaveCollaborator(c); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin", "saved")
}

func (s *Server) adminDeleteCollaborator(w http.ResponseWriter, r *http.Request, wh who) {
	if err := s.DB.DeleteCollaborator(pathID(r)); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin", "deleted")
}

func (s *Server) adminSaveSection(w http.ResponseWriter, r *http.Request, wh who) {
	pos, _ := strconv.Atoi(r.PostFormValue("position"))
	x := &store.Section{ID: pathID(r), TitleEN: strings.TrimSpace(r.PostFormValue("title_en")),
		TitleES: strings.TrimSpace(r.PostFormValue("title_es")), Position: pos}
	if x.TitleEN == "" && x.TitleES == "" {
		back(w, r, "/admin", "no_title")
		return
	}
	if err := s.DB.SaveSection(x); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin", "saved")
}

func (s *Server) adminDeleteSection(w http.ResponseWriter, r *http.Request, wh who) {
	if err := s.DB.DeleteSection(pathID(r)); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin", "deleted")
}

func (s *Server) adminSaveCategory(w http.ResponseWriter, r *http.Request, wh who) {
	f := r.PostFormValue
	pos, _ := strconv.Atoi(f("position"))
	sec, _ := strconv.ParseInt(f("section_id"), 10, 64)
	from, ok1 := madridTime(f("vote_from"))
	to, ok2 := madridTime(f("vote_to"))
	c := &store.Category{ID: pathID(r), SectionID: sec, TitleEN: strings.TrimSpace(f("title_en")), TitleES: strings.TrimSpace(f("title_es")),
		DescEN: strings.TrimSpace(f("desc_en")), DescES: strings.TrimSpace(f("desc_es")), Position: pos, Mode: f("mode"),
		From: from, To: to, AllowChange: f("allow_change") == "1"}
	to0 := "/admin"
	if c.ID > 0 {
		to0 = "/admin/categories/" + r.PathValue("id")
		if old, err := s.DB.Category(c.ID); err == nil {
			c.Released, c.ShowPct = old.Released, old.ShowPct
		}
	}
	switch {
	case !ok1 || !ok2 || (!from.IsZero() && !to.IsZero() && !to.After(from)):
		back(w, r, to0, "bad_date")
		return
	case c.TitleEN == "" && c.TitleES == "":
		back(w, r, to0, "no_title")
		return
	}
	if err := s.DB.SaveCategory(c); err != nil {
		back(w, r, to0, "bad_section")
		return
	}
	back(w, r, "/admin/categories/"+strconv.FormatInt(c.ID, 10), "saved")
}

func (s *Server) adminDeleteCategory(w http.ResponseWriter, r *http.Request, wh who) {
	if err := s.DB.DeleteCategory(pathID(r)); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin", "deleted")
}

// adminRelease: /admin/sections/{id}/release does every category of the section, /admin/categories/{id}/release one.
func (s *Server) adminRelease(w http.ResponseWriter, r *http.Request, wh who) {
	var cat, sec int64
	to := "/admin"
	if strings.HasPrefix(r.URL.Path, "/admin/sections/") {
		sec = pathID(r)
	} else {
		cat = pathID(r)
		to = "/admin/categories/" + r.PathValue("id")
	}
	held, err := s.DB.Release(cat, sec, r.PostFormValue("released") == "1", r.PostFormValue("show_pct") == "1", s.now())
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	if held > 0 {
		back(w, r, to, "not_closed")
		return
	}
	back(w, r, to, "saved")
}

// adminNominee adds or removes a nominee; only someone who signed in (and so accepted the policy) can be added.
func (s *Server) adminNominee(w http.ResponseWriter, r *http.Request, wh who) {
	cat, to := pathID(r), "/admin/categories/"+r.PathValue("id")
	login := strings.ToLower(strings.TrimSpace(r.PostFormValue("login")))
	if !validLogin.MatchString(login) {
		back(w, r, to, "bad_login")
		return
	}
	if r.PostFormValue("remove") == "1" {
		if err := s.DB.RemoveNominee(cat, login); err != nil {
			s.oops(w, r, wh, err)
			return
		}
		back(w, r, to, "saved")
		return
	}
	u, err := s.DB.User(login)
	if err != nil {
		back(w, r, to, "not_signed_in")
		return
	}
	if u.Kind == "staff" {
		back(w, r, to, "not_eligible")
		return
	}
	if err := s.DB.AddNominee(cat, store.Person{Login: login, Name: u.Name}); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, to, "saved")
}

// adminVeto: POST /admin/vetoes (every category) or /admin/categories/{id}/vetoes; remove=1 lifts it.
func (s *Server) adminVeto(w http.ResponseWriter, r *http.Request, wh who) {
	cat, to := pathID(r), "/admin"
	if cat > 0 {
		to = "/admin/categories/" + r.PathValue("id")
	}
	login := strings.ToLower(strings.TrimSpace(r.PostFormValue("login")))
	if !validLogin.MatchString(login) {
		back(w, r, to, "bad_login")
		return
	}
	var err error
	if r.PostFormValue("remove") == "1" {
		err = s.DB.Unveto(cat, login)
	} else {
		err = s.DB.Veto(cat, login)
	}
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, to, "saved")
}

// adminCheck re-reads every voter's state now (100 per request on the 42cursus' cursus_users, app token) to compare
// with their state when they voted.
func (s *Server) adminCheck(w http.ResponseWriter, r *http.Request, wh who) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	n, err := s.checkVoters(ctx)
	if err != nil {
		slog.Error("check voters", "err", err)
		back(w, r, "/admin", "check_failed")
		return
	}
	slog.Info("check voters", "voters", n)
	back(w, r, "/admin", "checked")
}

func (s *Server) checkVoters(ctx context.Context) (int, error) {
	voters, err := s.DB.Voters()
	if err != nil {
		return 0, err
	}
	now := s.now()
	if s.C.Dev { // synthetic voters: their ids may be real people's, so no request; every fourth is now in the black hole
		for _, v := range voters {
			kind := "student"
			if v.ID%4 == 0 {
				kind = "blackholed"
			}
			if err := s.DB.SaveCheck(v.Login, kind, now); err != nil {
				return 0, err
			}
		}
		return len(voters), nil
	}
	before := s.API.Requests()
	for i := 0; i < len(voters); i += 100 {
		chunk := voters[i:min(i+100, len(voters))]
		ids, byID := make([]string, len(chunk)), map[int64]string{}
		for j, v := range chunk {
			ids[j], byID[v.ID] = strconv.FormatInt(v.ID, 10), v.Login
		}
		rows, err := s.API.GetAll(ctx, "/v2/cursus/21/cursus_users", url.Values{"filter[user_id]": {strings.Join(ids, ",")}})
		if err != nil {
			return 0, err
		}
		for _, x := range rows {
			row, _ := x.(core.Raw)
			u := core.Obj(row, "user")
			login, ok := byID[int64(core.Int(u, "id"))]
			if !ok {
				continue
			}
			// the row's user carries staff?, alumni? and active?; ProfileKind reads them beside the 42cursus row
			raw := core.Raw{"staff?": u["staff?"], "alumni?": u["alumni?"], "cursus_users": []any{row}}
			if a, ok := u["active?"]; ok {
				raw["active?"] = a
			}
			if err := s.DB.SaveCheck(login, string(core.ProfileKind(raw, now)), now); err != nil {
				return 0, err
			}
			delete(byID, int64(core.Int(u, "id")))
		}
		for _, login := range byID {
			if err := s.DB.SaveCheck(login, "unknown", now); err != nil {
				return 0, err
			}
		}
	}
	slog.Info("check voters", "requests", s.API.Requests()-before)
	return len(voters), nil
}

// adminExport: every category's count as CSV (nominee logins and votes; no voter).
func (s *Server) adminExport(w http.ResponseWriter, r *http.Request, wh who) {
	secs, res, err := s.resultViews(false)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="awards-results.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	cw := csv.NewWriter(w)
	cw.Write([]string{"section", "category", "rank", "login", "name", "votes", "percent", "total"})
	for _, sec := range secs {
		for _, c := range sec.Cats {
			v := res[c.ID]
			for _, t := range v.Rows {
				cw.Write([]string{csvSafe(sec.TitleEN), csvSafe(c.TitleEN), strconv.Itoa(t.Rank), t.Login, csvSafe(t.Name),
					strconv.Itoa(t.Votes), strconv.FormatFloat(float64(t.Votes)*100/float64(v.Total), 'f', 1, 64), strconv.Itoa(v.Total)})
			}
		}
	}
	cw.Flush()
}

// csvSafe keeps a spreadsheet from reading a cell as a formula.
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}
