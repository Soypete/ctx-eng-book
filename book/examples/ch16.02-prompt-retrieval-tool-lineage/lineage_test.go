package main

import (
	"testing"
	"time"
)

var now = time.Date(2027, 4, 16, 9, 0, 0, 0, time.UTC)

func TestEveryMissingDocumentHasADistinctReason(t *testing.T) {
	cands := []Candidate{
		{DocID: "admitted", Score: 0.9, Tokens: 500, Authorized: true, UpdatedAt: now},
		{DocID: "over-budget", Score: 0.8, Tokens: 800, Authorized: true, UpdatedAt: now},
		{DocID: "locked", Score: 0.95, Tokens: 10, Authorized: false, UpdatedAt: now},
		{DocID: "old", Score: 0.85, Tokens: 10, Authorized: true, UpdatedAt: now.Add(-90 * 24 * time.Hour)},
		{DocID: "weak", Score: 0.2, Tokens: 10, Authorized: true, UpdatedAt: now},
	}
	l := Admit(cands, Policy{Version: "t", MaxAge: 30 * 24 * time.Hour, MinScore: 0.5, MaxTokens: 1000}, now)

	want := map[string]Outcome{
		"admitted":    Admitted,
		"over-budget": OverBudget,
		"locked":      Unauthorized,
		"old":         Stale,
		"weak":        BelowCutoff,
		"never-seen":  NotFound,
	}
	for id, o := range want {
		if got := l.Explain(id); got != o {
			t.Errorf("Explain(%q) = %s, want %s", id, got, o)
		}
	}
	if len(l.Manifest) != 1 || l.Manifest[0] != "admitted" {
		t.Errorf("manifest = %v, want [admitted]", l.Manifest)
	}
	if l.PolicyVersion != "t" {
		t.Errorf("policy version not recorded")
	}
}

func TestProposalIsNotAnEffect(t *testing.T) {
	cases := map[string]struct {
		attempts []Attempt
		want     Effect
	}{
		"model asked only":   {[]Attempt{{Authorized: true}}, Proposed},
		"denied":             {[]Attempt{{Authorized: false}}, Denied},
		"sent, no answer":    {[]Attempt{{Authorized: true, Sent: true}}, Dispatched},
		"timed out":          {[]Attempt{{Authorized: true, Sent: true, TimedOut: true}}, Ambiguous},
		"provider rejected":  {[]Attempt{{Authorized: true, Sent: true, ProviderError: "insufficient_funds"}}, Failed},
		"receipt":            {[]Attempt{{Authorized: true, Sent: true, Receipt: "r1"}}, Succeeded},
		"timeout then error": {[]Attempt{{Authorized: true, Sent: true, TimedOut: true}, {Authorized: true, Sent: true, ProviderError: "x"}}, Ambiguous},
	}
	for name, c := range cases {
		if got := Classify(c.attempts); got != c.want {
			t.Errorf("%s: Classify = %s, want %s", name, got, c.want)
		}
	}
}

func TestLineageFollowsTheKeyAcrossWorkers(t *testing.T) {
	attempts := []Attempt{
		{IdempotencyKey: "k1", Worker: "b", Number: 2, Authorized: true, Sent: true, Receipt: "r9"},
		{IdempotencyKey: "k1", Worker: "a", Number: 1, Authorized: true, Sent: true, TimedOut: true},
	}
	ops := ByKey(attempts)["k1"]
	if len(ops) != 2 || ops[0].Worker != "a" || ops[1].Worker != "b" {
		t.Fatalf("attempts not grouped and ordered by key: %+v", ops)
	}
	if got := Classify(ops); got != Succeeded {
		t.Errorf("Classify = %s, want succeeded via worker b's receipt", got)
	}
	// Looking only at worker a's process would report an unknown outcome.
	if got := Classify(ops[:1]); got != Ambiguous {
		t.Errorf("worker a alone = %s, want ambiguous", got)
	}
}
