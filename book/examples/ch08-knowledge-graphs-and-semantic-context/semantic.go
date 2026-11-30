// Package main shows semantic context that keeps the distinctions a model
// would otherwise have to guess: who asserted a fact, from which source, when
// it applies, and whether the store has looked at all.
package main

import "time"

// Status is a three-valued answer. Unknown is not No.
type Status string

const (
	Yes     Status = "yes"
	No      Status = "no"
	Unknown Status = "unknown"
)

// Assertion is a relationship plus the qualifiers a bare edge drops.
type Assertion struct {
	Subject   string // canonical vendor ID, already resolved
	Predicate string
	Object    string
	Source    string // document the assertion was validated against
	ValidFrom time.Time
	ValidTo   time.Time // zero means open-ended
}

func (a Assertion) appliesAt(t time.Time) bool {
	if t.Before(a.ValidFrom) {
		return false
	}
	return a.ValidTo.IsZero() || t.Before(a.ValidTo)
}

// Store holds validated assertions and a coverage record: which subjects'
// sources were processed and validated for which predicates.
type Store struct {
	Assertions []Assertion
	Covered    map[string]map[string]bool // subject -> predicate -> processed
}

// Answer is what the model receives: a status plus the evidence behind it.
type Answer struct {
	Status   Status
	Reason   string
	Evidence []Assertion
}

// Ask answers "does subject have predicate at time t?" without turning
// missing data into a negative fact.
func (s Store) Ask(subject, predicate string, t time.Time) Answer {
	var expired []Assertion
	for _, a := range s.Assertions {
		if a.Subject != subject || a.Predicate != predicate {
			continue
		}
		if a.appliesAt(t) {
			return Answer{Yes, "validated assertion in force", []Assertion{a}}
		}
		expired = append(expired, a)
	}
	// No edge in force. Only a covered subject lets absence mean "no".
	if !s.Covered[subject][predicate] {
		return Answer{Unknown, "source not processed for this predicate", expired}
	}
	if len(expired) > 0 {
		return Answer{No, "assertion exists but does not apply at this time", expired}
	}
	return Answer{No, "source processed; no assertion found", nil}
}
