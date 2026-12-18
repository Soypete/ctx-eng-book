package main

import "testing"

func exp(b Boundary, before, after float64) Experiment {
	return Experiment{Boundary: b, Changed: "x", Expected: "y", BaselineErr: before, AfterErr: after}
}

func TestUnverifiedEvaluatorBlocksEverything(t *testing.T) {
	packet := []Experiment{exp(Lexicon, .2, .2), exp(Semantics, .2, .2), exp(Pragmatics, .2, .2), exp(Orchestration, .2, .2)}
	if got := Decide(false, packet, .02); got != "verify the evaluator against human or authoritative judgments first" {
		t.Fatalf("got %q", got)
	}
}

func TestFailureThatMovesStaysASystemProblem(t *testing.T) {
	packet := []Experiment{exp(Lexicon, .2, .2), exp(Semantics, .2, .05)}
	if got := Decide(true, packet, .02); got != "keep debugging the semantics boundary" {
		t.Fatalf("got %q", got)
	}
}

func TestUntestedBoundariesBlockModelConclusion(t *testing.T) {
	packet := []Experiment{exp(Lexicon, .2, .2)}
	if got := Decide(true, packet, .02); got != "test first: semantics, pragmatics, orchestration" {
		t.Fatalf("got %q", got)
	}
}

func TestStableGapAfterAllBoundaries(t *testing.T) {
	packet := []Experiment{exp(Lexicon, .2, .19), exp(Semantics, .2, .2), exp(Pragmatics, .2, .2), exp(Orchestration, .2, .2)}
	if got := Decide(true, packet, .02); got != "stable capability gap: a model intervention is credible" {
		t.Fatalf("got %q", got)
	}
}

func TestChangingFactsStayOutOfWeights(t *testing.T) {
	for _, k := range []Kind{Price, Permission, CustomerRecord, PolicyVersion} {
		if Placement(k) != "governed state" {
			t.Errorf("%s should be governed state", k)
		}
	}
	if Placement(StableBehavior) != "training candidate" {
		t.Error("stable behavior should be a training candidate")
	}
}
