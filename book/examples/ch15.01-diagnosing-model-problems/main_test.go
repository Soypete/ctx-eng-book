package main

import (
	"strings"
	"testing"
)

// A buried passage looks like a model problem: the larger model passes too.
// The diagnosis must still point at retrieval, because that boundary was
// tested first and the direct passage alone fixed it.
func TestBuriedPassageBlamesRetrievalNotModel(t *testing.T) {
	qs := []Question{
		{ID: "q1", Keys: []string{"refund_limit"}, Want: 500},
		{ID: "q2", Keys: []string{"shipping_fee"}, Want: 12},
	}
	rep := Diagnose(baseline(), []Intervention{directPassage()}, compareModel(), qs, 0.9)

	if rep.Baseline != 0 {
		t.Fatalf("baseline = %.2f, want a reproduced failure", rep.Baseline)
	}
	if !rep.Experiments[1].Passed {
		t.Fatalf("larger model should also pass here; that is the trap")
	}
	if !strings.Contains(rep.Verdict, "retrieval and assembly") {
		t.Fatalf("verdict = %q, want the retrieval boundary", rep.Verdict)
	}
}

// When oracle context does not help and only a model swap does, the
// residual failure is a candidate model problem.
func TestOracleContextStillFailsPointsAtModel(t *testing.T) {
	qs := []Question{
		{ID: "q3", Keys: []string{"restock_fee", "loyalty_bonus"}, Want: 60},
	}
	rep := Diagnose(baseline(), []Intervention{directPassage()}, compareModel(), qs, 0.9)

	if rep.Experiments[0].Passed {
		t.Fatalf("direct passage should not fix a combination failure")
	}
	if !strings.Contains(rep.Verdict, "model capability") {
		t.Fatalf("verdict = %q, want a model-capability finding", rep.Verdict)
	}
}

// If every intervention fails, a wrong expected answer is as likely as a
// weak model. The diagnosis must not recommend training.
func TestEverythingFailsSuspectsEvaluator(t *testing.T) {
	qs := []Question{
		{ID: "bad", Keys: []string{"refund_limit"}, Want: 750}, // wrong label
	}
	rep := Diagnose(baseline(), []Intervention{directPassage()}, compareModel(), qs, 0.9)

	if !strings.Contains(rep.Verdict, "evaluator") {
		t.Fatalf("verdict = %q, want the evaluator suspected", rep.Verdict)
	}
}

// Each intervention changes one boundary and leaves the rest of the run alone.
func TestInterventionsChangeOneVariable(t *testing.T) {
	base := baseline()
	q := Question{Keys: []string{"refund_limit"}}

	ctx := directPassage().Apply(base)
	if ctx.Model(q, ctx.Context(q)) != 500 || base.Model(q, base.Context(q)) != 250 {
		t.Fatalf("direct passage should change context only")
	}
	m := compareModel().Apply(base)
	if len(m.Context(q)) != len(base.Context(q)) {
		t.Fatalf("model comparison must keep the baseline context")
	}
}

// A run that already meets the threshold is not a stable failure.
func TestPassingBaselineStops(t *testing.T) {
	qs := []Question{{ID: "q5", Keys: []string{"restock_fee"}, Want: 20}}
	rep := Diagnose(baseline(), []Intervention{directPassage()}, compareModel(), qs, 0.9)
	if len(rep.Experiments) != 0 || !strings.HasPrefix(rep.Verdict, "no stable failure") {
		t.Fatalf("got %+v", rep)
	}
}
