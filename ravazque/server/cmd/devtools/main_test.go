package main

import "testing"

// The requests per app and hour a count leaves for people signing in: CAMPUS_RESERVE, 400 unless set (owner, 2026-12-02:
// the pool's run with 160).
func TestCampusReserve(t *testing.T) {
	t.Setenv("CAMPUS_RESERVE", "")
	if r := campusReserve(); r != 400 {
		t.Fatalf("default %d", r)
	}
	t.Setenv("CAMPUS_RESERVE", "160")
	if r := campusReserve(); r != 160 {
		t.Fatalf("set %d", r)
	}
	t.Setenv("CAMPUS_RESERVE", "-5")
	if r := campusReserve(); r != 400 {
		t.Fatalf("a negative one %d", r)
	}
}
