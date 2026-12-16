package site

import (
	"testing"
	"time"
)

var now = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

func row(login string, edit func(cu, u map[string]any)) any {
	u := map[string]any{"login": login, "first_name": "Ana", "usual_first_name": nil, "last_name": "Pérez Gómez", "active?": false,
		"alumni?": false, "staff?": false, "image": map[string]any{"link": "https://cdn.test/big.jpg", "versions": map[string]any{"small": "https://cdn.test/small.jpg"}}}
	cu := map[string]any{"grade": "Learner", "begin_at": "2024-10-07T07:00:00.000Z", "end_at": "2026-03-01T10:00:00.000Z", "user": u}
	if edit != nil {
		edit(cu, u)
	}
	return cu
}

func TestFold(t *testing.T) {
	rows := []any{
		row("gone", nil),
		row("usual", func(cu, u map[string]any) { u["usual_first_name"] = "Anita" }),
		row("here", func(cu, u map[string]any) { cu["end_at"] = "2027-03-01T10:00:00.000Z"; u["active?"] = true }),
		row("frozen", func(cu, u map[string]any) { cu["end_at"] = "2027-03-01T10:00:00.000Z" }),
		row("alum", func(cu, u map[string]any) { u["alumni?"] = true }),
		row("trans", func(cu, u map[string]any) { cu["grade"] = "Transcender" }),
		row("3b3-xyz", nil),
		row("optout", nil),
		row("staffer", func(cu, u map[string]any) { u["staff?"] = true }),
	}
	got := Fold(rows, now, map[string]bool{"optout": true})
	if len(got) != 2 {
		t.Fatalf("only who fell in the black hole, by states: %+v", got)
	}
	p := got[0]
	if p.Login != "gone" || p.Name != "Ana Pérez" || p.Photo != "https://cdn.test/small.jpg" || p.Kickoff != "2024-10-07" || p.Fell != "2026-03-01" {
		t.Fatalf("name and first surname, the small photo, kickoff and end days: %+v", p)
	}
	if got[1].Name != "Anita Pérez" {
		t.Fatal("the name in use first", got[1].Name)
	}
}

func TestSession(t *testing.T) {
	k := []byte("key")
	v := sign(k, "ana", now.Add(time.Hour))
	if l, ok := verify(k, v, now); !ok || l != "ana" {
		t.Fatal("a fresh cookie", l, ok)
	}
	if _, ok := verify(k, v, now.Add(2*time.Hour)); ok {
		t.Fatal("expired")
	}
	if _, ok := verify([]byte("other"), v, now); ok {
		t.Fatal("another key")
	}
	if _, ok := verify(k, "bob"+v[3:], now); ok {
		t.Fatal("tampered")
	}
}
