// memoriam: 42 Madrid's students taken by the black hole, as an opening crawl, at memoriam.ravazque.info. Signs in with
// ravazque.info's 42 app (FT_UID) under its access rule; settings come from the environment (ravazque/.env).
package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"ravazque.info/server/api42"

	"ravazque.info/memoriam/internal/site"
)

func env(k string) string { return strings.TrimSpace(os.Getenv(k)) }

// limiter: one request a second for this whole site, its apps in turn (1, 2, 3, 1…); ravazque.info takes 1 a second per
// app, so with memoriam's and the awards' third each no app goes past the 2 a second 42 allows.
type limiter struct {
	mu   sync.Mutex
	apps int
	turn int
	next time.Time
}

func (l *limiter) Acquire(ctx context.Context, app int) (int, error) {
	l.mu.Lock()
	if app < 0 {
		app, l.turn = l.turn, (l.turn+1)%max(l.apps, 1)
	}
	at := l.next
	if now := time.Now(); at.Before(now) {
		at = now
	}
	l.next = at.Add(time.Second)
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
	base := strings.TrimRight(env("MEMORIAM_BASE_URL"), "/")
	for k, v := range map[string]string{"MEMORIAM_BASE_URL": base, "FT_UID": env("FT_UID"), "FT_SECRET": env("FT_SECRET"),
		"SESSION_SECRET": env("SESSION_SECRET"), "CONTACT_EMAIL": env("CONTACT_EMAIL"), "CONTROLLER_NAME": env("CONTROLLER_NAME")} {
		if v == "" {
			return fmt.Errorf("%s must be set", k)
		}
	}
	key := hmac.New(sha256.New, []byte(env("SESSION_SECRET")))
	key.Write([]byte("memoriam session"))
	c := site.Config{BaseURL: base, ClientID: env("FT_UID"), Key: key.Sum(nil), DataDir: env("MEMORIAM_DATA"), Contact: env("CONTACT_EMAIL"), Controller: env("CONTROLLER_NAME"),
		OptOut: map[string]bool{}}
	if c.DataDir == "" {
		c.DataDir = "/data"
	}
	for _, l := range strings.Split(env("OPTOUT_LOGINS"), ",") {
		if l = strings.ToLower(strings.TrimSpace(l)); l != "" {
			c.OptOut[l] = true
		}
	}
	if env("MEMORIAM_DEV") == "1" {
		if !strings.HasPrefix(base, "http://localhost:") && !strings.HasPrefix(base, "http://127.0.0.1:") {
			return errors.New("MEMORIAM_DEV=1 needs a localhost MEMORIAM_BASE_URL")
		}
		c.Dev = true
		slog.Warn("dev mode: /dev/login signs in without 42")
	}
	apps := []api42.App{}
	for _, k := range []string{"", "_2", "_3"} {
		if a := (api42.App{UID: env("FT_UID" + k), Secret: env("FT_SECRET" + k), Next: env("FT_SECRET" + k + "_NEXT")}); a.UID != "" && a.Secret != "" {
			apps = append(apps, a)
		}
	}
	api := api42.New(apps, base+"/auth/callback", &limiter{apps: len(apps)}, nil)
	srv, err := site.New(c, api)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go srv.Run(ctx)
	addr := env("MEMORIAM_ADDR")
	if addr == "" {
		addr = ":8000"
	}
	hs := &http.Server{Addr: addr, Handler: srv, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		hs.Shutdown(sctx)
	}()
	slog.Info("memoriam listening", "addr", addr, "base", base, "apps", len(apps))
	if err := hs.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("memoriam", "err", err)
		os.Exit(1)
	}
}
