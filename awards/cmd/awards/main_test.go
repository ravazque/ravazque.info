package main

import (
	"context"
	"slices"
	"testing"
	"time"
)

// One request a second for the whole site, the apps in turn; a pinned one (the sign-in app) takes the next second too.
func TestLimiterOneASecondAppsInTurn(t *testing.T) {
	l := &limiter{apps: 3}
	start := time.Now()
	var got []int
	for range 4 {
		a, err := l.Acquire(context.Background(), -1)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, a)
	}
	if !slices.Equal(got, []int{0, 1, 2, 0}) {
		t.Fatal("not in turn", got)
	}
	if d := time.Since(start); d < 2900*time.Millisecond || d > 3500*time.Millisecond {
		t.Fatal("four requests take three seconds", d)
	}
	if a, _ := l.Acquire(context.Background(), 2); a != 2 || time.Since(start) < 3900*time.Millisecond {
		t.Fatal("a pinned app waits its second too", a, time.Since(start))
	}
}
