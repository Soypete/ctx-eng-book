package main

import (
	"fmt"
	"sort"
)

// Step is one stage of a workflow with an invented cost and the number of
// times we expect it to run per task (from traces, not from hope).
type Step struct {
	Name               string
	Cost               float64
	ExpectedExecutions float64
}

// Workflow is priced as a whole: steps plus the recovery and human review
// its failures cause.
type Workflow struct {
	Name                string
	Steps               []Step
	ExpectedRecovery    float64
	ExpectedHumanReview float64
}

// ExpectedRunCost follows the module's formula:
// sum(step_cost * expected_step_executions) + recovery + human review.
func ExpectedRunCost(w Workflow) float64 {
	total := w.ExpectedRecovery + w.ExpectedHumanReview
	for _, s := range w.Steps {
		total += s.Cost * s.ExpectedExecutions
	}
	return total
}

// Observation is what one attempt produced. Defect names the specific thing
// validation found wrong; an empty Defect with Pass false means "it failed"
// with nothing new to act on.
type Observation struct {
	Pass   bool
	Defect string
}

// Outcome is the terminal result of a bounded loop.
type Outcome struct {
	State    string // "passed", "no_progress", "budget_exhausted"
	Attempts int
}

// RunBounded calls attempt until validation passes, the budget runs out, or
// an attempt produces no new observation. Another call is earned only when
// the last observation differs from every earlier one.
func RunBounded(maxAttempts int, attempt func(prev Observation) Observation) Outcome {
	seen := map[string]bool{}
	var prev Observation
	for n := 1; n <= maxAttempts; n++ {
		obs := attempt(prev)
		if obs.Pass {
			return Outcome{State: "passed", Attempts: n}
		}
		// No specific defect, or the same defect again: nothing changes the
		// next decision, so stop instead of paying for a retry.
		if obs.Defect == "" || seen[obs.Defect] {
			return Outcome{State: "no_progress", Attempts: n}
		}
		seen[obs.Defect] = true
		prev = obs
	}
	return Outcome{State: "budget_exhausted", Attempts: maxAttempts}
}

// Finding is the typed handoff a delegated worker returns to its parent.
type Finding struct {
	Worker   string
	Claim    string // the key being answered, e.g. "dependency:license"
	Value    string
	Evidence string // provenance: where the value came from
	Failed   bool
}

// Merge is the parent's reconciliation rule. It rejects findings without
// provenance and surfaces conflicts instead of resolving them by vote.
func Merge(findings []Finding) (accepted map[string]Finding, rejected []Finding, conflicts []string) {
	accepted = map[string]Finding{}
	conflicted := map[string]bool{}
	for _, f := range findings {
		if f.Failed || f.Evidence == "" {
			rejected = append(rejected, f)
			continue
		}
		if prior, ok := accepted[f.Claim]; ok && prior.Value != f.Value {
			conflicted[f.Claim] = true
			continue
		}
		accepted[f.Claim] = f
	}
	for c := range conflicted {
		delete(accepted, c)
		conflicts = append(conflicts, c)
	}
	sort.Strings(conflicts)
	return accepted, rejected, conflicts
}

func main() {
	// Invented costs in arbitrary units.
	oneShot := Workflow{
		Name:                "one-shot",
		Steps:               []Step{{"generate", 10, 1}},
		ExpectedRecovery:    0.20 * 100, // 20% of runs need a costly rollback
		ExpectedHumanReview: 0.20 * 30,
	}
	verified := Workflow{
		Name:                "generate + verify",
		Steps:               []Step{{"generate", 10, 1}, {"verify evidence", 4, 1}},
		ExpectedRecovery:    0.03 * 100,
		ExpectedHumanReview: 0.03 * 30,
	}
	for _, w := range []Workflow{oneShot, verified} {
		fmt.Printf("%-18s expected cost %.1f\n", w.Name, ExpectedRunCost(w))
	}

	stuck := RunBounded(5, func(Observation) Observation {
		return Observation{Defect: "undefined: parseConfig"}
	})
	fmt.Printf("repeated compiler error: %s after %d attempts\n", stuck.State, stuck.Attempts)

	_, rejected, conflicts := Merge([]Finding{
		{Worker: "a", Claim: "dep:license", Value: "MIT", Evidence: "LICENSE@v1.2"},
		{Worker: "b", Claim: "dep:license", Value: "GPL-3.0", Evidence: "go.sum note"},
		{Worker: "c", Claim: "dep:cve", Value: "none", Evidence: ""},
	})
	fmt.Printf("rejected %d unsourced finding(s); conflicts: %v\n", len(rejected), conflicts)
}
