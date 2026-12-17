package web

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"ravazque.info/server/core"

	"ravazque.info/awards/internal/rules"
	"ravazque.info/awards/internal/store"
)

// 42 OAuth (authorization code), as ravazque.info: the user's token only proves who they are, is used for /v2/me
// and dropped.

const stateCookie = "__Host-oauth_state"

func (s *Server) siteOpen() time.Time {
	t, _ := time.Parse(time.RFC3339, s.DB.Setting("open_at"))
	return t
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	// the landing's box is the consent (and the candidacy): a link from another site can't tick it
	if r.URL.Query().Get("accept") != "1" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Redirect(w, r, "/?error=consent", http.StatusSeeOther)
		return
	}
	state := store.Token()
	q := url.Values{"client_id": {s.C.ClientID}, "redirect_uri": {s.C.BaseURL + "/auth/callback"}, "response_type": {"code"},
		"scope": {"public"}, "state": {state}}
	s.setCookie(w, stateCookie, state, 600)
	http.Redirect(w, r, s.API.Base+"/oauth/authorize?"+q.Encode(), http.StatusTemporaryRedirect)
}

func (s *Server) callback(w http.ResponseWriter, r *http.Request) {
	code, state := r.URL.Query().Get("code"), r.URL.Query().Get("state")
	c, err := r.Cookie(stateCookie)
	if code == "" || state == "" || err != nil || subtle.ConstantTimeCompare([]byte(state), []byte(c.Value)) != 1 {
		slog.Warn("sign-in failed", "step", "state", "code", code != "", "cookie", err == nil, "oauth_error", r.URL.Query().Get("error"))
		http.Error(w, "Invalid sign-in state. Please start again.", http.StatusBadRequest)
		return
	}
	if !s.allow("signin:"+clientIP(r), 60, 10*time.Minute) { // a campus shares one address: room for a crowd
		slog.Warn("sign-in refused", "step", "rate")
		http.Error(w, "Too many sign-in attempts. Try again in a few minutes.", http.StatusTooManyRequests)
		return
	}
	s.setCookie(w, stateCookie, "", -1)
	ctx := r.Context()
	tok, err := s.API.ExchangeCode(ctx, code)
	if err != nil {
		slog.Warn("sign-in failed", "step", "token", "err", err)
		http.Redirect(w, r, "/?error=signin", http.StatusSeeOther)
		return
	}
	me, err := s.API.Me(ctx, tok)
	if err != nil {
		slog.Warn("sign-in failed", "step", "me", "err", err)
		http.Redirect(w, r, "/?error=signin", http.StatusSeeOther)
		return
	}
	now := s.now()
	role, kind, reason := rules.Who(me, now)
	if role == rules.Refused {
		slog.Info("sign-in refused", "kind", kind, "reason", reason) // no login: who tried stays unknown
		http.Redirect(w, r, "/refused?reason="+reason, http.StatusSeeOther)
		return
	}
	login := core.Str(me, "login")
	if s.role(login) == "" && s.siteOpen().IsZero() {
		slog.Info("sign-in refused", "kind", kind, "reason", "soon")
		http.Redirect(w, r, "/?error=soon", http.StatusSeeOther) // nothing stored while no opening date is set; once set, students sign in (and are nominees) before it
		return
	}
	if err := s.DB.SaveUser(store.User{ID: int64(core.Int(me, "id")), Login: login, Name: core.Str(me, "displayname"),
		Kind: string(kind), ConsentVersion: PolicyVersion, ConsentAt: now, FirstSeen: now}); err != nil {
		s.oops(w, r, who{}, err)
		return
	}
	if err := s.DB.RecordSignIn(login, string(kind), now); err != nil {
		slog.Warn("sign-in log", "err", err) // the log is for the owner's eyes: never a reason to keep someone out
	}
	s.takePhoto(me, login, now)
	sid, err := s.DB.CreateSession(login, sessionTTL, now)
	if err != nil {
		s.oops(w, r, who{}, err)
		return
	}
	s.setCookie(w, sessionCookie, sid, int(sessionTTL.Seconds()))
	slog.Info("sign-in", "kind", kind)
	http.Redirect(w, r, "/vote", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, wh who) {
	s.DB.DeleteSession(wh.token)
	s.setCookie(w, sessionCookie, "", -1)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
