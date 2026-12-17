package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/csv"
	"fmt"
	"image/png"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"ravazque.info/server/core"

	"ravazque.info/awards/internal/rules"
	"ravazque.info/awards/internal/store"
)

var validLogin = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

func (s *Server) adminHome(w http.ResponseWriter, r *http.Request, wh who) {
	secs, err := s.sectionViews("", nil, true)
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
	admins, err := s.DB.Admins()
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	owners := slices.Sorted(maps.Keys(s.C.Admins))
	s.render(w, r, wh, "admin", http.StatusOK, map[string]any{"Sections": secs, "Vetoes": vetoes, "States": states,
		"Event": s.event(), "Collaborators": collab, "Admins": admins, "Owners": owners, "Msg": r.URL.Query().Get("msg"),
		"StaffOpen": s.staffOpen(wh), "StaffKeySet": s.C.StaffVotesKey != ""})
}

// staffOpen: this session gave the staff votes' key (AWARDS_STAFF_VOTES_KEY).
func (s *Server) staffOpen(wh who) bool {
	s.svMu.Lock()
	defer s.svMu.Unlock()
	return s.svOpen[sha256.Sum256([]byte(wh.token))]
}

// adminStaffVotes: the right key shows staff's votes in every category of the panel for this session; lock=1 hides
// them again. Five wrong keys and that login can't try again until the server restarts.
func (s *Server) adminStaffVotes(w http.ResponseWriter, r *http.Request, wh who) {
	k := sha256.Sum256([]byte(wh.token))
	s.svMu.Lock()
	defer s.svMu.Unlock()
	switch {
	case r.PostFormValue("lock") == "1":
		delete(s.svOpen, k)
	case s.C.StaffVotesKey == "" || s.svFails[wh.user.Login] >= 5:
		back(w, r, "/admin#categories", "staff_locked")
		return
	case subtle.ConstantTimeCompare([]byte(r.PostFormValue("key")), []byte(s.C.StaffVotesKey)) != 1:
		s.svFails[wh.user.Login]++
		back(w, r, "/admin#categories", "staff_wrong")
		return
	default:
		s.svOpen[k] = true
	}
	http.Redirect(w, r, "/admin#categories", http.StatusSeeOther)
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
	open := s.staffOpen(wh)
	rows, total, err := s.DB.Result(c.ID, open)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	voters, err := s.DB.VotesBy(c.ID, open) // who voted for whom: the admins' alone (policy)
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
		"C": catView{*c, c.Phase(s.now()), "", c.Visible(s.now())}, "Sections": secs, "Nominees": nominees, "Vetoes": vetoes, "PoolSize": len(pool),
		"Rows": rows, "Voters": voters, "Total": total, "States": states, "StaffOpen": open, "Msg": r.URL.Query().Get("msg"), "Banner": s.DB.ImageAt(store.Banner(c.ID)),
	})
}

// back returns to the panel with msg; a refusal is logged (path and reason only) so a save that "does nothing" shows.
func back(w http.ResponseWriter, r *http.Request, to, msg string) {
	if msg != "saved" && msg != "deleted" && msg != "checked" {
		slog.Warn("admin: refused", "path", r.URL.Path, "msg", msg)
	}
	if msg != "" {
		to, frag, _ := strings.Cut(to, "#")
		to += "?msg=" + url.QueryEscape(msg)
		if frag != "" {
			to += "#" + frag
		}
		http.Redirect(w, r, to, http.StatusSeeOther)
		return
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
// settingText: the event's free texts and their limits. The panel saves them in parts: a key the form does not send keeps
// its value.
var settingText = map[string]int{"name_en": 80, "name_es": 80, "announce_en": 600, "announce_es": 600, "lead_en": 600, "lead_es": 600, "lead_in_en": 600, "lead_in_es": 600,
	"after_announce_en": 600, "after_announce_es": 600, "after_lead_en": 600, "after_lead_es": 600, "after_lead_in_en": 600, "after_lead_in_es": 600, "staff_active": 2000,
	"cta_en": 60, "cta_es": 60, "who_en": 120, "who_es": 120, "ticker_en": 1500, "ticker_es": 1500}

// settingFlag: the checkboxes, sent only when ticked, so a form lists the ones it holds in "has". show_* are kept as
// hide_* (unset = shown).
var settingFlag = map[string]string{"notice": "notice", "show_countdown": "hide_countdown", "show_who": "hide_who",
	"show_credits": "hide_credits", "show_ticker": "hide_ticker"}

func (s *Server) adminSettings(w http.ResponseWriter, r *http.Request, wh who) {
	kv := [][2]string{}
	if _, ok := r.PostForm["open_at"]; ok {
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
		kv = append(kv, [2]string{"open_at", rfc(open)}, [2]string{"close_at", rfc(end)})
	}
	if _, ok := r.PostForm["theme"]; ok {
		kv = append(kv, [2]string{"theme", theme(r.PostFormValue("theme"))})
	}
	if _, ok := r.PostForm["hero"]; ok {
		kv = append(kv, [2]string{"hero", pick(heroes, r.PostFormValue("hero"))})
	}
	if v, ok := r.PostForm["photo_shape"]; ok {
		kv = append(kv, [2]string{"photo_shape", map[bool]string{true: "round", false: ""}[len(v) > 0 && v[0] == "round"]})
	}
	for k, n := range settingText {
		if _, ok := r.PostForm[k]; ok {
			kv = append(kv, [2]string{k, clip(r.PostFormValue(k), n)})
		}
	}
	for _, f := range r.PostForm["has"] {
		key, ok := settingFlag[f]
		if !ok {
			continue
		}
		on := r.PostFormValue(f) == "1"
		if key != f { // hide_*
			on = !on
		}
		v := ""
		if on {
			v = "1"
		}
		kv = append(kv, [2]string{key, v})
	}
	for _, x := range kv {
		if err := s.DB.SetSetting(x[0], x[1]); err != nil {
			s.oops(w, r, wh, err)
			return
		}
	}
	back(w, r, "/admin", "saved")
}

// imageType: what the bytes are (never what the browser says); only formats that can't carry a script.
func imageType(b []byte) string {
	switch t := http.DetectContentType(b); t {
	case "image/png", "image/jpeg", "image/webp", "image/gif":
		return t
	}
	return ""
}

const maxLogo = 2 << 20

// adminLogo replaces the emblem in the band and on the landing, or (remove=1) brings it back.
func (s *Server) adminLogo(w http.ResponseWriter, r *http.Request, wh who) {
	if r.PostFormValue("remove") == "1" {
		if err := s.DB.DeleteImage("logo"); err != nil {
			s.oops(w, r, wh, err)
			return
		}
		back(w, r, "/admin#landing", "saved")
		return
	}
	f, _, err := r.FormFile("logo")
	if err != nil {
		back(w, r, "/admin#landing", "bad_image")
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxLogo+1))
	t := imageType(b)
	if err != nil || len(b) > maxLogo || t == "" {
		back(w, r, "/admin#landing", "bad_image")
		return
	}
	if err := s.DB.SetImage("logo", t, b, s.now()); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin#landing", "saved")
}

// adminFavicon replaces the browser tab's icon (and the phone's home-screen one), or (remove=1) brings back the built-in
// one: a square PNG from 32 to 1024 px.
func (s *Server) adminFavicon(w http.ResponseWriter, r *http.Request, wh who) {
	if r.PostFormValue("remove") == "1" {
		if err := s.DB.DeleteImage("favicon"); err != nil {
			s.oops(w, r, wh, err)
			return
		}
		back(w, r, "/admin#landing", "saved")
		return
	}
	f, _, err := r.FormFile("favicon")
	if err != nil {
		back(w, r, "/admin#landing", "bad_favicon")
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxLogo+1))
	if err != nil || len(b) > maxLogo || imageType(b) != "image/png" {
		back(w, r, "/admin#landing", "bad_favicon")
		return
	}
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width != c.Height || c.Width < 32 || c.Width > 1024 {
		back(w, r, "/admin#landing", "bad_favicon")
		return
	}
	if err := s.DB.SetImage("favicon", "image/png", b, s.now()); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin#landing", "saved")
}

// adminView: any admin sees the site as a student does (no panel link, no admin bits) until they turn it off. Only how
// pages look: the gates still check the role, so the panel stays theirs.
func (s *Server) adminView(w http.ResponseWriter, r *http.Request, wh who) {
	if r.PostFormValue("as") == "user" {
		s.setCookie(w, viewCookie, "user", 0)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.setCookie(w, viewCookie, "", -1)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

const viewCookie = "awards_view"

// media serves a stored image: the logo, or a collaborator's photo while the landing shows the credits. A ?v= names
// one version: the logo is cached for good, a photo for an hour (it must go soon after Delete my data).
func (s *Server) media(key string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := key
		if id := r.PathValue("id"); id != "" {
			n, err := strconv.ParseInt(id, 10, 64)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			if s.DB.Setting("hide_credits") == "1" {
				http.NotFound(w, r)
				return
			}
			list, err := s.DB.Collaborators()
			if err != nil {
				http.NotFound(w, r)
				return
			}
			for _, c := range list {
				if c.ID == n && c.Hidden {
					http.NotFound(w, r)
					return
				}
			}
			key = store.CollabPhoto(n)
		}
		im, err := s.DB.Image(key)
		if err != nil || im == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", im.Type)
		if key != "logo" && key != "favicon" {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		} else if r.URL.Query().Has("v") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=300")
		}
		w.Write(im.Data)
	}
}

func clip(v string, n int) string {
	v = strings.TrimSpace(v)
	if r := []rune(v); len(r) > n {
		v = string(r[:n])
	}
	return v
}

// links: the collaborator's links, one https URL a line (at most 6); false when one is not.
func links(v string) (string, bool) {
	ls := lines(v)
	for _, l := range ls {
		if u, err := url.Parse(l); err != nil || u.Scheme != "https" || u.Host == "" || len(l) > 300 {
			return "", false
		}
	}
	return strings.Join(ls, "\n"), len(ls) <= 6
}

func (s *Server) adminSaveCollaborator(w http.ResponseWriter, r *http.Request, wh who) {
	pos, _ := strconv.Atoi(r.PostFormValue("position"))
	c := &store.Collaborator{ID: pathID(r), Login: strings.ToLower(strings.TrimSpace(r.PostFormValue("login"))),
		Name: clip(r.PostFormValue("name"), 80), RoleEN: clip(r.PostFormValue("role_en"), 80), RoleES: clip(r.PostFormValue("role_es"), 80),
		Position: pos}
	ls, ok := links(r.PostFormValue("links"))
	switch {
	case c.Login != "" && !validLogin.MatchString(c.Login):
		back(w, r, "/admin#people", "bad_login")
		return
	case !ok:
		back(w, r, "/admin#people", "bad_url")
		return
	case c.Name == "" && c.Login == "":
		back(w, r, "/admin#people", "no_name")
		return
	}
	c.Links = ls
	var before store.Collaborator
	if c.ID != 0 {
		list, err := s.DB.Collaborators()
		if err != nil {
			s.oops(w, r, wh, err)
			return
		}
		for _, x := range list {
			if x.ID == c.ID {
				before = x
			}
		}
		if before.ID == 0 { // no such collaborator: nothing to save, no photo to keep for an id a new one may get
			http.NotFound(w, r)
			return
		}
	}
	// a new login, or one without a photo yet: its name and photo from 42 (two requests)
	var photo []byte
	if c.Login != "" && (c.Login != before.Login || before.PhotoAt == 0 || r.PostFormValue("photo") == "1") {
		name, b, err := s.profile(r.Context(), c.Login)
		if err != nil {
			slog.Warn("collaborator: 42 profile", "err", err)
		}
		if c.Name == "" {
			c.Name = name
		}
		photo = b
	}
	if c.Name == "" {
		c.Name = c.Login
	}
	if err := s.DB.SaveCollaborator(c); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	key := store.CollabPhoto(c.ID)
	var err error
	switch {
	case photo != nil:
		err = s.DB.SetImage(key, imageType(photo), photo, s.now())
	case c.Login != before.Login: // a photo is the login's: another login, or none, drops it
		err = s.DB.DeleteImage(key)
	}
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin#people", "saved")
}

// profile reads login's display name and small photo from 42; no request in dev (the logins are synthetic).
func (s *Server) profile(ctx context.Context, login string) (string, []byte, error) {
	if s.C.Dev {
		return "", nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	v, err := s.API.Get(ctx, "/v2/users/"+login, nil)
	if err != nil {
		return "", nil, err
	}
	u, _ := v.(map[string]any)
	img := core.Obj(u, "image")
	src := core.Str(core.Obj(img, "versions"), "small")
	if src == "" {
		src = core.Str(img, "link")
	}
	if src == "" {
		return core.Str(u, "displayname"), nil, nil
	}
	b, _, err := s.API.Avatar(ctx, src)
	if err != nil || imageType(b) == "" {
		return core.Str(u, "displayname"), nil, err
	}
	return core.Str(u, "displayname"), b, nil
}

func (s *Server) adminDeleteCollaborator(w http.ResponseWriter, r *http.Request, wh who) {
	if err := s.DB.DeleteCollaborator(pathID(r)); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin", "deleted")
}

// ownerCat: a category on the owner's page, with its tally and who voted for whom.
type ownerCat struct {
	C      store.Category
	Rows   []store.Tally
	Voters map[string][]string
	Total  int
	Not    []store.Person // signed in, no vote here
}

// adminOwner (the owner only): every category's votes with who cast them, in one place, and the latest sign-ins.
func (s *Server) adminOwner(w http.ResponseWriter, r *http.Request, wh who) {
	s.ownerPage(w, r, wh, nil)
}

func (s *Server) ownerPage(w http.ResponseWriter, r *http.Request, wh who, extra map[string]any) {
	secs, err := s.DB.Sections()
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	open := s.staffOpen(wh)
	var cats []ownerCat
	for _, x := range secs {
		for _, c := range x.Categories {
			rows, total, err := s.DB.Result(c.ID, open)
			if err != nil {
				s.oops(w, r, wh, err)
				return
			}
			voters, err := s.DB.VotesBy(c.ID, open)
			if err != nil {
				s.oops(w, r, wh, err)
				return
			}
			not, err := s.DB.NotVoted(c.ID)
			if err != nil {
				s.oops(w, r, wh, err)
				return
			}
			cats = append(cats, ownerCat{c, rows, voters, total, not})
		}
	}
	ins, err := s.DB.SignIns(1000)
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	inv, err := s.DB.Invites(s.now())
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	d := map[string]any{"Cats": cats, "SignIns": ins, "Invites": inv, "StaffOpen": open, "StaffActive": s.DB.Setting("staff_active"), "Base": strings.TrimRight(s.C.BaseURL, "/") + "/invite/"}
	maps.Copy(d, extra)
	s.render(w, r, wh, "owner", http.StatusOK, d)
}

const inviteTTL = 24 * time.Hour

// staffCheck says why a /v2/users/:login answer can't have a link: "" when it is 42 Madrid's staff, current or former
// (an account that left keeps staff? and loses active?; owner 2026-12-17).
func staffCheck(u map[string]any, now time.Time) string {
	role, kind, reason := rules.Who(u, now)
	switch {
	case reason == "campus":
		return "own.inv_campus"
	case role != rules.Voter || kind != core.Staff:
		return "own.inv_notstaff"
	}
	return ""
}

// adminInvite (the owner only): personal sign-in links for 42 Madrid's staff, who can't use the awards' 42 app (42
// lets staff use only apps staff own and certify). Each login is read with the app's token: it must exist and be
// staff, current or former, with Madrid as primary campus. A login with an unused link keeps it.
func (s *Server) adminInvite(w http.ResponseWriter, r *http.Request, wh who) {
	logins := strings.Fields(strings.NewReplacer(",", " ", ";", " ").Replace(strings.ToLower(r.PostFormValue("logins"))))
	if len(logins) > 100 {
		logins = logins[:100]
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	var msgs []Msg
	for _, login := range logins {
		if !validLogin.MatchString(login) {
			msgs = append(msgs, msg("own.inv_bad", login))
			continue
		}
		v, err := s.API.Get(ctx, "/v2/users/"+login, nil)
		u, _ := v.(map[string]any)
		if err != nil || u == nil {
			msgs = append(msgs, msg("own.inv_missing", login))
			continue
		}
		if why := staffCheck(u, s.now()); why != "" {
			msgs = append(msgs, msg(why, login))
			continue
		}
		_, made, err := s.DB.CreateInvite(store.Invite{Login: login, Name: core.Str(u, "displayname"), ID: int64(core.Int(u, "id"))}, inviteTTL, s.now())
		if err != nil {
			s.oops(w, r, wh, err)
			return
		}
		msgs = append(msgs, msg(map[bool]string{true: "own.inv_made", false: "own.inv_kept"}[made], login))
	}
	slog.Info("staff invites", "asked", len(logins))
	s.ownerPage(w, r, wh, map[string]any{"InviteMsgs": msgs})
}

// madridStaff: every 42 Madrid account tagged staff, current or former (an account that left keeps staff?), from one
// list read; logins the site can't take and 3b3- service accounts left out.
func (s *Server) madridStaff(ctx context.Context) ([]map[string]any, error) {
	var staff []map[string]any
	err := s.API.Pages(ctx, fmt.Sprintf("/v2/campus/%d/users", core.MadridCampus), url.Values{"filter[staff?]": {"true"}}, 1,
		func(context.Context) error { return nil }, func(b []any) {
			for _, x := range b {
				if u, _ := x.(map[string]any); u != nil && core.Bool(u, "staff?") {
					if l := core.Str(u, "login"); validLogin.MatchString(l) && !strings.HasPrefix(l, "3b3-") {
						staff = append(staff, u)
					}
				}
			}
		})
	return staff, err
}

// adminStaffNominees (the owner only): every staff account of 42 Madrid, current or former, as a nominee of every
// staff-only category, with their 42 photo when none is kept yet (one CDN request each).
func (s *Server) adminStaffNominees(w http.ResponseWriter, r *http.Request, wh who) {
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Minute)
	defer cancel()
	staff, err := s.madridStaff(ctx)
	if err != nil {
		s.ownerPage(w, r, wh, map[string]any{"InviteMsgs": []Msg{msg("own.inv_list_err")}})
		return
	}
	secs, err := s.DB.Sections()
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	added, cats, photos := 0, 0, 0
	for _, x := range secs {
		for _, c := range x.Categories {
			if !c.StaffOnly {
				continue
			}
			cats++
			have, err := s.DB.Nominees(c.ID)
			if err != nil {
				s.oops(w, r, wh, err)
				return
			}
			for _, u := range staff {
				login := core.Str(u, "login")
				if slices.ContainsFunc(have, func(p store.Person) bool { return p.Login == login }) {
					continue
				}
				if err := s.DB.AddNominee(c.ID, store.Person{Login: login, Name: core.Str(u, "displayname")}); err != nil {
					s.oops(w, r, wh, err)
					return
				}
				added++
			}
		}
	}
	for _, u := range staff {
		img := core.Obj(u, "image")
		src, key := core.Str(core.Obj(img, "versions"), "small"), store.UserPhoto(core.Str(u, "login"))
		if src == "" || s.DB.ImageAt(key) != 0 {
			continue
		}
		if b, _, err := s.API.Avatar(ctx, src); err == nil && imageType(b) != "" {
			if s.DB.SetImage(key, imageType(b), b, s.now()) == nil {
				photos++
			}
		}
	}
	slog.Info("staff nominees", "staff", len(staff), "added", added, "categories", cats, "photos", photos)
	s.ownerPage(w, r, wh, map[string]any{"InviteMsgs": []Msg{msg("own.nom_all", len(staff), added, cats, photos)}})
}

// adminInviteAll (the owner only): a link for every staff account of 42 Madrid, current or former, from one list read.
func (s *Server) adminInviteAll(w http.ResponseWriter, r *http.Request, wh who) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	staff, err := s.madridStaff(ctx)
	if err != nil {
		s.ownerPage(w, r, wh, map[string]any{"InviteMsgs": []Msg{msg("own.inv_list_err")}})
		return
	}
	made := 0
	for _, u := range staff {
		login := core.Str(u, "login")
		_, n, err := s.DB.CreateInvite(store.Invite{Login: login, Name: core.Str(u, "displayname"), ID: int64(core.Int(u, "id"))}, inviteTTL, s.now())
		if err != nil {
			s.oops(w, r, wh, err)
			return
		}
		if n {
			made++
		}
	}
	slog.Info("staff invites, all", "staff", len(staff), "made", made)
	s.ownerPage(w, r, wh, map[string]any{"InviteMsgs": []Msg{msg("own.inv_all", len(staff), made)}})
}

// adminInviteDelete (the owner only): takes back a login's unused link.
func (s *Server) adminInviteDelete(w http.ResponseWriter, r *http.Request, wh who) {
	if err := s.DB.RevokeInvite(r.PathValue("login")); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	s.ownerPage(w, r, wh, nil)
}

// invite shows whom a link signs in, with the policy's box; looking spends nothing (a chat's preview opens links).
func (s *Server) invite(w http.ResponseWriter, r *http.Request) {
	in, err := s.DB.Invite(r.PathValue("token"), false, s.now())
	if err != nil || in == nil {
		s.fail(w, r, s.whoIs(r), http.StatusGone, "err.invite")
		return
	}
	s.render(w, r, s.whoIs(r), "invite", http.StatusOK, map[string]any{"In": in})
}

// inviteUse signs the link's person in, as the 42 callback would, once the policy is accepted; the link is spent.
func (s *Server) inviteUse(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		s.fail(w, r, who{}, http.StatusForbidden, "err.form")
		return
	}
	if r.PostFormValue("accept") != "1" {
		http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
		return
	}
	now := s.now()
	in, err := s.DB.Invite(r.PathValue("token"), true, now)
	if err != nil || in == nil {
		s.fail(w, r, who{}, http.StatusGone, "err.invite")
		return
	}
	if err := s.DB.SaveUser(store.User{ID: in.ID, Login: in.Login, Name: in.Name, Kind: string(core.Staff),
		ConsentVersion: PolicyVersion, ConsentAt: now, FirstSeen: now}); err != nil {
		s.oops(w, r, who{}, err)
		return
	}
	if err := s.DB.RecordSignIn(in.Login, string(core.Staff), now); err != nil {
		slog.Warn("sign-in log", "err", err)
	}
	sid, err := s.DB.CreateSession(in.Login, sessionTTL, now)
	if err != nil {
		s.oops(w, r, who{}, err)
		return
	}
	s.setCookie(w, sessionCookie, sid, int(sessionTTL.Seconds()))
	slog.Info("sign-in", "kind", core.Staff, "via", "invite")
	http.Redirect(w, r, "/vote", http.StatusSeeOther)
}

// adminHideCollaborator: on=1 takes a collaborator off the landing, on=0 puts them back.
func (s *Server) adminHideCollaborator(w http.ResponseWriter, r *http.Request, wh who) {
	if err := s.DB.SetCollaboratorHidden(pathID(r), r.PostFormValue("on") == "1"); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin#people", "saved")
}

// adminDraft: on=1 hides a category, or a whole section, from everyone but the admins; on=0 shows it again.
func (s *Server) adminDraft(w http.ResponseWriter, r *http.Request, wh who) {
	var cat, sec int64
	if strings.Contains(r.URL.Path, "/sections/") {
		sec = pathID(r)
	} else {
		cat = pathID(r)
	}
	if err := s.DB.SetDraft(cat, sec, r.PostFormValue("on") == "1"); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin#categories", "saved")
}

// adminSetAdmin (owners only): gives a login the admin or co_admin role, or takes it away with remove=1.
func (s *Server) adminSetAdmin(w http.ResponseWriter, r *http.Request, wh who) {
	login, role := strings.ToLower(strings.TrimSpace(r.PostFormValue("login"))), r.PostFormValue("role")
	if !validLogin.MatchString(login) {
		back(w, r, "/admin#people", "bad_login")
		return
	}
	if r.PostFormValue("remove") == "1" {
		if err := s.DB.RemoveAdmin(login); err != nil {
			s.oops(w, r, wh, err)
			return
		}
		back(w, r, "/admin#people", "deleted")
		return
	}
	if role != "admin" && role != "co_admin" {
		back(w, r, "/admin#people", "bad_role")
		return
	}
	if err := s.DB.SetAdmin(login, role); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, "/admin#people", "saved")
}

func (s *Server) adminSaveSection(w http.ResponseWriter, r *http.Request, wh who) {
	pos, _ := strconv.Atoi(r.PostFormValue("position"))
	x := &store.Section{ID: pathID(r), TitleEN: clip(r.PostFormValue("title_en"), 120),
		TitleES: clip(r.PostFormValue("title_es"), 120), Position: pos}
	// a window given (either end) goes to every category of the section; none leaves theirs
	from, ok1 := madridTime(r.PostFormValue("vote_from"))
	to, ok2 := madridTime(r.PostFormValue("vote_to"))
	window := !from.IsZero() || !to.IsZero()
	if !ok1 || !ok2 || window && (from.IsZero() || to.IsZero() || !to.After(from)) {
		back(w, r, "/admin#categories", "bad_date")
		return
	}
	if err := s.DB.SaveSection(x); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	if window {
		if err := s.DB.SetSectionWindow(x.ID, from, to); err != nil {
			s.oops(w, r, wh, err)
			return
		}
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
	c := &store.Category{ID: pathID(r), SectionID: sec, TitleEN: clip(f("title_en"), 120), TitleES: clip(f("title_es"), 120),
		DescEN: clip(f("desc_en"), 600), DescES: clip(f("desc_es"), 600), Position: pos, Mode: f("mode"),
		From: from, To: to, AllowChange: f("allow_change") == "1", ShowPhotos: f("show_photos") == "1", StrikeVetoed: f("vetoed") == "strike",
		Draft: f("draft") == "1", StaffOnly: f("staff_only") == "1"}
	to0 := "/admin"
	if c.ID > 0 {
		to0 = "/admin/categories/" + r.PathValue("id")
		if old, err := s.DB.Category(c.ID); err == nil {
			c.Released, c.Reveal = old.Released, old.Reveal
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
		slog.Warn("admin: save category", "err", err)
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
	switch {
	case r.URL.Path == "/admin/release": // every section's
	case strings.HasPrefix(r.URL.Path, "/admin/sections/"):
		sec = pathID(r)
	default:
		cat = pathID(r)
		to = "/admin/categories/" + r.PathValue("id")
	}
	f := r.PostFormValue
	at, ok := madridTime(f("at"))
	if !ok {
		back(w, r, to, "bad_date")
		return
	}
	top, _ := strconv.Atoi(f("top"))
	if top != 1 && top != 3 {
		top = 0
	}
	rv := store.Reveal{Top: top, Pct: f("pct") == "1", Votes: f("votes") == "1", Names: f("names") == "1", At: at}
	secs := []int64{sec}
	if cat == 0 && sec == 0 {
		all, err := s.DB.Sections()
		if err != nil {
			s.oops(w, r, wh, err)
			return
		}
		secs = secs[:0]
		for _, x := range all {
			secs = append(secs, x.ID)
		}
	}
	held := 0
	for _, sec := range secs {
		n, err := s.DB.Release(cat, sec, f("released") == "1", rv, s.now())
		if err != nil {
			s.oops(w, r, wh, err)
			return
		}
		held += n
	}
	switch {
	case !at.IsZero() && held > 0:
		back(w, r, to, "scheduled_held")
	case !at.IsZero():
		back(w, r, to, "scheduled")
	case held > 0:
		back(w, r, to, "not_closed")
	default:
		back(w, r, to, "saved")
	}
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
	if u.Kind == "staff" && u.ConsentVersion < store.StaffConsent {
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
	secs, res, err := s.resultViews(false, s.staffOpen(wh))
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

// takePhoto keeps everyone's small 42 photo, for their profile and the categories that show nominees' photos: once a
// week at most, in the background (one CDN request), never in dev (synthetic logins).
func (s *Server) takePhoto(me map[string]any, login string, now time.Time) {
	img := core.Obj(me, "image")
	src := core.Str(core.Obj(img, "versions"), "small")
	if src == "" {
		src = core.Str(img, "link")
	}
	if src == "" || s.C.Dev || now.Unix()-s.DB.ImageAt(store.UserPhoto(login)) < 7*86400 {
		return
	}
	db, api, key := s.DB, s.API, store.UserPhoto(login)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		b, _, err := api.Avatar(ctx, src)
		if err != nil || imageType(b) == "" {
			return
		}
		if _, err := db.User(login); err != nil { // deleted their data meanwhile
			return
		}
		db.SetImage(key, imageType(b), b, now)
	}()
}

// userPhoto serves a nominee's photo to whoever is signed in; an hour of private cache (it must go soon after Delete
// my data).
func (s *Server) userPhoto(w http.ResponseWriter, r *http.Request, wh who) {
	im, err := s.DB.Image(store.UserPhoto(r.PathValue("login")))
	if err != nil || im == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", im.Type)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Write(im.Data)
}

// banner serves a category's banner (nothing personal: public, cached for good under its ?v=).
func (s *Server) banner(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("cat"), 10, 64)
	im, _ := s.DB.Image(store.Banner(id))
	if err != nil || im == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", im.Type)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Write(im.Data)
}

// adminBanner sets a category's banner (an image up to 2 MB), or (remove=1) takes it away.
func (s *Server) adminBanner(w http.ResponseWriter, r *http.Request, wh who) {
	id := pathID(r)
	to := "/admin/categories/" + strconv.FormatInt(id, 10)
	if c, err := s.DB.Category(id); err != nil || c == nil {
		http.NotFound(w, r)
		return
	}
	if r.PostFormValue("remove") == "1" {
		if err := s.DB.DeleteImage(store.Banner(id)); err != nil {
			s.oops(w, r, wh, err)
			return
		}
		back(w, r, to, "saved")
		return
	}
	f, _, err := r.FormFile("banner")
	if err != nil {
		back(w, r, to, "bad_image")
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxLogo+1))
	t := imageType(b)
	if err != nil || len(b) > maxLogo || t == "" {
		back(w, r, to, "bad_image")
		return
	}
	if err := s.DB.SetImage(store.Banner(id), t, b, s.now()); err != nil {
		s.oops(w, r, wh, err)
		return
	}
	back(w, r, to, "saved")
}
