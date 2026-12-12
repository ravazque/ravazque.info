package main

import (
	"context"
	"testing"
	"time"
)

// Requests free to take any app spread over all of them; a pinned one waits for its own app's slot.
func TestLimiterSpreadsApps(t *testing.T) {
	l := &limiter{next: make([]time.Time, 3)}
	seen := map[int]bool{}
	start := time.Now()
	for range 3 {
		a, err := l.Acquire(context.Background(), -1)
		if err != nil {
			t.Fatal(err)
		}
		seen[a] = true
	}
	if len(seen) != 3 || time.Since(start) > 200*time.Millisecond {
		t.Fatal("three apps at once", seen, time.Since(start))
	}
	if a, _ := l.Acquire(context.Background(), 0); a != 0 || time.Since(start) < 400*time.Millisecond {
		t.Fatal("app 0 again waits its half second", a, time.Since(start))
	}
}
