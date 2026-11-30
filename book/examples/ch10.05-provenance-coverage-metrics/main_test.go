package main

import "testing"

func TestCitationIsNotCoverage(t *testing.T) {
	items := sampleItems()
	for _, it := range items {
		if !HasCitation(it) {
			t.Fatalf("%s: sample should look cited", it.ID)
		}
	}
	r := Measure(items)
	if r.Items.Num == r.Items.Den {
		t.Fatalf("item coverage %s: contract checks should find gaps citations hide", r.Items)
	}
}

func TestFieldCoverageExposesWhatAnAverageHides(t *testing.T) {
	r := Measure(sampleItems())
	if got := r.Fields["graph_path.assertion_sources"]; got.Num != 0 || got.Den != 2 {
		t.Fatalf("graph_path.assertion_sources = %s, want 0/2", got)
	}
	if got := r.Fields["passage.document"]; got.Num != got.Den {
		t.Fatalf("passage.document = %s, want complete", got)
	}
	if got := r.ByType["record"]; got.Num != got.Den {
		t.Fatalf("record coverage = %s, want complete", got)
	}
}

func TestAuthoritativeRecordNeedsNoConfidence(t *testing.T) {
	rec := sampleItems()[0]
	if _, ok := rec.Fields["confidence"]; ok {
		t.Fatal("sample record should not carry a confidence score")
	}
	if m := Missing(rec); len(m) != 0 {
		t.Fatalf("record missing %v; confidence must not be required", m)
	}
}

func TestGateFollowsConsequence(t *testing.T) {
	cases := map[string]Outcome{
		"acct-42":               Include,
		"faq#intro":             Degrade, // background without a publication date
		"acct-42->owner":        Exclude, // evidence without assertion sources
		"summary-acct-42":       Block,   // action without a policy decision
		"refund-policy#s3":      Include,
		"acct-42->plan->region": Exclude,
	}
	for _, it := range sampleItems() {
		if got := Gate(it); got != cases[it.ID] {
			t.Errorf("%s: Gate = %s, want %s", it.ID, got, cases[it.ID])
		}
	}
}

func TestUnknownTypeHasNoContract(t *testing.T) {
	it := Item{ID: "x", Type: "screenshot", Role: "evidence", Fields: map[string]string{"url": "https://example.com"}}
	if !HasCitation(it) {
		t.Fatal("a URL should satisfy the naive check")
	}
	if m := Missing(it); len(m) != 1 || m[0] != "contract" {
		t.Fatalf("Missing = %v, want [contract]", m)
	}
}
