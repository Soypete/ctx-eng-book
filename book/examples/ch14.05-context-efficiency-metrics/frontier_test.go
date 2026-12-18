package main

import "testing"

var base = Constraints{MinSuccess: 0.90, MaxAuthzViolations: 0, MaxP95LatencyMS: 3000}

func names(ms []Measurement) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.Policy)
	}
	return out
}

func TestWeightedScorePicksAnInfeasiblePolicy(t *testing.T) {
	best := BestByScore(Policies)
	if best != "trimmed-prompt" {
		t.Fatalf("score picked %q, want trimmed-prompt", best)
	}
	for _, m := range Policies {
		if m.Policy == best && Infeasible(m, base) != "authorization" {
			t.Fatalf("expected the score's winner to break the authorization constraint")
		}
	}
}

func TestFrontierRemovesInfeasibleAndDominated(t *testing.T) {
	front, removed := Frontier(Policies, base)
	got := names(front)
	want := []string{"cached-summary", "scoped-retrieval"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("frontier = %v, want %v", got, want)
	}
	if removed["trimmed-prompt"] != "infeasible: authorization" {
		t.Fatalf("trimmed-prompt removed for %q", removed["trimmed-prompt"])
	}
	if removed["full-context"] != "dominated by scoped-retrieval" {
		t.Fatalf("full-context removed for %q", removed["full-context"])
	}
	if Choose(front) != "cached-summary" {
		t.Fatalf("chose %q, want cached-summary", Choose(front))
	}
}

func TestFewestTokensIsNotTheDecision(t *testing.T) {
	c := base
	c.MinSuccess = 0.93
	front, removed := Frontier(Policies, c)
	if got := Choose(front); got != "scoped-retrieval" {
		t.Fatalf("with a 0.93 floor chose %q, want scoped-retrieval", got)
	}
	if removed["cached-summary"] != "infeasible: success" {
		t.Fatalf("cached-summary (fewest tokens) removed for %q", removed["cached-summary"])
	}
}

func TestDominanceNeedsAStrictImprovement(t *testing.T) {
	a := Policies[2]
	if Dominates(a, a) {
		t.Fatal("a policy must not dominate an identical one")
	}
}

func TestNothingFeasible(t *testing.T) {
	c := Constraints{MinSuccess: 0.99, MaxP95LatencyMS: 3000}
	front, _ := Frontier(Policies, c)
	if Choose(front) != "" {
		t.Fatalf("expected no choice, got %q", Choose(front))
	}
}
