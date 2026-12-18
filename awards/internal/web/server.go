// Package web serves the awards: 42 OAuth sign-in, voting, results, the privacy page and the admin panel, as
// server-rendered pages (html/template, no SPA).
package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"ravazque.info/server/api42"

	"ravazque.info/awards/internal/store"
)

// PolicyVersion: raise it when the privacy policy changes. PolicySessions: sessions of users who accepted an older one
// end at start; raise it too when a change must be accepted before going on (v4 added the photo, which is only taken
// at a sign-in, under the version accepted then: no need to end anyone's session; v5 takes staff's photo too, the same way;
// v6 logs each sign-in, also only at a sign-in; v7 lets staff vote and makes them nominees only once they accept it;
// v8 says the admin adds staff accounts by hand as nominees of the staff categories; v9 adds staff's sign-in links;
// v10 says former staff get them too; v11 makes every staff account, current or former, a nominee of the staff categories).
const (
	PolicyVersion  = 11 // v7: staff vote and, once they accept it, are nominees (store.StaffConsent); v8: staff added by hand
	PolicySessions = 3
	PolicyUpdated  = "2026-12-18"
)

const (
	sessionCookie = "__Host-session"
	langCookie    = "__Host-lang"
	modeCookie    = "__Host-mode"
	sessionTTL    = 7 * 24 * time.Hour
	csp           = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; object-src 'none'; form-action 'self' https://*.42.fr"
)

//go:embed templates static i18n
var files embed.FS

type Config struct {
	Name           string // the site's name (AWARDS_NAME)
	BaseURL        string // https://awards.ravazque.info, no trailing slash
	ClientID       string // the 42 app that signs users in
	Admins         map[string]bool
	ControllerName string
	ContactEmail   string
	RetentionDays  int
	Dev            bool   // localhost only: the dev profiles and synthetic data
	Live           bool   // make awards-dev-live (with Dev): pages reload when the server is rebuilt
	StaffVotesKey  string // AWARDS_STAFF_VOTES_KEY: shows staff's votes on the panel; unset = never shown there
}

type Server struct {
	C      Config
	DB     *store.Store
	API    *api42.Client
	now    func() time.Time
	mux    *http.ServeMux
	pages  map[string]*template.Template
	texts  map[string]map[string]string
	assetV string

	rlMu sync.Mutex
	rl   map[string][]time.Time // sign-in callbacks per address, in memory only

	svMu    sync.Mutex
	svOpen  map[[32]byte]bool // sessions (their token's hash) that gave the staff votes' key; memory only
	svFails map[string]int    // wrong keys per login: 5 and that login can't try again until a restart
}

func New(c Config, db *store.Store, api *api42.Client) (*Server, error) {
	s := &Server{C: c, DB: db, API: api, now: time.Now, rl: map[string][]time.Time{}, svOpen: map[[32]byte]bool{}, svFails: map[string]int{}}
	var err error
	if s.texts, err = loadTexts(); err != nil {
		return nil, err
	}
	if s.pages, err = s.loadPages(); err != nil {
		return nil, err
	}
	h := sha256.New()
	for _, f := range []string{"static/site.css", "static/app.js"} {
		b, _ := files.ReadFile(f)
		h.Write(b)
	}
	s.assetV = hex.EncodeToString(h.Sum(nil))[:10]
	if c.Dev {
		admins := map[string]bool{"dev-admin": true}
		for k, v := range c.Admins {
			admins[k] = v
		}
		s.C.Admins = admins
		if err := s.seedDev(); err != nil {
			return nil, err
		}
	}
	s.routes()
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
	if strings.HasPrefix(s.C.BaseURL, "https://") { // not on make awards-dev's http://localhost
		h.Set("Strict-Transport-Security", "max-age=31536000")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 3<<20) // forms and a 2 MB logo
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	m := http.NewServeMux()
	static, _ := fs.Sub(files, "static")
	m.Handle("GET /static/", http.StripPrefix("/static/", cacheFor(http.FileServerFS(static))))
	m.HandleFunc("GET /{$}", s.landing)
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		s.fail(w, r, s.whoIs(r), http.StatusNotFound, "err.notfound")
	})
	m.HandleFunc("GET /privacy", s.privacy)
	m.HandleFunc("GET /media/logo", s.media("logo"))
	m.HandleFunc("GET /media/collab/{id}", s.media(""))
	m.HandleFunc("POST /admin/logo", s.manager(s.adminLogo))
	m.HandleFunc("GET /media/favicon", s.media("favicon"))
	m.HandleFunc("GET /media/banner/{cat}", s.banner)
	m.HandleFunc("GET /media/user/{login}", s.user(s.userPhoto))
	m.HandleFunc("POST /admin/categories/{id}/banner", s.admin(s.adminBanner))
	m.HandleFunc("POST /admin/favicon", s.manager(s.adminFavicon))
	m.HandleFunc("POST /admin/view", s.admin(s.adminView))
	m.HandleFunc("GET /refused", s.refused)
	m.HandleFunc("GET /lang/{l}", s.setLang)
	m.HandleFunc("GET /mode/{m}", s.setMode)
	m.HandleFunc("GET /auth/login", s.login)
	m.HandleFunc("GET /auth/callback", s.callback)
	m.HandleFunc("POST /auth/logout", s.user(s.logout))
	m.HandleFunc("GET /vote", s.user(s.voteIndex))
	m.HandleFunc("GET /vote/{id}", s.user(s.category))
	m.HandleFunc("POST /vote/{id}", s.user(s.castVote))
	m.HandleFunc("GET /results", s.results)
	if s.C.Dev {
		m.HandleFunc("GET /dev/login", s.devLogin)
		m.HandleFunc("GET /dev/notice", s.devNotice)
		m.HandleFunc("GET /dev/scenario", s.devScenario)
		if s.C.Live {
			m.HandleFunc("GET /dev/live", s.devLive)
		}
	}
	m.HandleFunc("GET /me", s.user(s.me))
	m.HandleFunc("POST /me/delete", s.user(s.deleteMe))

	m.HandleFunc("GET /admin", s.admin(s.adminHome))
	m.HandleFunc("GET /admin/export.csv", s.admin(s.adminExport))
	m.HandleFunc("GET /admin/gala", s.admin(s.adminGala))
	m.HandleFunc("GET /admin/owner", s.owner(s.adminOwner))
	m.HandleFunc("POST /admin/staff-votes", s.admin(s.adminStaffVotes))
	m.HandleFunc("POST /admin/invite", s.owner(s.adminInvite))
	m.HandleFunc("POST /admin/invite/all", s.owner(s.adminInviteAll))
	m.HandleFunc("POST /admin/staff-nominees", s.owner(s.adminStaffNominees))
	m.HandleFunc("POST /admin/invite/{login}/delete", s.owner(s.adminInviteDelete))
	m.HandleFunc("GET /invite/{token}", s.invite)
	m.HandleFunc("POST /invite/{token}", s.inviteUse)
	m.HandleFunc("POST /admin/settings", s.manager(s.adminSettings))
	m.HandleFunc("POST /admin/collaborators", s.manager(s.adminSaveCollaborator))
	m.HandleFunc("POST /admin/collaborators/{id}", s.manager(s.adminSaveCollaborator))
	m.HandleFunc("POST /admin/collaborators/{id}/delete", s.manager(s.adminDeleteCollaborator))
	m.HandleFunc("POST /admin/collaborators/{id}/hidden", s.manager(s.adminHideCollaborator))
	m.HandleFunc("POST /admin/admins", s.owner(s.adminSetAdmin))
	m.HandleFunc("GET /announce.json", s.announce)
	m.HandleFunc("POST /admin/check", s.admin(s.adminCheck))
	m.HandleFunc("POST /admin/vetoes", s.admin(s.adminVeto))
	m.HandleFunc("POST /admin/sections", s.admin(s.adminSaveSection))
	m.HandleFunc("POST /admin/sections/{id}", s.admin(s.adminSaveSection))
	m.HandleFunc("POST /admin/sections/{id}/delete", s.admin(s.adminDeleteSection))
	m.HandleFunc("POST /admin/sections/{id}/release", s.admin(s.adminRelease))
	m.HandleFunc("POST /admin/release", s.admin(s.adminRelease))
	m.HandleFunc("POST /admin/sections/{id}/draft", s.admin(s.adminDraft))
	m.HandleFunc("POST /admin/categories", s.admin(s.adminSaveCategory))
	m.HandleFunc("GET /admin/categories/{id}", s.admin(s.adminCategory))
	m.HandleFunc("POST /admin/categories/{id}", s.admin(s.adminSaveCategory))
	m.HandleFunc("POST /admin/categories/{id}/delete", s.admin(s.adminDeleteCategory))
	m.HandleFunc("POST /admin/categories/{id}/release", s.admin(s.adminRelease))
	m.HandleFunc("POST /admin/categories/{id}/draft", s.admin(s.adminDraft))
	m.HandleFunc("POST /admin/categories/{id}/nominees", s.admin(s.adminNominee))
	m.HandleFunc("POST /admin/categories/{id}/vetoes", s.admin(s.adminVeto))
	s.mux = m
}

func cacheFor(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		h.ServeHTTP(w, r)
	})
}

// ---- who is asking

type who struct {
	token string
	sess  *store.Session
	user  *store.User
}

func (s *Server) whoIs(r *http.Request) who {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return who{}
	}
	se, err := s.DB.Session(c.Value, sessionTTL, s.now())
	if err != nil || se == nil {
		return who{}
	}
	u, err := s.DB.User(se.Login)
	if err != nil {
		return who{}
	}
	return who{c.Value, se, u}
}

type handler func(http.ResponseWriter, *http.Request, who)

// user requires a session; POSTs also need the session's CSRF token and a same-site request.
func (s *Server) user(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wh := s.whoIs(r)
		if wh.user == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost {
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" ||
				subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(wh.sess.CSRF)) != 1 {
				slog.Warn("refused: form token", "path", r.URL.Path, "fetch_site", r.Header.Get("Sec-Fetch-Site"))
				s.fail(w, r, wh, http.StatusForbidden, "err.form")
				return
			}
		}
		h(w, r, wh)
	}
}

// role: "owner" (AWARDS_ADMINS), else the admins table's "admin" or "co_admin", else none; read at every request.
func (s *Server) role(login string) string {
	if s.C.Admins[login] {
		return "owner"
	}
	return s.DB.AdminRole(login)
}

// gate lets h run for the roles given; anyone else gets a 404, logged so a refused save shows in the logs.
func (s *Server) gate(h handler, roles ...string) http.HandlerFunc {
	return s.user(func(w http.ResponseWriter, r *http.Request, wh who) {
		if !slices.Contains(roles, s.role(wh.user.Login)) {
			if r.Method == http.MethodPost {
				slog.Warn("refused: role", "path", r.URL.Path)
			}
			http.NotFound(w, r)
			return
		}
		h(w, r, wh)
	})
}

// admin: the panel (categories, nominees, vetoes, results); manager: + the event's settings and the collaborators;
// owner: + who runs the panel.
func (s *Server) admin(h handler) http.HandlerFunc   { return s.gate(h, "owner", "admin", "co_admin") }
func (s *Server) manager(h handler) http.HandlerFunc { return s.gate(h, "owner", "admin") }
func (s *Server) owner(h handler) http.HandlerFunc   { return s.gate(h, "owner") }

func (s *Server) setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: maxAge, Secure: true, HttpOnly: true,
		SameSite: http.SameSiteLaxMode})
}

// clientIP: Cloudflare's own address header (the tunnel sets it, a client can't), else the connection's. Never
// X-Forwarded-For: Cloudflare appends to whatever the client sent, so its first entry is the client's choice.
func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("Cf-Connecting-Ip")); ip != "" {
		return ip
	}
	if i := strings.LastIndexByte(r.RemoteAddr, ':'); i > 0 {
		return r.RemoteAddr[:i]
	}
	return r.RemoteAddr
}

// allow: at most n events per window per key (sign-in callbacks spend the shared API budget).
func (s *Server) allow(key string, n int, window time.Duration) bool {
	s.rlMu.Lock()
	defer s.rlMu.Unlock()
	now := s.now()
	kept := s.rl[key][:0]
	for _, t := range s.rl[key] {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= n {
		s.rl[key] = kept
		return false
	}
	s.rl[key] = append(kept, now)
	if len(s.rl) > 10000 { // shortcut: a flood of addresses resets the table rather than growing it
		s.rl = map[string][]time.Time{key: s.rl[key]}
	}
	return true
}

// ---- rendering

func (s *Server) render(w http.ResponseWriter, r *http.Request, wh who, name string, status int, data any) {
	p := s.page(r, wh, data)
	var buf bytes.Buffer
	root := "layout"
	if s.pages[name].Lookup("deck") != nil { // a page of its own (the gala's slides): no band, no footer
		root = "deck"
	}
	if err := s.pages[name].ExecuteTemplate(&buf, root, p); err != nil {
		slog.Error("render", "page", name, "err", err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, wh who, status int, key string) {
	s.render(w, r, wh, "message", status, map[string]any{"Key": key})
}

func (s *Server) oops(w http.ResponseWriter, r *http.Request, wh who, err error) {
	slog.Error("request", "path", r.URL.Path, "err", err)
	s.fail(w, r, wh, http.StatusInternalServerError, "err.internal")
}

// Run deletes expired sessions and purges past the retention, once an hour, until ctx ends.
func (s *Server) Run(ctx context.Context) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		if err := s.DB.DropSessions(PolicySessions, s.now()); err != nil {
			slog.Error("sessions", "err", err)
		}
		if ran, err := s.DB.Purge(s.C.RetentionDays, s.now()); err != nil {
			slog.Error("purge", "err", err)
		} else if ran {
			slog.Info("purge: voters anonymised, users deleted")
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
