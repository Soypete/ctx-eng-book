package main

import (
	"testing"
	"time"
)

func policy() Policy {
	return Policy{
		Required:         []string{"order_id", "refund_amount"},
		MaxSteps:         50,
		NoProgressWindow: 3,
		MaxTransient:     2,
		Budget:           10_000,
	}
}

func always(s Step) func(*Run) Step { return func(*Run) Step { return s } }

func TestRepeatedInvalidProposalStopsOnNoProgress(t *testing.T) {
	r := Execute(policy(), always(Step{Outcome: Invalid, Cost: 100}))
	if r.State != "no_progress" || r.Steps != 3 {
		t.Fatalf("want no_progress after 3 steps, got %s after %d", r.State, r.Steps)
	}
}

func TestCompletionClaimIsNotCompletion(t *testing.T) {
	r := Execute(policy(), always(Step{Outcome: Success, ClaimsDone: true, Cost: 100}))
	if r.State == "completed" {
		t.Fatal("a model's completion claim must not complete the run")
	}
	if r.State != "no_progress" {
		t.Fatalf("want no_progress, got %s", r.State)
	}
}

func TestCompletesWhenRequiredOutcomesHold(t *testing.T) {
	slots := []string{"order_id", "unrelated", "refund_amount"}
	r := Execute(policy(), func(r *Run) Step {
		return Step{Outcome: Success, Filled: []string{slots[r.Steps]}, Cost: 100}
	})
	if r.State != "completed" || r.Steps != 3 {
		t.Fatalf("want completed after 3 steps, got %s after %d", r.State, r.Steps)
	}
	if r.Log[1].Progress {
		t.Fatal("filling a slot the task does not require is not progress")
	}
}

func TestDeniedAndAmbiguousAreNotRetried(t *testing.T) {
	for outcome, want := range map[Outcome]string{
		Denied:    "denied",
		Ambiguous: "needs_reconciliation",
		Permanent: "failed",
	} {
		r := Execute(policy(), always(Step{Outcome: outcome, Cost: 100}))
		if r.State != want || r.Steps != 1 {
			t.Fatalf("outcome %s: want %s after 1 step, got %s after %d", outcome, want, r.State, r.Steps)
		}
	}
}

func TestTransientRetriesAreBounded(t *testing.T) {
	r := Execute(policy(), always(Step{Outcome: Transient, Cost: 100}))
	if r.State != "failed" || r.Steps != 3 {
		t.Fatalf("want failed after 1 try + 2 retries, got %s after %d", r.State, r.Steps)
	}
	for _, rec := range r.Log {
		if rec.Backoff < 0 || rec.Backoff >= 100*time.Millisecond<<6 {
			t.Fatalf("step %d: backoff %v outside [0, cap)", rec.Step, rec.Backoff)
		}
	}
}

func TestBudgetStopsAProductiveLoop(t *testing.T) {
	p := policy()
	p.Required = []string{"a", "b", "c", "d"}
	p.Budget = 250
	slots := []string{"a", "b", "c", "d"}
	r := Execute(p, func(r *Run) Step {
		return Step{Outcome: Success, Filled: []string{slots[r.Steps]}, Cost: 100}
	})
	if r.State != "budget_exhausted" || r.Steps != 3 {
		t.Fatalf("want budget_exhausted after 3 steps, got %s after %d", r.State, r.Steps)
	}
}
