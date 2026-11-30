// Package main shows a bounded agent loop: the model proposes each step, and
// software owns progress, retry policy, budgets, and the terminal state.
package main

import (
	"math/rand"
	"time"
)

// Outcome is the harness's classification of what one step observed.
type Outcome int

const (
	Success   Outcome = iota // the step ran and returned a usable result
	Transient                // timeout on a safe, idempotent read
	Invalid                  // the proposal failed validation
	Denied                   // authorization said no
	Permanent                // known failure that retrying cannot fix
	Ambiguous                // a side effect may or may not have happened
)

func (o Outcome) String() string {
	return [...]string{"success", "transient", "invalid", "denied", "permanent", "ambiguous"}[o]
}

// Step is what one model proposal plus its tool call produced.
type Step struct {
	Outcome    Outcome
	Filled     []string // required evidence slots this step satisfied
	ClaimsDone bool     // the model says it is finished
	Cost       int      // tokens, cents, or any unit the budget uses
}

// Policy is the boundary. None of it lives in the prompt.
type Policy struct {
	Required         []string // what "done" means, checked by software
	MaxSteps         int
	NoProgressWindow int // consecutive steps allowed without new progress
	MaxTransient     int // retries for transient failures
	Budget           int
}

// Record is one line of the loop's audit trail.
type Record struct {
	Step     int
	Outcome  Outcome
	Progress bool
	Backoff  time.Duration
	Spent    int
}

// Run is the loop's state. State is empty until a terminal state is reached.
type Run struct {
	Filled     map[string]bool
	Steps      int
	Stalled    int
	Transients int
	Spent      int
	State      string
	Log        []Record
}

// Execute runs propose until the policy, not the model, reaches a terminal state.
func Execute(p Policy, propose func(*Run) Step) Run {
	r := Run{Filled: map[string]bool{}}
	for r.State == "" {
		if r.Spent >= p.Budget {
			r.State = "budget_exhausted"
			break
		}
		if r.Steps >= p.MaxSteps {
			r.State = "step_limit"
			break
		}
		s := propose(&r)
		r.Steps++
		r.Spent += s.Cost
		rec := Record{Step: r.Steps, Outcome: s.Outcome, Spent: r.Spent}

		switch s.Outcome {
		case Denied:
			r.State = "denied" // terminal until authority changes
		case Ambiguous:
			r.State = "needs_reconciliation" // never retry blind
		case Permanent:
			r.State = "failed"
		case Transient:
			if r.Transients++; r.Transients > p.MaxTransient {
				r.State = "failed"
			}
			rec.Backoff = backoff(r.Transients)
		default: // Success or Invalid: judge progress, not prose
			rec.Progress = r.record(p, s)
		}
		r.Log = append(r.Log, rec)
	}
	return r
}

// record counts progress and decides completion. A completion claim alone is
// not progress; only newly filled required slots are.
func (r *Run) record(p Policy, s Step) bool {
	progress := false
	for _, slot := range s.Filled {
		if isRequired(p, slot) && !r.Filled[slot] {
			r.Filled[slot] = true
			progress = true
		}
	}
	if progress {
		r.Stalled = 0
	} else {
		r.Stalled++
	}
	switch {
	case len(r.Filled) == len(p.Required):
		r.State = "completed"
	case r.Stalled >= p.NoProgressWindow:
		r.State = "no_progress"
	}
	return progress
}

func isRequired(p Policy, slot string) bool {
	for _, req := range p.Required {
		if req == slot {
			return true
		}
	}
	return false
}

// backoff is exponential with full jitter, capped, so workers retrying the
// same dependency do not all come back at once.
func backoff(attempt int) time.Duration {
	ceiling := 100 * time.Millisecond << min(attempt, 6)
	return time.Duration(rand.Int63n(int64(ceiling)))
}
