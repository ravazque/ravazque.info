package site

import (
	"testing"
	"time"

	"ravazque.info/server/core"
)

// The list is read again every day at midnight, Madrid time: due once the last read is older than the last midnight.
func TestRefreshDueAtMidnight(t *testing.T) {
	at := func(d, h, m int) time.Time { return time.Date(2026, 12, d, h, m, 0, 0, core.Madrid) }
	for _, c := range []struct {
		last, now time.Time
		due       bool
		wait      time.Duration
	}{
		{time.Time{}, at(22, 21, 0), true, 3 * time.Hour},
		{at(21, 0, 5), at(21, 23, 59), false, time.Minute},
		{at(21, 0, 5), at(22, 0, 0), true, 24 * time.Hour},
		{at(22, 0, 1), at(22, 18, 0), false, 6 * time.Hour},
	} {
		if got := refreshDue(c.last, c.now); got != c.due {
			t.Errorf("last %v now %v: due %v", c.last, c.now, got)
		}
		if got := untilRefresh(c.now); got != c.wait {
			t.Errorf("now %v: wait %v, want %v", c.now, got, c.wait)
		}
	}
}
