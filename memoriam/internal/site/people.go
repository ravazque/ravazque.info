package site

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"slices"
	"strconv"
	"strings"
	"time"

	"ravazque.info/server/core"
)

// Person is one of 42 Madrid's 42cursus students the black hole took. Kickoff and Fell are days (YYYY-MM-DD): the
// Cursus' begin_at and end_at, the same fields the states read (never blackholed_at).
type Person struct {
	Login   string `json:"login"`
	Name    string `json:"name"`
	Photo   string `json:"-"` // the intra CDN's URL: fetched by the server, never sent to the browser
	Kickoff string `json:"kickoff"`
	Fell    string `json:"fell"`
}

// Fold keeps, from 42cursus rows of 42 Madrid, who fell in the black hole by states (core.StillIn false: the Cursus
// ended and the account closed, neither Alumni nor Transcender), never erased accounts (3b3-), staff or opted-out
// logins; most recent fall first.
func Fold(rows []any, now time.Time, optout map[string]bool) []Person {
	out := []Person{}
	for _, r := range rows {
		cu, _ := r.(map[string]any)
		u := core.Obj(cu, "user")
		login := core.Str(u, "login")
		if login == "" || optout[login] || strings.HasPrefix(login, "3b3-") || core.Bool(u, "staff?") || core.StillIn(cu, now) {
			continue
		}
		first := core.Str(u, "usual_first_name")
		if first == "" {
			first = core.Str(u, "first_name")
		}
		last, _, _ := strings.Cut(strings.TrimSpace(core.Str(u, "last_name")), " ")
		img := core.Obj(u, "image")
		photo := core.Str(core.Obj(img, "versions"), "small")
		if photo == "" {
			photo = core.Str(img, "link")
		}
		out = append(out, Person{Login: login, Name: strings.TrimSpace(first + " " + last), Photo: photo,
			Kickoff: day(core.Str(cu, "begin_at")), Fell: day(core.Str(cu, "end_at"))})
	}
	slices.SortFunc(out, func(a, b Person) int {
		if c := strings.Compare(b.Fell, a.Fell); c != 0 {
			return c
		}
		return strings.Compare(a.Login, b.Login)
	})
	return out
}

func day(ts string) string {
	if t := core.TS(ts); !t.IsZero() {
		return t.UTC().Format(time.DateOnly)
	}
	return ""
}

// sign and verify: the session cookie is "login|expiry|mac"; nothing about visitors is stored on the server.
func sign(key []byte, login string, exp time.Time) string {
	v := login + "|" + strconv.FormatInt(exp.Unix(), 10)
	return v + "|" + mac(key, v)
}

func verify(key []byte, cookie string, now time.Time) (string, bool) {
	i := strings.LastIndexByte(cookie, '|')
	if i < 0 || !hmac.Equal([]byte(cookie[i+1:]), []byte(mac(key, cookie[:i]))) {
		return "", false
	}
	login, exp, _ := strings.Cut(cookie[:i], "|")
	n, err := strconv.ParseInt(exp, 10, 64)
	if err != nil || !now.Before(time.Unix(n, 0)) || login == "" {
		return "", false
	}
	return login, true
}

func mac(key []byte, v string) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(v))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
