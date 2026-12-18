package main

import (
	"fmt"
	"sort"
)

// State is what we know about one property on one entity. "Missing" is not
// a single state: each of these calls for a different response.
type State string

const (
	Present       State = "present"
	Absent        State = "absent"         // the expected source did not supply it
	Unknown       State = "unknown"        // the source says the value is not known
	NotApplicable State = "not_applicable" // the property does not apply to this entity
	Withheld      State = "withheld"       // the caller is not authorized to receive it
	Stale         State = "stale"          // a value exists but is too old for this task
	Invalid       State = "invalid"        // a value failed validation
)

// Requirement says a task needs a property and which absence states it accepts.
type Requirement struct {
	Property     string
	AcceptAbsent []State
}

// Task is a versioned competency question: the denominator lives here, not in
// the ontology's full list of permitted properties.
type Task struct {
	Name          string
	SchemaVersion string
	Requires      []Requirement
}

// Report keeps the numerator and denominator instead of a bare percentage.
type Report struct {
	Task          string
	SchemaVersion string
	Present       int
	Applicable    int
	Accepted      []string // permitted absence states, e.g. unknown end date
	Withheld      []string // an access decision, not a data defect
	Defects       []string // absent, stale, invalid, or an unpermitted unknown
}

// Ready is true when nothing blocks this task for this caller.
func (r Report) Ready() bool { return len(r.Defects) == 0 && len(r.Withheld) == 0 }

func (r Report) String() string {
	return fmt.Sprintf("%s %d/%d (schema %s) ready=%t", r.Task, r.Present, r.Applicable, r.SchemaVersion, r.Ready())
}

// Score measures one entity against one task. Properties the task does not
// require never enter the denominator.
func Score(t Task, entity map[string]State) Report {
	r := Report{Task: t.Name, SchemaVersion: t.SchemaVersion}
	for _, req := range t.Requires {
		s, ok := entity[req.Property]
		if !ok {
			s = Absent
		}
		if s == NotApplicable {
			continue // leaves the denominator; not a failure
		}
		r.Applicable++
		switch {
		case s == Present:
			r.Present++
		case s == Withheld:
			r.Withheld = append(r.Withheld, req.Property) // access, not data
		case accepts(req, s):
			r.Accepted = append(r.Accepted, req.Property+":"+string(s))
		default: // absent, stale, invalid, or an unknown the task can't use
			r.Defects = append(r.Defects, req.Property+":"+string(s))
		}
	}
	return r
}

func accepts(req Requirement, s State) bool {
	for _, a := range req.AcceptAbsent {
		if a == s {
			return true
		}
	}
	return false
}

// FillRate is the dashboard metric this example argues against: every
// property the ontology permits, every non-present state counted as missing.
func FillRate(entity map[string]State) float64 {
	if len(entity) == 0 {
		return 0
	}
	present := 0
	for _, s := range entity {
		if s == Present {
			present++
		}
	}
	return float64(present) / float64(len(entity))
}

func sortedKeys(m map[string]State) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
