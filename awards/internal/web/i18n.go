package web

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"ravazque.info/server/core"

	"ravazque.info/awards/internal/store"
)

var langs = []string{"en", "es"}

func loadTexts() (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	for _, l := range langs {
		b, err := files.ReadFile("i18n/" + l + ".json")
		if err != nil {
			return nil, err
		}
		m := map[string]string{}
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, fmt.Errorf("i18n/%s.json: %w", l, err)
		}
		out[l] = m
	}
	for k := range out["en"] {
		if _, ok := out["es"][k]; !ok {
			return nil, fmt.Errorf("i18n: %q missing in es", k)
		}
	}
	for k := range out["es"] {
		if _, ok := out["en"][k]; !ok {
			return nil, fmt.Errorf("i18n: %q missing in en", k)
		}
	}
	return out, nil
}

// lang: the cookie the switch sets, else Spanish whatever the browser asks (owner, 2026-12-16).
func lang(r *http.Request) string {
	if c, err := r.Cookie(langCookie); err == nil && (c.Value == "en" || c.Value == "es") {
		return c.Value
	}
	return "es"
}

// page is what every template gets: the language, who is signed in, and the page's own data in D.
type page struct {
	L, Other   string
	Mode       string // light or dark when picked (/mode), else empty: the system decides
	Name, Path string
	User       *store.User
	Admin      bool // any role: the panel
	Manager    bool // owner or admin: the event's settings and the collaborators
	Owner      bool // AWARDS_ADMINS: who runs the panel
	Ticker     []string
	Theme      string
	Logo       string // the emblem's URL: the owner's upload, else the built-in one
	Favicon    string // the tab's icon: the owner's upload, else the built-in one
	Viewing    bool   // an admin seeing the site as a student (adminView)
	Event      event
	V          string // the static files' version, so a deploy is never hidden by the hour of cache
	CSRF       string
	Controller string
	Contact    string
	Policy     int
	PolicyDate string
	Dev        bool
	Live       bool // make awards-dev-live: static/live.js reloads the page after a rebuild
	D          any
	texts      map[string]string
	now        time.Time // the page's clock, for the countdowns (Next)
}

func (s *Server) page(r *http.Request, wh who, d any) page {
	l := lang(r)
	ev := s.shown()
	var mode string
	if c, err := r.Cookie(modeCookie); err == nil && (c.Value == "light" || c.Value == "dark") {
		mode = c.Value
	}
	p := page{L: l, Other: map[string]string{"en": "es", "es": "en"}[l], Name: s.C.Name, Path: r.URL.Path, User: wh.user,
		Controller: s.C.ControllerName, Contact: s.C.ContactEmail, Policy: PolicyVersion, PolicyDate: PolicyUpdated, Dev: s.C.Dev, Live: s.C.Live, D: d, texts: s.texts[l], V: s.assetV, Theme: ev.Theme, Mode: mode, now: s.now()}
	if n := p.Pick(ev.NameEN, ev.NameES); n != "" {
		p.Name = n
	}
	if !ev.HideTicker {
		p.Ticker = lines(p.Pick(ev.TickerEN, ev.TickerES))
	}
	if n, err := strconv.Atoi(r.URL.Query().Get("hero")); err == nil && n >= 1 && n <= len(heroes) && r.URL.Path == "/" {
		ev.Hero = heroes[n-1] // ?hero=1|2|3: try a layout of the landing's head without saving it
	}
	p.Event = ev
	if at := s.DB.ImageAt("logo"); at != 0 {
		p.Logo = "/media/logo?v=" + strconv.FormatInt(at, 10)
	}
	p.Favicon = "/static/favicon.png?v=" + s.assetV
	if at := s.DB.ImageAt("favicon"); at != 0 {
		p.Favicon = "/media/favicon?v=" + strconv.FormatInt(at, 10)
	}
	if wh.user != nil {
		role := s.role(wh.user.Login)
		p.Admin, p.Manager, p.Owner, p.CSRF = role != "", role == "owner" || role == "admin", role == "owner", wh.sess.CSRF
		if c, err := r.Cookie(viewCookie); err == nil && c.Value == "user" && p.Admin {
			p.Admin, p.Manager, p.Owner, p.Viewing = false, false, false, true
		}
	}
	return p
}

// Tab is the event's name in the browser's tab (tabName).
func (p page) Tab() string { return tabName(p.Name) }

// tabName: an all-capitals name with one capital a word and its hyphens closed up; any other, as written.
func tabName(n string) string {
	if n != strings.ToUpper(n) {
		return n
	}
	prev := ' '
	n = strings.Map(func(r rune) rune {
		first := !unicode.IsLetter(prev)
		prev = r
		if first {
			return r
		}
		return unicode.ToLower(r)
	}, n)
	return strings.ReplaceAll(n, " - ", "-")
}

// T is the text for key, formatted with args; a missing key shows itself (the i18n test keeps them in step).
func (p page) T(key string, args ...any) string {
	v, ok := p.texts[key]
	if !ok {
		return key
	}
	if len(args) > 0 {
		return fmt.Sprintf(v, args...)
	}
	return v
}

// Msg is a text to show later: its key and the values it takes.
type Msg struct {
	Key  string
	Args []any
}

func msg(key string, args ...any) Msg { return Msg{key, args} }

// M shows a Msg.
func (p page) M(m Msg) string { return p.T(m.Key, m.Args...) }

// SecTitle is a section's title; one without a title is named after the event, so renaming the event renames it.
func (p page) SecTitle(en, es string) string {
	if t := p.Pick(en, es); t != "" {
		return t
	}
	return p.Name
}

// Pick returns the English or the Spanish text, falling back to the other one when empty.
func (p page) Pick(en, es string) string {
	if p.L == "es" && es != "" || en == "" {
		return es
	}
	return en
}

// Date in Madrid's time; empty for an unset one.
func (p page) Date(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(core.Madrid).Format("02/01/2006 15:04")
}

// DayTime splits t for a big figure: the day and month, then the year and time.
func (p page) DayTime(t time.Time) [2]string {
	t = t.In(core.Madrid)
	return [2]string{t.Format("02/01"), t.Format("2006 · 15:04")}
}

// Pct is n's share of total with one decimal, written with the language's decimal mark.
func (p page) Pct(n, total int) string {
	if total == 0 {
		return "0"
	}
	v := fmt.Sprintf("%.1f", float64(n)*100/float64(total))
	if p.L == "es" {
		v = strings.Replace(v, ".", ",", 1)
	}
	return v
}

// Under tells whether the page is at path or below it, for the band's aria-current.
// Themes lists the palettes for the admin's choice.
func (p page) Themes() []string { return themes }

// Heroes lists the landing head's layouts for the admin's choice.
func (p page) Heroes() []string { return heroes }

func (p page) Under(path string) bool {
	return p.Path == path || strings.HasPrefix(p.Path, path+"/")
}

// Input is a time as a datetime-local value, in Madrid's time.
func (p page) Input(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(core.Madrid).Format("2006-01-02T15:04")
}

// hue: the colour of a person without a photo (a login, or a credit's name), one of twelve (site.css .av.h0…h11: the
// CSP allows no inline style), steady for a login.
func hue(login string) int {
	h := fnv.New32a()
	h.Write([]byte(login))
	return int(h.Sum32() % 12)
}

// linkKind names a link's site for its icon and label: github, linkedin, instagram, x, 42, else web.
func linkKind(v string) string {
	u, err := url.Parse(v)
	if err != nil {
		return "web"
	}
	h := strings.TrimPrefix(u.Hostname(), "www.")
	for _, k := range []struct{ host, kind string }{{"github.com", "github"}, {"linkedin.com", "linkedin"}, {"instagram.com", "instagram"},
		{"x.com", "x"}, {"twitter.com", "x"}, {"42.fr", "42"}} {
		if h == k.host || strings.HasSuffix(h, "."+k.host) {
			return k.kind
		}
	}
	return "web"
}

func (s *Server) loadPages() (map[string]*template.Template, error) {
	funcs := template.FuncMap{
		"hue": hue,
		// catForm and states hand a partial both the page and its own data
		// catForm: a category's form; a new one gets its section (fixed, no select) as sec
		"catForm": func(p page, c any, secs any, sec int64) map[string]any {
			fixed := c == nil
			if v, ok := c.(catView); ok {
				sec = v.SectionID
			}
			return map[string]any{"P": p, "C": c, "Sections": secs, "Sec": sec, "Fixed": fixed}
		},
		"states": func(p page, rows any) map[string]any { return map[string]any{"P": p, "Rows": rows} },
		"collabForm": func(p page, c any) map[string]any {
			if c == nil {
				return map[string]any{"P": p}
			}
			return map[string]any{"P": p, "C": c}
		},
		"credits": func(p page, c any) map[string]any { return map[string]any{"P": p, "C": c} },
		"cd":      func(n *next, big bool) map[string]any { return map[string]any{"N": n, "Big": big} },
		"lines":   lines,
		"releaseForm": func(p page, action string, r any) map[string]any {
			rv, _ := r.(store.Reveal) // nil: the defaults
			return map[string]any{"P": p, "Action": action, "R": rv}
		},
		"hasPrefix": strings.HasPrefix,
		"unix":      func(n int64) time.Time { return time.Unix(n, 0) },
		"withPage":  func(p page, d any) map[string]any { return map[string]any{"P": p, "D": d} },
		"relState":  func(p page, c catView) map[string]any { return map[string]any{"P": p, "C": c} },
		// window: the voting window the section's categories share; zero when they differ
		"window": func(cats []catView) store.Category {
			if len(cats) == 0 {
				return store.Category{}
			}
			w := cats[0].Category
			for _, c := range cats[1:] {
				if !c.From.Equal(w.From) || !c.To.Equal(w.To) {
					return store.Category{}
				}
			}
			return w
		},
		"linkKind": linkKind,
	}
	names, err := fs.Glob(files, "templates/*.html")
	if err != nil {
		return nil, err
	}
	out := map[string]*template.Template{}
	for _, n := range names {
		name := strings.TrimSuffix(strings.TrimPrefix(n, "templates/"), ".html")
		if name == "layout" {
			continue
		}
		t, err := template.New(name).Funcs(funcs).ParseFS(files, "templates/layout.html", n)
		if err != nil {
			return nil, err
		}
		out[name] = t
	}
	return out, nil
}

func (s *Server) setLang(w http.ResponseWriter, r *http.Request) {
	l := r.PathValue("l")
	if l == "en" || l == "es" {
		s.setCookie(w, langCookie, l, 365*24*3600)
	}
	goBack(w, r)
}

func (s *Server) setMode(w http.ResponseWriter, r *http.Request) {
	if m := r.PathValue("m"); m == "light" || m == "dark" {
		s.setCookie(w, modeCookie, m, 365*24*3600)
	}
	goBack(w, r)
}

// goBack returns to ?back= when it is a path of this site, else to the landing.
func goBack(w http.ResponseWriter, r *http.Request) {
	if back := r.URL.Query().Get("back"); isLocalURL(back) {
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// isLocalURL: a path of this site (CodeQL knows a check by this name). Browsers read \ as / and drop control characters:
// "/<tab>/evil.test" would leave the site.
func isLocalURL(u string) bool {
	return strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//") && !strings.HasPrefix(u, "/\\") && !strings.ContainsFunc(u, unicode.IsControl)
}
