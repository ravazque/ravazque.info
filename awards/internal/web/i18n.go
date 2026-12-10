package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"time"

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

// lang: the cookie, else Spanish when the browser asks for it first, else English.
func lang(r *http.Request) string {
	if c, err := r.Cookie(langCookie); err == nil && (c.Value == "en" || c.Value == "es") {
		return c.Value
	}
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "es") {
		return "es"
	}
	return "en"
}

// page is what every template gets: the language, who is signed in, and the page's own data in D.
type page struct {
	L, Other   string
	Name, Path string
	User       *store.User
	Admin      bool
	Owner      bool // AWARDS_ADMINS: settings and collaborators
	CSRF       string
	Controller string
	Contact    string
	Policy     int
	PolicyDate string
	Dev        bool
	D          any
	texts      map[string]string
}

func (s *Server) page(r *http.Request, wh who, d any) page {
	l := lang(r)
	ev := s.event()
	p := page{L: l, Other: map[string]string{"en": "es", "es": "en"}[l], Name: s.C.Name, Path: r.URL.Path, User: wh.user,
		Controller: s.C.ControllerName, Contact: s.C.ContactEmail, Policy: PolicyVersion, PolicyDate: PolicyUpdated, Dev: s.C.Dev, D: d, texts: s.texts[l]}
	if n := p.Pick(ev.NameEN, ev.NameES); n != "" {
		p.Name = n
	}
	if wh.user != nil {
		p.Admin, p.Owner, p.CSRF = s.isAdmin(wh.user.Login), s.C.Admins[wh.user.Login], wh.sess.CSRF
	}
	return p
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

func (s *Server) loadPages() (map[string]*template.Template, error) {
	funcs := template.FuncMap{
		// catForm and states hand a partial both the page and its own data
		"catForm": func(p page, c any, secs any) map[string]any {
			var sec int64
			if v, ok := c.(catView); ok {
				sec = v.SectionID
			}
			return map[string]any{"P": p, "C": c, "Sections": secs, "Sec": sec}
		},
		"states": func(p page, rows any) map[string]any { return map[string]any{"P": p, "Rows": rows} },
		"collabForm": func(p page, c any) map[string]any {
			if c == nil {
				return map[string]any{"P": p}
			}
			return map[string]any{"P": p, "C": c}
		},
		"credits": func(p page, c any) map[string]any { return map[string]any{"P": p, "C": c} },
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
	back := r.URL.Query().Get("back")
	if !strings.HasPrefix(back, "/") || strings.HasPrefix(back, "//") || strings.HasPrefix(back, "/\\") {
		back = "/"
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}
