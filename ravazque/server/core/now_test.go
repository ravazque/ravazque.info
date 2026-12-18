package core

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func nowFixture() Raw {
	o := func(kv ...any) map[string]any {
		m := map[string]any{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	}
	return Raw{
		"user": o("id", 900001.0, "login", "peer01", "displayname", "Peer One", "wallet", 576.0, "correction_point", 7.0,
			"location", "c1r1s1", "staff?", false, "alumni?", false, "active?", true,
			"campus_users", []any{o("campus_id", 22.0, "is_primary", true)},
			"cursus_users", []any{
				o("cursus_id", 9.0, "cursus", o("name", "C Piscine"), "grade", "Pisciner", "level", 4.67, "begin_at", "2024-07-01T08:00:00.000Z"),
				o("cursus_id", 21.0, "cursus", o("name", "42cursus"), "grade", "Learner", "level", 11.42, "begin_at", "2024-09-16T07:42:00.000Z", "end_at", nil),
			},
			"projects_users", []any{
				o("id", 11.0, "occurrence", 1.0, "final_mark", 101.0, "status", "finished", "validated?", true, "marked_at", "2026-11-25T10:00:00.000Z",
					"project", o("id", 1.0, "name", "ft_irc", "slug", "ft_irc")),
				o("id", 12.0, "occurrence", 0.0, "final_mark", nil, "status", "in_progress", "validated?", nil, "marked_at", nil,
					"project", o("id", 2.0, "name", "Inception", "slug", "inception")),
			}),
		"coalitions":       []any{o("id", 45.0, "name", "Zefiria", "slug", "zefiria", "color", "#E39F0B")},
		"coalitions_users": []any{o("id", 777.0, "coalition_id", 45.0, "score", 5836.0)},
		"coalition_scores": []any{o("scoreable_type", "Location", "calculation_id", 7.0, "created_at", "2026-11-15T10:00:00.000Z", "value", 500.0)},
		"locations": []any{ // 54 h from Sunday to Thursday; the last logout had the hours and no bonus came
			o("begin_at", "2026-11-22T08:00:00.000Z", "end_at", "2026-11-22T20:00:00.000Z"),
			o("begin_at", "2026-11-23T08:00:00.000Z", "end_at", "2026-11-23T20:00:00.000Z"),
			o("begin_at", "2026-11-24T08:00:00.000Z", "end_at", "2026-11-24T20:00:00.000Z"),
			o("begin_at", "2026-11-25T08:00:00.000Z", "end_at", "2026-11-25T20:00:00.000Z"),
			o("begin_at", "2026-11-26T08:00:00.000Z", "end_at", "2026-11-26T14:00:00.000Z"),
		},
		"ahead_corrector": []any{
			o("begin_at", "2026-11-29T15:30:00.000Z", "team", o("project_id", 1.0), "correcteds", []any{o("login", "peer02")}),
			o("begin_at", "2026-11-20T10:00:00.000Z", "team", o("project_id", 1.0)), // already past: the API's range is checked again
		},
		"ahead_corrected": []any{o("begin_at", "2026-11-30T09:00:00.000Z", "team", o("project_id", 2.0), "corrector", "invisible")},
		"correction_points": []any{
			o("reason", "Earning after defense", "sum", 2.0, "created_at", "2026-11-28T10:00:00.000Z"),
			o("reason", "Earning after defense", "sum", 1.0, "created_at", "2026-11-24T10:00:00.000Z"),
			o("reason", "Earning after defense", "sum", 1.0, "created_at", "2026-11-20T10:00:00.000Z"), // last whole week (16–22 Nov)
			o("reason", "Earning after defense", "sum", 1.0, "created_at", "2026-11-10T10:00:00.000Z"),
			o("reason", PoolRefund, "sum", 1.0, "created_at", "2026-11-27T09:00:00.000Z"),
		},
		"quests_users": []any{o("quest", o("name", "Common Core Rank 04"), "validated_at", "2026-10-01T10:00:00.000Z"),
			o("quest", o("name", "Common Core Rank 05"), "validated_at", nil)},
	}
}

func TestNow(t *testing.T) {
	bloc := Raw{"coalitions": []any{map[string]any{"id": 45.0, "name": "Zefiria", "score": 100.0}, map[string]any{"id": 46.0, "name": "Other", "score": 200.0}}}
	n := Now(nowFixture(), bloc, time.Date(2026, 11, 29, 12, 0, 0, 0, Madrid))
	b, _ := json.Marshal(n)
	got := string(b)
	for _, want := range []string{
		`"profile":{"login":"peer01","name":"Peer One","level":11.42,"grade":"Learner","wallet":576,"correction_point":7,"on_campus":true,"kind":"student"}`,
		`"extras":{"cursus":[{"name":"C Piscine","grade":"Pisciner","level":4.67},{"name":"42cursus","grade":"Learner","level":11.42}],"quests":[{"name":"Common Core Rank 04","validated":"2026-10-01 12:00"},{"name":"Common Core Rank 05","validated":null}]}`,
		`"projects":[{"id":1,"name":"ft_irc","slug":"ft_irc","status":"finished","validated":true,"mark":101,"marked":"2026-11-25 11:00","occurrence":1,"attempts":[]},{"id":2,"name":"Inception","slug":"inception","status":"in_progress","validated":null,"mark":null,"marked":null,"occurrence":0,"attempts":[]}]`,
		`"coalition":{"name":"Zefiria","slug":"zefiria","color":"#E39F0B","score":5836,"place":2,"of":2}`,
		`"ahead":[{"at":"2026-11-29 16:30","at_ms":1795966200000,"role":"corrector","project":"ft_irc"},{"at":"2026-11-30 10:00","at_ms":1796029200000,"role":"corrected","project":"Inception"}]`,
		`"points":{"given_7d":2,"given_week":1,"week_from":"2026-11-16","doubles_3d":1,"sale_at":"2026-11-27 10:00"}`,
		`"bonus_paused":true`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Now lacks\n%s\nin\n%s", want, got)
		}
	}
	if strings.Contains(got, "peer02") || strings.Contains(got, "invisible") {
		t.Errorf("Now names the other side of an evaluation: %s", got)
	}
	if !strings.Contains(got, `"bonus":[{"hours":50,`) || !strings.Contains(got, `{"hours":80,`) {
		t.Errorf("bonus lacks a tier: %s", got)
	}
}

// The award came at that logout: the bonus is not paused.
func TestNowBonusGiven(t *testing.T) {
	d := nowFixture()
	d["coalition_scores"] = append(List(d, "coalition_scores"), map[string]any{"scoreable_type": "Location", "calculation_id": 7.0, "created_at": "2026-11-26T14:00:05.000Z", "value": 500.0})
	if n := Now(d, nil, time.Date(2026, 11, 29, 12, 0, 0, 0, Madrid)); n.B("bonus_paused") {
		t.Fatal("paused although the bonus came at the logout")
	}
}

// make dev's saved profiles are never extracted: their summary comes from the report, without evaluations ahead or points.
func TestNowFromReport(t *testing.T) {
	rep, err := ParseOrdered([]byte(`{"profile":{"login":"peer01","name":"Peer One","wallet":576,"correction_point":7,
		"coalition":{"name":"Zefiria","color":"#E39F0B","score":5836}},
		"extras":{"cursus":[{"name":"42cursus","level":11.42,"grade":"Learner","begin":"2024-09-16 09:42"}],"quests":[{"name":"Common Core Rank 04","validated":"2026-10-01 12:00"}]},
		"projects":[{"id":1,"name":"ft_irc","slug":"ft_irc","status":"finished","validated":true,"mark":101,"marked":"2026-11-25 11:00","occurrence":1,"attempts":[{"n":1}],"xp":100}],
		"logtime_bonus":{"at":"2026-11-29T10:00:00+00:00","open":true,"sessions":[],"last":{"50":null,"80":null}}}`))
	if err != nil {
		t.Fatal(err)
	}
	bloc := Raw{"coalitions": []any{map[string]any{"id": 45.0, "name": "Zefiria", "score": 300.0}, map[string]any{"id": 46.0, "name": "Other", "score": 200.0}}}
	b, _ := json.Marshal(NowFromReport(rep, bloc, time.Date(2026, 11, 29, 12, 0, 0, 0, Madrid)))
	got := string(b)
	for _, want := range []string{
		`"profile":{"login":"peer01","name":"Peer One","level":11.42,"grade":"Learner","wallet":576,"correction_point":7,"on_campus":true,"kind":null}`,
		`"extras":{"cursus":[{"name":"42cursus","grade":"Learner","level":11.42}],"quests":[{"name":"Common Core Rank 04","validated":"2026-10-01 12:00"}]}`,
		`"projects":[{"id":1,"name":"ft_irc","slug":"ft_irc","status":"finished","validated":true,"mark":101,"marked":"2026-11-25 11:00","occurrence":1,"attempts":[{"n":1}]}]`,
		`"coalition":{"name":"Zefiria","slug":null,"color":"#E39F0B","score":5836,"place":1,"of":2}`,
		`"bonus_paused":false,"ahead":[],"points":null`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("NowFromReport lacks\n%s\nin\n%s", want, got)
		}
	}
}
