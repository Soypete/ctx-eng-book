package main

import (
	"errors"
	"testing"
)

// The post's claim: the cheaper call can be the more expensive answer.
func TestCheaperCallCanCostMorePerSuccess(t *testing.T) {
	lean, full := leanRuns(), fullRuns()
	if MeanCallCost(lean, rates) >= MeanCallCost(full, rates) {
		t.Fatal("expected the lean policy to look cheaper per call")
	}
	leanPS, err := CostPerSuccess(lean, rates)
	if err != nil {
		t.Fatal(err)
	}
	fullPS, err := CostPerSuccess(full, rates)
	if err != nil {
		t.Fatal(err)
	}
	if leanPS <= fullPS {
		t.Fatalf("expected lean to cost more per success: lean %.4f full %.4f", leanPS, fullPS)
	}
}

// Without the review tail, the smaller policy wins. Measure; don't assume.
func TestSmallerWinsWhenOutcomesHold(t *testing.T) {
	lean := workload("lean", 10, 1_500, 300, 0)
	full := workload("full", 10, 6_000, 300, 0)
	leanPS, _ := CostPerSuccess(lean, rates)
	fullPS, _ := CostPerSuccess(full, rates)
	if leanPS >= fullPS {
		t.Fatalf("expected lean to win when it never fails: lean %.4f full %.4f", leanPS, fullPS)
	}
}

func TestNoSuccessesIsAnError(t *testing.T) {
	runs := []Run{{InputTokens: 100, OutputTokens: 10}}
	if _, err := CostPerSuccess(runs, rates); !errors.Is(err, ErrNoSuccesses) {
		t.Fatalf("want ErrNoSuccesses, got %v", err)
	}
}

func TestAdmitReservesOutputAndReportsDrops(t *testing.T) {
	items := []Item{
		{"instructions", 800, true},
		{"chat history", 5_000, false},
		{"evidence", 1_200, true},
		{"similar tickets", 900, false},
	}
	b := Budget{Window: 4_000, OutputReserve: 1_000}
	admitted, dropped, err := Admit(items, b)
	if err != nil {
		t.Fatal(err)
	}
	used := 0
	for _, it := range admitted {
		used += it.Tokens
	}
	if used > b.Window-b.OutputReserve {
		t.Fatalf("admitted %d tokens, over the %d left after the output reserve", used, b.Window-b.OutputReserve)
	}
	if len(admitted) != 3 || admitted[0].Name != "instructions" || admitted[1].Name != "evidence" {
		t.Fatalf("required items must be admitted first, got %v", names(admitted))
	}
	if len(dropped) != 1 || dropped[0].Name != "chat history" {
		t.Fatalf("drops must be reported, got %v", names(dropped))
	}
}

func TestRequiredThatDoesNotFitFailsExplicitly(t *testing.T) {
	items := []Item{{"instructions", 800, true}, {"evidence", 1_500, true}}
	admitted, _, err := Admit(items, Budget{Window: 3_000, OutputReserve: 1_000})
	if !errors.Is(err, ErrRequiredDoesNotFit) {
		t.Fatalf("want ErrRequiredDoesNotFit, got %v", err)
	}
	if admitted != nil {
		t.Fatal("a failed admission must not return a partial context")
	}
}
