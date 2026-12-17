// awards: peer-voted awards for 42 Madrid students, signed in with 42 OAuth. Settings come from the environment.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"ravazque.info/server/api42"

	"ravazque.info/awards/internal/store"
	"ravazque.info/awards/internal/web"
)

func env(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

// limiter keeps each app's calls to 2 per second (the 42 API's rule per application); app < 0 takes the app free soonest.
type limiter struct {
	mu   sync.Mutex
	next []time.Time // per app
}

func (l *limiter) Acquire(ctx context.Context, app int) (int, error) {
	l.mu.Lock()
	if app < 0 {
		app = 0
		for i, t := range l.next {
			if t.Before(l.next[app]) {
				app = i
			}
		}
	}
	at := l.next[app]
	if now := time.Now(); at.Before(now) {
		at = now
	}
	l.next[app] = at.Add(500 * time.Millisecond)
	l.mu.Unlock()
	t := time.NewTimer(time.Until(at))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-t.C:
		return app, nil
	}
}

func (l *limiter) Record(http.Header, int) {}
func (l *limiter) BudgetOK() bool          { return true }

func run() error {
	c := web.Config{
		Name: env("AWARDS_NAME"), BaseURL: strings.TrimRight(env("AWARDS_BASE_URL"), "/"), ClientID: env("AWARDS_FT_UID", "FT_UID"),
		ControllerName: env("CONTROLLER_NAME"), ContactEmail: env("CONTACT_EMAIL"), Admins: map[string]bool{}, RetentionDays: 90,
		StaffVotesKey: env("AWARDS_STAFF_VOTES_KEY"),
	}
	secret, next := env("AWARDS_FT_SECRET"), env("AWARDS_FT_SECRET_NEXT")
	if env("AWARDS_FT_UID") == "" { // ravazque.info's app: its secrets too
		secret, next = env("FT_SECRET"), env("FT_SECRET_NEXT")
	}
	for _, a := range strings.Split(env("AWARDS_ADMINS", "OWNER_LOGIN"), ",") {
		if a = strings.TrimSpace(a); a != "" {
			c.Admins[a] = true
		}
	}
	if v := env("AWARDS_RETENTION_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return errors.New("AWARDS_RETENTION_DAYS must be a whole number of days")
		}
		c.RetentionDays = n
	}
	for k, v := range map[string]string{"AWARDS_NAME": c.Name, "AWARDS_BASE_URL": c.BaseURL, "AWARDS_FT_UID or FT_UID": c.ClientID,
		"AWARDS_FT_SECRET or FT_SECRET": secret, "CONTROLLER_NAME": c.ControllerName, "CONTACT_EMAIL": c.ContactEmail} {
		if v == "" {
			return fmt.Errorf("%s must be set", k)
		}
	}
	if env("AWARDS_DEV") == "1" {
		// the dev profiles sign anyone in without 42: never on a public address
		if !strings.HasPrefix(c.BaseURL, "http://localhost:") && !strings.HasPrefix(c.BaseURL, "http://127.0.0.1:") {
			return errors.New("AWARDS_DEV=1 needs a localhost AWARDS_BASE_URL")
		}
		c.Dev = true
		c.Live = env("AWARDS_LIVE") == "1"
		slog.Warn("dev mode: /dev/login signs in synthetic profiles without 42")
	}
	if len(c.Admins) == 0 {
		return errors.New("AWARDS_ADMINS or OWNER_LOGIN must name the admin's login")
	}
	path := env("AWARDS_DB")
	if path == "" {
		path = "/data/awards.db"
	}
	db, err := store.Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	// apps[0] signs people in; ravazque.info's apps carry the app-token requests too (photos, the voters' check)
	apps := []api42.App{{UID: c.ClientID, Secret: secret, Next: next}}
	for _, k := range []string{"", "_2", "_3"} {
		if a := (api42.App{UID: env("FT_UID" + k), Secret: env("FT_SECRET" + k), Next: env("FT_SECRET" + k + "_NEXT")}); a.UID != "" && a.Secret != "" && a.UID != c.ClientID {
			apps = append(apps, a)
		}
	}
	slog.Info("42 apps", "count", len(apps))
	api := api42.New(apps, c.BaseURL+"/auth/callback", &limiter{next: make([]time.Time, len(apps))}, nil)
	srv, err := web.New(c, db, api)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go srv.Run(ctx)
	addr := env("AWARDS_ADDR")
	if addr == "" {
		addr = ":8000"
	}
	hs := &http.Server{Addr: addr, Handler: srv, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 6 * time.Minute, IdleTimeout: 2 * time.Minute} // the voters' check may take minutes
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		hs.Shutdown(sctx)
	}()
	slog.Info("awards listening", "addr", addr, "base", c.BaseURL)
	if err := hs.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("awards", "err", err)
		os.Exit(1)
	}
}
