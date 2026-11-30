package main

import (
	"errors"
	"testing"
)

// The retriever found every required clause; the assembler dropped one.
// Only the included-evidence boundary shows the failure.
func TestTruncationHidesRequiredClause(t *testing.T) {
	r, err := Recall(ranked, judged)
	if err != nil || r.Hits != 2 || r.Total != 2 {
		t.Fatalf("retrieved recall = %v, %v; want 2/2", r, err)
	}
	included := Assemble(ranked, 1200)
	ir, err := Recall(included, judged)
	if err != nil || ir.Hits != 1 || ir.Total != 2 {
		t.Fatalf("included recall = %v, %v; want 1/2", ir, err)
	}
	for _, u := range included {
		if u.ID == "refund-annual-exception" {
			t.Fatal("exception clause should have been truncated at budget 1200")
		}
	}
}

// The operating point is a budget decision: a larger budget restores the
// exception clause, at the cost of also including more unjudged material.
func TestLargerBudgetRestoresRecall(t *testing.T) {
	large := Assemble(ranked, 2000)
	lr, _ := Recall(large, judged)
	if lr.Hits != 2 {
		t.Fatalf("recall at budget 2000 = %v; want 2/2", lr)
	}
	if lp := Precision(large, judged); lp.Hits != 2 || lp.Total != 4 {
		t.Fatalf("precision at budget 2000 = %v; want 2/4", lp)
	}
}

func TestAssembleDeduplicates(t *testing.T) {
	got := Assemble(ranked, 10000)
	if len(got) != 4 {
		t.Fatalf("got %d units, want 4 after dedup", len(got))
	}
}

// Without a bounded judged set there is no denominator; refuse to report recall.
func TestRecallNeedsJudgments(t *testing.T) {
	if _, err := Recall(ranked, nil); !errors.Is(err, ErrNoJudgments) {
		t.Fatalf("err = %v, want ErrNoJudgments", err)
	}
}

func TestScoreKeepsDenominator(t *testing.T) {
	if got := (Score{1, 3}).String(); got != "1/3 = 0.33" {
		t.Fatalf("got %q", got)
	}
}
