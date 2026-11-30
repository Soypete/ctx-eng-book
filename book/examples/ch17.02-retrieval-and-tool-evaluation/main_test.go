package main

import "testing"

var (
	agent   = Actor{Scopes: map[string]bool{"issue_refund": true}}
	lexical = Config{Name: "lexical", Routes: []string{"lexical"}, K: 2}
	hybrid  = Config{Name: "hybrid", Routes: []string{"lexical", "vector"}, K: 2}
	oracle  = Config{Name: "oracle", Oracle: true}
)

// The post's claim: candidate recall rises while admission and outcome stay flat.
func TestCandidateRecallRisesWhileOutcomeIsFlat(t *testing.T) {
	l := evaluate(fixtures(), lexical, agent)
	h := evaluate(fixtures(), hybrid, agent)
	if !(h.CandidateRecall > l.CandidateRecall) {
		t.Fatalf("candidate recall: hybrid %.2f, lexical %.2f; want hybrid higher", h.CandidateRecall, l.CandidateRecall)
	}
	if h.AdmissionRecall != l.AdmissionRecall || h.Outcome != l.Outcome {
		t.Fatalf("want flat admission and outcome; lexical %+v hybrid %+v", l, h)
	}
}

// The flat average hides two cases trading places at different stages.
func TestFirstFailureMovesBetweenStages(t *testing.T) {
	l := evaluate(fixtures(), lexical, agent)
	h := evaluate(fixtures(), hybrid, agent)
	if got := l.Failures["money-back-paraphrase"]; got != "candidate retrieval" {
		t.Errorf("lexical paraphrase case: got %q, want candidate retrieval", got)
	}
	if _, failed := l.Failures["refund-window"]; failed {
		t.Errorf("lexical refund-window should pass")
	}
	if got := h.Failures["refund-window"]; got != "final admission" {
		t.Errorf("hybrid refund-window case: got %q, want final admission", got)
	}
	if _, failed := h.Failures["money-back-paraphrase"]; failed {
		t.Errorf("hybrid paraphrase case should pass")
	}
}

// Oracle evidence separates retrieval failures from reader failures.
func TestOracleAblationClearsRetrievalStages(t *testing.T) {
	if r := evaluate(fixtures(), oracle, agent); r.Outcome != 1 {
		t.Fatalf("oracle outcome %.2f, failures %v; want 1.0", r.Outcome, r.Failures)
	}
}

// Unlabeled candidates are reported, not silently scored as irrelevant.
func TestUnjudgedCandidatesAreReported(t *testing.T) {
	h := evaluate(fixtures(), hybrid, agent)
	if h.Unjudged == 0 {
		t.Fatal("hybrid retrieved an unlabeled passage; want it counted as unjudged")
	}
	if h.Unauthorized != 1 {
		t.Fatalf("blocked candidates = %d, want 1", h.Unauthorized)
	}
}

// A correct operation selection is not a correct operation.
func TestCorrectSelectionCanStillFail(t *testing.T) {
	c := fixtures()[0]
	tr := run(c, oracle)
	if got := firstFailure(c, tr, Actor{Scopes: map[string]bool{}}, NewProvider()); got != "authorization" {
		t.Errorf("unscoped actor: got %q, want authorization", got)
	}
	p := NewProvider()
	p.AckWithoutEffect = true
	if got := firstFailure(c, tr, agent, p); got != "postcondition" {
		t.Errorf("ack without effect: got %q, want postcondition", got)
	}
	missingKey := tr
	op := *tr.Proposal
	op.Key = ""
	missingKey.Proposal = &op
	if got := firstFailure(c, missingKey, agent, NewProvider()); got != "idempotency" {
		t.Errorf("missing key: got %q, want idempotency", got)
	}
}

// Retrying with the same key must not create a second refund.
func TestRetryWithSameKeyHasOneEffect(t *testing.T) {
	p := NewProvider()
	op := fixtures()[0].Expected
	p.Refund(op)
	p.Refund(op)
	if p.Effects != 1 {
		t.Fatalf("effects = %d, want 1", p.Effects)
	}
}
