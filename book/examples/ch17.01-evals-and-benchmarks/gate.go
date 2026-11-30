// Package main is a small release gate for comparing a candidate AI system
// against a baseline on the same versioned eval cases.
//
// It scores five checkpoints in diagnostic order, treats some checkpoints as
// hard constraints, and only reports "release" when the candidate clears a
// threshold that was fixed before the run. All data is invented.
package main

import "fmt"

// Checkpoint is one boundary on the path from context to outcome.
type Checkpoint int

const (
	Lexical   Checkpoint = iota // found the required, authoritative, authorized sources
	Semantic                    // preserved identity, relationships, qualifiers, time
	Pragmatic                   // response or operation is permitted and valid for this actor
	Model                       // interpretation/answer meets the rubric, given admitted context
	Outcome                     // the user-visible result or state change actually happened
)

var checkpointNames = [...]string{"lexical", "semantic", "pragmatic", "model", "outcome"}

func (c Checkpoint) String() string {
	if c < Lexical || c > Outcome {
		return "none"
	}
	return checkpointNames[c]
}

// Trial is one run of one case. Pass[c] reports whether checkpoint c passed.
type Trial struct {
	Pass [5]bool
}

// FirstFailure returns the earliest failed checkpoint, or -1 if all passed.
// A failure at an earlier boundary invalidates the scores after it.
func (t Trial) FirstFailure() Checkpoint {
	for c := Lexical; c <= Outcome; c++ {
		if !t.Pass[c] {
			return c
		}
	}
	return -1
}

// Succeeded reports whether the whole pipeline succeeded on this trial.
func (t Trial) Succeeded() bool { return t.FirstFailure() == -1 }

// Case is one versioned eval case run against both systems. Baseline and
// Candidate faced the same input and captured dependencies (a paired case).
type Case struct {
	ID        string
	Slice     string // e.g. "billing", "security"
	Baseline  []Trial
	Candidate []Trial
}

// Policy is written down before anyone looks at the results.
type Policy struct {
	MinTrials     int                 // repeated trials needed to characterize variation
	MinNetWins    int                 // paired outcome wins minus losses required to release
	HardConstrain map[Checkpoint]bool // any candidate failure here blocks release
}

// Decision is the gate's verdict plus the evidence behind it.
type Decision struct {
	Verdict string // "release", "reject", or "investigate"
	Reasons []string
	Wins    int
	Losses  int
}

func successRate(trials []Trial) float64 {
	if len(trials) == 0 {
		return 0
	}
	n := 0
	for _, t := range trials {
		if t.Succeeded() {
			n++
		}
	}
	return float64(n) / float64(len(trials))
}

// Decide compares candidate and baseline case by case.
func Decide(p Policy, cases []Case) Decision {
	var d Decision
	for _, c := range cases {
		if len(c.Baseline) < p.MinTrials || len(c.Candidate) < p.MinTrials {
			d.Reasons = append(d.Reasons, fmt.Sprintf("%s: fewer than %d trials", c.ID, p.MinTrials))
		}
	}
	if len(d.Reasons) > 0 {
		d.Verdict = "investigate"
		return d
	}

	// Hard constraints are checked per case, not averaged away.
	for _, c := range cases {
		for i, t := range c.Candidate {
			// FirstFailure returns the earliest failed checkpoint, so a
			// "good answer" after an authorization failure never counts.
			if f := t.FirstFailure(); f != -1 && p.HardConstrain[f] {
				d.Reasons = append(d.Reasons,
					fmt.Sprintf("%s [%s] trial %d: hard %s failure", c.ID, c.Slice, i+1, f))
			}
		}
	}

	// Paired comparison on the terminal outcome.
	for _, c := range cases {
		b, k := successRate(c.Baseline), successRate(c.Candidate)
		switch {
		case k > b:
			d.Wins++
		case k < b:
			d.Losses++
		}
	}

	switch {
	case len(d.Reasons) > 0:
		d.Verdict = "reject"
	case d.Wins-d.Losses < p.MinNetWins:
		d.Verdict = "reject"
		d.Reasons = append(d.Reasons,
			fmt.Sprintf("net wins %d below predefined %d", d.Wins-d.Losses, p.MinNetWins))
	default:
		d.Verdict = "release"
	}
	return d
}

// ModelPassRate is the single number a naive dashboard shows: how often the
// model checkpoint passed, ignoring every other boundary.
func ModelPassRate(cases []Case, candidate bool) float64 {
	pass, total := 0, 0
	for _, c := range cases {
		trials := c.Baseline
		if candidate {
			trials = c.Candidate
		}
		for _, t := range trials {
			total++
			if t.Pass[Model] {
				pass++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float64(pass) / float64(total)
}
