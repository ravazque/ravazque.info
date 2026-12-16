// Package rules holds the awards' decisions that need no storage: who may sign in, and when a category takes votes.
package rules

import (
	"time"

	"ravazque.info/server/core"
)

type Role int

const (
	Refused Role = iota
	Voter        // staff too since 2026-12-16 (owner)
)

// Who decides the role of a /v2/me (or /v2/users/:id) object: 42 Madrid as primary campus; pisciners refused;
// students, transcenders, alumni, frozen, blackholed and staff vote.
func Who(user core.Raw, now time.Time) (Role, core.Kind, string) {
	var primary core.Raw
	for _, c := range core.Objs(user, "campus_users") {
		if core.Bool(c, "is_primary") {
			primary = c
			break
		}
	}
	if primary == nil || core.Num(primary, "campus_id") != core.MadridCampus {
		return Refused, "", "campus"
	}
	switch k := core.ProfileKind(user, now); k {
	case core.Pisciner:
		return Refused, k, "piscine"
	default:
		return Voter, k, ""
	}
}

type Phase string

const (
	Soon   Phase = "soon"
	Open   Phase = "open"
	Closed Phase = "closed"
)

// PhaseOf: a zero window is not set yet (soon); voting runs from <= now < to.
func PhaseOf(now, from, to time.Time) Phase {
	switch {
	case from.IsZero() || to.IsZero() || now.Before(from):
		return Soon
	case now.Before(to):
		return Open
	default:
		return Closed
	}
}
