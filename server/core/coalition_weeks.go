package core

import (
	"encoding/json"
	"time"
)

// coalitionWeeksKept: the weeks of coalition scores kept, enough for the 12 weeks' gains a count shows.
const coalitionWeeksKept = 13

// ParseWeeks reads the kept coalition weeks (oldest first); nothing or something else is none.
func ParseWeeks(raw []byte) []map[string]any {
	var weeks []map[string]any
	if json.Unmarshal(raw, &weeks) != nil {
		return nil
	}
	return weeks
}

// CoalitionWeeks adds the coalitions' scores in bloc as the week of now (its Monday in Madrid) unless that week is kept
// already: the points each gained in a week are the next week's scores minus its own. changed says whether it added one.
func CoalitionWeeks(raw []byte, bloc Raw, now time.Time) ([]byte, bool) {
	scores := map[string]any{}
	for _, c := range Objs(bloc, "coalitions") {
		if n := Str(c, "name"); n != "" {
			scores[n] = Num(c, "score")
		}
	}
	start := weekStart(now)
	weeks, from := ParseWeeks(raw), start.Format("2006-01-02")
	if len(scores) == 0 || (len(weeks) > 0 && Str(weeks[len(weeks)-1], "from") >= from) {
		return raw, false
	}
	week := map[string]any{"from": from, "scores": scores}
	if now.Sub(start) > time.Hour { // first read after its Monday (the server started mid-week): not that Monday's scores
		week["late"] = true
	}
	weeks = append(weeks, week)
	if len(weeks) > coalitionWeeksKept {
		weeks = weeks[len(weeks)-coalitionWeeksKept:]
	}
	out, err := json.Marshal(weeks)
	if err != nil {
		return raw, false
	}
	return out, true
}
