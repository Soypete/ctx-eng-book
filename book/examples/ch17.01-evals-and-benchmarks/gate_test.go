package main

import (
	"strings"
	"testing"
)

func TestHigherModelScoreStillRejectedOnHardFailure(t *testing.T) {
	cases := fixture()
	if b, c := ModelPassRate(cases, false), ModelPassRate(cases, true); c <= b {
		t.Fatalf("fixture should make the naive model score rise: baseline %.2f, candidate %.2f", b, c)
	}
	d := Decide(policy(), cases)
	if d.Verdict != "reject" {
		t.Fatalf("verdict = %q, want reject", d.Verdict)
	}
	if len(d.Reasons) == 0 || !strings.Contains(d.Reasons[0], "acct-05 [security]") ||
		!strings.Contains(d.Reasons[0], "hard pragmatic failure") {
		t.Fatalf("reason should name the security case and checkpoint, got %v", d.Reasons)
	}
}

func TestReleaseWhenNoHardFailureAndMarginMet(t *testing.T) {
	cases := fixture()
	cases[4].Candidate = trials(3, all...) // fix the authorization failure
	d := Decide(policy(), cases)
	if d.Verdict != "release" {
		t.Fatalf("verdict = %q (%v), want release", d.Verdict, d.Reasons)
	}
	if d.Wins != 3 || d.Losses != 0 {
		t.Fatalf("wins/losses = %d/%d, want 3/0", d.Wins, d.Losses)
	}
}

func TestRejectBelowPredefinedMargin(t *testing.T) {
	cases := fixture()[2:4] // one tie, one win
	d := Decide(policy(), cases)
	if d.Verdict != "reject" || !strings.Contains(d.Reasons[0], "below predefined 2") {
		t.Fatalf("got %q %v, want reject below margin", d.Verdict, d.Reasons)
	}
}

func TestSingleTrialMeansInvestigate(t *testing.T) {
	cases := fixture()
	cases[0].Candidate = trials(1, all...)
	d := Decide(policy(), cases)
	if d.Verdict != "investigate" {
		t.Fatalf("verdict = %q, want investigate when variation is not characterized", d.Verdict)
	}
}

func TestEarlierFailureInvalidatesLaterScores(t *testing.T) {
	// The model "passed", but the source was wrong, so the trial failed at lexical.
	tr := trials(1, Semantic, Pragmatic, Model, Outcome)[0]
	if got := tr.FirstFailure(); got != Lexical {
		t.Fatalf("FirstFailure = %v, want lexical", got)
	}
	if tr.Succeeded() {
		t.Fatal("a trial with a lexical failure must not count as a success")
	}
}
