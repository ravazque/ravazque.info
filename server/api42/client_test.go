package api42

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type nopLimiter struct{ recorded atomic.Int64 }

func (l *nopLimiter) Acquire(ctx context.Context, app int) (int, error) {
	if app < 0 {
		app = 0
	}
	return app, ctx.Err()
}
func (l *nopLimiter) Record(h http.Header, app int) {
	if h.Get("X-Hourly-Ratelimit-Remaining") != "" {
		l.recorded.Add(1)
	}
}
func (l *nopLimiter) BudgetOK() bool { return true }

func newTestClient(t *testing.T, h http.HandlerFunc) (*Client, *nopLimiter) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	lim := &nopLimiter{}
	c := New([]App{{UID: "u1", Secret: "s1"}, {UID: "u2", Secret: "s2"}}, "https://localhost/auth/callback", lim, srv.Client())
	c.Base, c.CDN = srv.URL, srv.URL+"/cdn/"
	c.sleep = func(ctx context.Context, d time.Duration) error { return ctx.Err() }
	return c, lim
}

func tokenOK(w http.ResponseWriter, tok string) {
	json.NewEncoder(w).Encode(map[string]any{"access_token": tok, "expires_in": 7200})
}

func TestGetAllPaginatesAndReusesToken(t *testing.T) {
	var tokens, pages atomic.Int64
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			tokens.Add(1)
			tokenOK(w, "T")
			return
		}
		if r.Header.Get("Authorization") != "Bearer T" {
			t.Errorf("auth %q", r.Header.Get("Authorization"))
		}
		n := 100
		if pages.Add(1) == 2 {
			if r.URL.Query().Get("page[number]") != "2" {
				t.Errorf("page %s", r.URL.RawQuery)
			}
			n = 50
		}
		w.Header().Set("X-Total", "150")
		w.Write([]byte("[" + strings.TrimSuffix(strings.Repeat("{},", n), ",") + "]"))
	})
	got, err := c.GetAll(context.Background(), "/v2/users/1/locations", nil)
	if err != nil || len(got) != 150 || tokens.Load() != 1 || c.Requests() != 2 {
		t.Fatalf("got %d err %v tokens %d requests %d", len(got), err, tokens.Load(), c.Requests())
	}
}

func TestTokenRefreshOn401(t *testing.T) {
	var tokens, calls atomic.Int64
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			if tokens.Add(1) == 1 {
				tokenOK(w, "OLD")
			} else {
				tokenOK(w, "NEW")
			}
			return
		}
		if calls.Add(1) == 1 {
			w.WriteHeader(401)
			return
		}
		if r.Header.Get("Authorization") != "Bearer NEW" {
			t.Errorf("auth %q", r.Header.Get("Authorization"))
		}
		w.Write([]byte(`{"id":1}`))
	})
	got, err := c.Get(context.Background(), "/v2/me", nil)
	if err != nil || got.(map[string]any)["id"] != 1.0 || tokens.Load() != 2 {
		t.Fatalf("got %v err %v", got, err)
	}
}

func TestServerErrorStormRaisesAfterRetries(t *testing.T) {
	var calls atomic.Int64
	c, lim := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			tokenOK(w, "T")
			return
		}
		calls.Add(1)
		w.Header().Set("X-Hourly-Ratelimit-Remaining", "12")
		w.WriteHeader(503)
	})
	_, err := c.Get(context.Background(), "/v2/users/1234/locations", nil)
	var e *Error
	if !errors.As(err, &e) || e.Status != 503 || calls.Load() != 5 || lim.recorded.Load() != 5 {
		t.Fatalf("err %v calls %d", err, calls.Load())
	}
	if strings.Contains(err.Error(), "1234") {
		t.Fatalf("error names an id: %v", err)
	}
}

func TestNetworkThatNeverAnswersEndsInAnErrorWithoutIDs(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			tokenOK(w, "T")
			return
		}
		hj, _ := w.(http.Hijacker)
		conn, _, _ := hj.Hijack()
		conn.Close()
	})
	_, err := c.Get(context.Background(), "/v2/users/77/teams", nil)
	var e *Error
	if !errors.As(err, &e) || e.Status != 0 || strings.Contains(err.Error(), "77") {
		t.Fatalf("err %v", err)
	}
}

func TestExchangeCodeAndMeUseTheUserToken(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			r.ParseForm()
			if r.Form.Get("grant_type") != "authorization_code" || r.Form.Get("client_id") != "u1" || r.Form.Get("redirect_uri") != "https://localhost/auth/callback" {
				t.Errorf("form %v", r.Form)
			}
			tokenOK(w, "USER")
			return
		}
		if r.Header.Get("Authorization") != "Bearer USER" {
			t.Errorf("auth %q", r.Header.Get("Authorization"))
		}
		w.Write([]byte(`{"id":7}`))
	})
	tok, err := c.ExchangeCode(context.Background(), "CODE")
	if err != nil || tok != "USER" {
		t.Fatal(tok, err)
	}
	me, err := c.Me(context.Background(), tok)
	if err != nil || me["id"] != 7.0 {
		t.Fatal(me, err)
	}
}

func TestAvatarOnlyFromTheCDN(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			tokenOK(w, "T")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write([]byte("PNG"))
	})
	if _, _, err := c.Avatar(context.Background(), "https://evil.example/x.png"); err == nil {
		t.Fatal("a non-CDN URL would carry the app token")
	}
	b, ct, err := c.Avatar(context.Background(), c.CDN+"users/x.png")
	if err != nil || string(b) != "PNG" || ct != "image/png" {
		t.Fatal(b, ct, err)
	}
}

func TestRetryAfterIsCapped(t *testing.T) {
	var waited []time.Duration
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			tokenOK(w, "T")
			return
		}
		w.Header().Set("Retry-After", "86400")
		w.WriteHeader(429)
	})
	c.sleep = func(ctx context.Context, d time.Duration) error { waited = append(waited, d); return nil }
	c.Get(context.Background(), "/v2/me", nil)
	for _, d := range waited {
		if d > time.Minute {
			t.Fatalf("waited %v", d)
		}
	}
}

func TestBlocIsAskedOncePerQuarterOfTheHour(t *testing.T) {
	var asked atomic.Int64
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			tokenOK(w, "T")
			return
		}
		if r.URL.Path != "/v2/blocs" || r.URL.Query().Get("filter[campus_id]") != "22" || r.URL.Query().Get("filter[cursus_id]") != "21" {
			t.Errorf("asked %s", r.URL)
		}
		asked.Add(1)
		w.Write([]byte(`[{"coalitions":[{"id":7,"name":"Zefiria","score":10}]}]`))
	})
	if c.LastBloc() != nil {
		t.Fatal("a bloc before asking for one")
	}
	at := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	for _, d := range []time.Duration{time.Minute, 14*time.Minute + 59*time.Second, 15 * time.Minute, 29 * time.Minute} {
		if _, err := c.Bloc(context.Background(), at.Add(d)); err != nil {
			t.Fatal(err)
		}
	}
	if asked.Load() != 2 {
		t.Fatalf("asked %d times for two quarters", asked.Load())
	}
	if cs, _ := c.LastBloc()["coalitions"].([]any); len(cs) != 1 {
		t.Fatalf("last bloc %v", c.LastBloc())
	}
}

func TestMadridIsReadOncePerHour(t *testing.T) {
	var asked atomic.Int64
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			tokenOK(w, "T")
			return
		}
		if r.URL.Path != "/v2/cursus/21/cursus_users" || r.URL.Query().Get("filter[campus_id]") != "22" || r.URL.Query().Has("range[begin_at]") {
			t.Errorf("asked %s", r.URL)
		}
		asked.Add(1)
		w.Write([]byte(`[{"cursus_id":21,"begin_at":"2024-10-07T08:00:00.000Z","level":9.5,"user":{"staff?":false,"alumni?":false,"active?":true}}]`))
	})
	at := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	if l, fresh := c.LastMadrid(at); l != nil || fresh {
		t.Fatal("levels before reading them")
	}
	for _, d := range []time.Duration{time.Minute, 59 * time.Minute, time.Hour, 90 * time.Minute} {
		if _, err := c.Madrid(context.Background(), at.Add(d)); err != nil {
			t.Fatal(err)
		}
	}
	if asked.Load() != 2 {
		t.Fatalf("asked %d times for two hours", asked.Load())
	}
	if l, fresh := c.LastMadrid(at.Add(90 * time.Minute)); len(l) != 1 || l[0] != 9.5 || !fresh {
		t.Fatalf("last levels %v %v", l, fresh)
	}
	if _, fresh := c.LastMadrid(at.Add(2 * time.Hour)); fresh {
		t.Fatal("last hour's levels are not this hour's")
	}
}

// The default client pings an HTTP/2 connection that went quiet and drops it when no answer comes, rather than reusing a
// dead one until the system gives up (2026-11-26: a campus count hung 38 minutes on one after the wifi dropped).
func TestDefaultClientDropsDeadConnections(t *testing.T) {
	c := New([]App{{UID: "u", Secret: "s"}}, "", nil, nil)
	tr, ok := c.hc.Transport.(*http.Transport)
	if !ok || tr.HTTP2 == nil || tr.HTTP2.SendPingTimeout <= 0 || tr.HTTP2.PingTimeout <= 0 || c.hc.Timeout != 60*time.Second {
		t.Fatalf("transport %#v, timeout %v", c.hc.Transport, c.hc.Timeout)
	}
}

// A long job (the weekly counts) rides out a dropped connection for minutes, not seconds (owner, 2026-12-02: a count
// died on one wifi blip after more than an hour); an ordinary request still gives up after a few tries.
func TestPatientJobsRideOutDroppedConnections(t *testing.T) {
	var dropped atomic.Int64
	h := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			tokenOK(w, "T")
			return
		}
		if dropped.Add(1) <= 10 { // the connection drops before any answer
			conn, _, _ := w.(http.Hijacker).Hijack()
			conn.Close()
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}
	c, _ := newTestClient(t, h)
	if _, err := c.Get(context.Background(), "/v2/x", nil); err == nil {
		t.Fatal("an ordinary request gave up only after the connection came back")
	}
	dropped.Store(0)
	var waited time.Duration
	c.sleep = func(ctx context.Context, d time.Duration) error {
		if d > 30*time.Second {
			t.Fatalf("one wait of %v", d)
		}
		waited += d
		return nil
	}
	if _, err := c.Get(Patient(context.Background()), "/v2/x", nil); err != nil {
		t.Fatalf("a long job gave up: %v", err)
	}
	if waited > 5*time.Minute {
		t.Fatalf("waited %v in all", waited)
	}
}

// A sale's end (owner, 2026-12-02): the evaluations booked at 42 Madrid around it, joined with what their correctors
// were paid for them; only booking, payment time, length and points come out.
func TestSaleSamplesJoinBookingsWithTheirPoints(t *testing.T) {
	var asked []string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/oauth/token":
			tokenOK(w, "T")
		case r.URL.Path == "/v2/scale_teams":
			asked = append(asked, r.URL.Query().Get("range[created_at]"))
			if r.URL.Query().Get("page[number]") != "1" && r.URL.Query().Get("page[number]") != "" {
				w.Write([]byte(`[]`))
				return
			}
			w.Write([]byte(`[{"id":1,"created_at":"2026-10-04T16:12:00.000Z","scale":{"duration":5400},"corrector":{"id":900001,"login":"peer01"}},
				{"id":2,"created_at":"2026-10-04T16:30:00.000Z","scale":{"duration":1800},"corrector":{"id":900002,"login":"peer02"}},
				{"id":3,"created_at":"2026-10-04T17:00:00.000Z","scale":{"duration":900},"corrector":"invisible"}]`))
		case r.URL.Path == "/v2/users/900001/correction_point_historics":
			w.Write([]byte(`[{"scale_team_id":1,"sum":2,"created_at":"2026-10-09T13:00:00.000Z","reason":"Earning after defense"}]`))
		case r.URL.Path == "/v2/users/900002/correction_point_historics":
			w.Write([]byte(`[{"scale_team_id":2,"sum":1,"created_at":"2026-10-04T17:30:00.000Z","reason":"Earning after defense"},{"scale_team_id":99,"sum":1,"created_at":"2026-10-05T10:00:00.000Z"}]`))
		default:
			w.Write([]byte(`[]`))
		}
	})
	from := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	got, err := SaleSamples(context.Background(), c, 1, func(context.Context) error { return nil }, from, from.AddDate(0, 0, 6))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Sum+got[1].Sum != 3 || len(asked) == 0 || !strings.HasPrefix(asked[0], "2026-10-01") {
		t.Fatalf("samples %+v asked %v", got, asked)
	}
}

// A secret 42 refuses (rotated away) falls back to the app's next one, which is then used first.
func TestTokenFallsBackToNextSecret(t *testing.T) {
	var tried []string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			r.ParseForm()
			tried = append(tried, r.PostForm.Get("client_secret"))
			if r.PostForm.Get("client_secret") != "new" {
				w.WriteHeader(401)
				return
			}
			tokenOK(w, "T")
			return
		}
		w.Write([]byte(`{}`))
	})
	c.apps = []App{{UID: "u1", Secret: "old", Next: "new"}}
	if _, err := c.ExchangeCode(context.Background(), "code"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(context.Background(), "/v2/x", nil); err != nil {
		t.Fatal(err)
	}
	if strings.Join(tried, ",") != "old,new,new" {
		t.Fatalf("secrets tried %v", tried)
	}
	c.apps = []App{{UID: "u1", Secret: "old"}}
	tried = nil
	if _, err := c.ExchangeCode(context.Background(), "code"); err == nil || len(tried) != 1 {
		t.Fatal("no next secret: one try, the error", err, tried)
	}
}
