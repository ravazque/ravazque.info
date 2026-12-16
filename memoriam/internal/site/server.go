// Package site: memoriam.ravazque.info, 42 Madrid's students taken by the black hole, as an opening crawl. Signed in with
// ravazque.info's 42 app under its access rule; nothing about visitors is stored (a signed cookie holds the login).
package site

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"ravazque.info/server/api42"
	"ravazque.info/server/core"
)

//go:embed templates static
var files embed.FS

const (
	sessionCookie = "__Host-memoriam"
	stateCookie   = "__Host-memoriam_state"
	sessionTTL    = 7 * 24 * time.Hour
	refreshEvery  = 24 * time.Hour
	csp           = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; form-action 'self' https://api.intra.42.fr; frame-ancestors 'none'; base-uri 'none'"
)

type Config struct {
	BaseURL, ClientID string
	Key               []byte // signs the session cookie
	DataDir           string // people.json and photos/
	OptOut            map[string]bool
	Contact           string
	Dev               bool // /dev/login signs in without 42 (localhost only: main checks)
}

type Server struct {
	C    Config
	API  *api42.Client
	now  func() time.Time
	mux  *http.ServeMux
	tpl  *template.Template
	mu   sync.RWMutex
	list []Person
	by   map[string]Person
	at   time.Time // when the list was read from 42
	busy chan struct{}
}

var validLogin = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

func New(c Config, api *api42.Client) (*Server, error) {
	tpl, err := template.ParseFS(files, "templates/*.html")
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(c.DataDir, "photos"), 0o700); err != nil {
		return nil, err
	}
	for login := range c.OptOut { // whoever asked out: their stored photo goes too
		if validLogin.MatchString(login) {
			os.Remove(filepath.Join(c.DataDir, "photos", login))
		}
	}
	s := &Server{C: c, API: api, now: time.Now, tpl: tpl, by: map[string]Person{}, busy: make(chan struct{}, 4)}
	s.load()
	static, _ := fs.Sub(files, "static")
	m := http.NewServeMux()
	m.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	m.HandleFunc("GET /{$}", s.home)
	m.HandleFunc("GET /privacy", s.privacy)
	m.HandleFunc("GET /auth/login", s.login)
	m.HandleFunc("GET /auth/callback", s.callback)
	m.HandleFunc("POST /logout", s.logout)
	m.HandleFunc("GET /photo/{login}", s.photo)
	m.HandleFunc("GET /dev/login", s.devLogin)
	s.mux = m
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	if r.Method == "POST" && r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	s.mux.ServeHTTP(w, r)
}

// ---- the list

func (s *Server) set(list []Person, at time.Time) {
	by := make(map[string]Person, len(list))
	for _, p := range list {
		by[p.Login] = p
	}
	s.mu.Lock()
	s.list, s.by, s.at = list, by, at
	s.mu.Unlock()
}

type saved struct {
	At     time.Time `json:"at"`
	People []Person  `json:"people"`
}

// people.json keeps the photo URLs too (the browser never gets them)
type savedPerson struct {
	Person
	Photo string `json:"photo"`
}

func (s *Server) file() string { return filepath.Join(s.C.DataDir, "people.json") }

func (s *Server) load() {
	b, err := os.ReadFile(s.file())
	if err != nil {
		return
	}
	var v struct {
		At     time.Time     `json:"at"`
		People []savedPerson `json:"people"`
	}
	if json.Unmarshal(b, &v) != nil {
		return
	}
	list := make([]Person, 0, len(v.People))
	for _, p := range v.People {
		if !s.C.OptOut[p.Login] { // a login opted out since the last read goes at once
			p.Person.Photo = p.Photo
			list = append(list, p.Person)
		}
	}
	s.set(list, v.At)
}

func (s *Server) save(list []Person, at time.Time) error {
	out := struct {
		At     time.Time     `json:"at"`
		People []savedPerson `json:"people"`
	}{At: at}
	for _, p := range list {
		out.People = append(out.People, savedPerson{p, p.Photo})
	}
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}
	tmp := s.file() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.file())
}

// Refresh reads 42 Madrid's 42cursus students again (~30 requests) and keeps who fell in the black hole.
func (s *Server) Refresh(ctx context.Context) error {
	var mu sync.Mutex
	var rows []any
	start, n := s.now(), s.API.Requests()
	err := s.API.Pages(ctx, "/v2/cursus/"+strconv.Itoa(core.MainCursus)+"/cursus_users",
		url.Values{"filter[campus_id]": {strconv.Itoa(core.MadridCampus)}}, 2, func(context.Context) error { return nil },
		func(b []any) { mu.Lock(); rows = append(rows, b...); mu.Unlock() })
	if err != nil {
		return err
	}
	now := s.now()
	list := Fold(rows, now, s.C.OptOut)
	s.set(list, now)
	slog.Info("memoriam: read", "students", len(rows), "black_hole", len(list), "requests", s.API.Requests()-n, "took", now.Sub(start).Round(time.Second))
	return s.save(list, now)
}

// Run refreshes the list once a day (and at start when it is missing or older).
func (s *Server) Run(ctx context.Context) {
	for {
		s.mu.RLock()
		due := s.at.IsZero() || s.now().Sub(s.at) >= refreshEvery
		s.mu.RUnlock()
		if due {
			if err := s.Refresh(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("memoriam: refresh", "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}

// ---- sessions and 42 sign-in

func (s *Server) user(r *http.Request) string {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	login, _ := verify(s.C.Key, c.Value, s.now())
	return login
}

func (s *Server) cookie(w http.ResponseWriter, name, value string, age int) {
	if age < 0 {
		value = ""
	}
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: age, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	b := make([]byte, 24)
	rand.Read(b)
	state := base64.RawURLEncoding.EncodeToString(b)
	s.cookie(w, stateCookie, state, 600)
	q := url.Values{"client_id": {s.C.ClientID}, "redirect_uri": {s.C.BaseURL + "/auth/callback"}, "response_type": {"code"},
		"scope": {"public"}, "state": {state}}
	http.Redirect(w, r, s.API.Base+"/oauth/authorize?"+q.Encode(), http.StatusTemporaryRedirect)
}

func (s *Server) callback(w http.ResponseWriter, r *http.Request) {
	code, state := r.URL.Query().Get("code"), r.URL.Query().Get("state")
	c, err := r.Cookie(stateCookie)
	if code == "" || state == "" || err != nil || subtle.ConstantTimeCompare([]byte(state), []byte(c.Value)) != 1 {
		http.Error(w, "Inicio de sesión no válido. Vuelve a empezar.", http.StatusBadRequest)
		return
	}
	s.cookie(w, stateCookie, "", -1)
	tok, err := s.API.ExchangeCode(r.Context(), code)
	if err != nil {
		http.Redirect(w, r, "/?e=signin", http.StatusSeeOther)
		return
	}
	me, err := s.API.Me(r.Context(), tok) // the user's token proves who they are and is dropped
	if err != nil {
		http.Redirect(w, r, "/?e=signin", http.StatusSeeOther)
		return
	}
	if ok, _ := core.Access(me, s.now()); !ok {
		http.Redirect(w, r, "/?e=refused", http.StatusSeeOther)
		return
	}
	s.cookie(w, sessionCookie, sign(s.C.Key, core.Str(me, "login"), s.now().Add(sessionTTL)), int(sessionTTL.Seconds()))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.cookie(w, sessionCookie, "", -1)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) devLogin(w http.ResponseWriter, r *http.Request) {
	if !s.C.Dev {
		http.NotFound(w, r)
		return
	}
	s.cookie(w, sessionCookie, sign(s.C.Key, "dev", s.now().Add(sessionTTL)), int(sessionTTL.Seconds()))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ---- pages

func (s *Server) render(w http.ResponseWriter, name string, d map[string]any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	d["Dev"] = s.C.Dev
	if err := s.tpl.ExecuteTemplate(w, name, d); err != nil {
		slog.Warn("memoriam: render", "page", name, "err", err)
	}
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	login := s.user(r)
	if login == "" {
		s.render(w, "landing.html", map[string]any{"Err": r.URL.Query().Get("e")})
		return
	}
	s.mu.RLock()
	list, at := s.list, s.at
	s.mu.RUnlock()
	s.render(w, "crawl.html", map[string]any{"Login": login, "People": list, "At": at, "Now": s.now().UTC().Format(time.DateOnly)})
}

func (s *Server) privacy(w http.ResponseWriter, r *http.Request) {
	s.render(w, "privacy.html", map[string]any{"Contact": s.C.Contact})
}

// photo serves a listed person's 42 photo to whoever is signed in: read from the intra CDN once (the API's limiter),
// then from disk; a failed read is not tried again for a day.
func (s *Server) photo(w http.ResponseWriter, r *http.Request) {
	if s.user(r) == "" {
		http.Error(w, "", http.StatusUnauthorized)
		return
	}
	login := r.PathValue("login")
	s.mu.RLock()
	p, ok := s.by[login]
	s.mu.RUnlock()
	if !ok || !validLogin.MatchString(login) {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(s.C.DataDir, "photos", login)
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) && p.Photo != "" && s.API != nil {
		if st, err := os.Stat(path + ".none"); err == nil && s.now().Sub(st.ModTime()) < 24*time.Hour {
			http.NotFound(w, r)
			return
		}
		select {
		case s.busy <- struct{}{}:
		case <-r.Context().Done():
			return
		}
		b, err = os.ReadFile(path) // another request may have read it meanwhile
		if err != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
			b, _, err = s.API.Avatar(ctx, p.Photo)
			cancel()
			if err == nil {
				os.WriteFile(path, b, 0o600)
			} else if r.Context().Err() == nil {
				os.WriteFile(path+".none", nil, 0o600)
			}
		}
		<-s.busy
	}
	if err != nil || len(b) == 0 {
		http.NotFound(w, r)
		return
	}
	ct := http.DetectContentType(b)
	if !strings.HasPrefix(ct, "image/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Write(b)
}
