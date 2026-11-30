package main

import (
	"errors"
	"testing"
)

const query = "annual plan refunds 30 days"

func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func selectedIDs(r Result) []string {
	var ids []string
	for _, c := range r.Selected {
		ids = append(ids, c.ID)
	}
	return ids
}

func TestSupersededPolicyNeverCompetesEvenWhenItRanksFirst(t *testing.T) {
	res := Run(demoPlan(), query, demoLists(), overlap)
	if res.Status != "ok" {
		t.Fatalf("status = %q, want ok", res.Status)
	}
	if contains(res.PreRerank, "refund-2023") || contains(selectedIDs(res), "refund-2023") {
		t.Fatalf("superseded policy reached ranking or selection: pre=%v selected=%v", res.PreRerank, selectedIDs(res))
	}
	if !contains(selectedIDs(res), "refund-2025") {
		t.Fatalf("current policy not selected: %v", selectedIDs(res))
	}
}

func TestNonAuthoritativeSourceCannotFillRequiredSlot(t *testing.T) {
	res := Run(demoPlan(), query, demoLists(), overlap)
	if contains(res.PreRerank, "wiki-refunds") {
		t.Fatalf("wiki note competed for a required slot: %v", res.PreRerank)
	}
}

func TestMissingRequiredSlotStopsInsteadOfReturningBestMatch(t *testing.T) {
	lists := map[string][]Candidate{
		"lexical": {oldPolicy, wikiPost, faq},
		"dense":   {oldPolicy, faq, wikiPost},
	}
	res := Run(demoPlan(), query, lists, overlap)
	if res.Status != "insufficient" || len(res.Selected) != 0 {
		t.Fatalf("status=%q selected=%v, want insufficient with no context", res.Status, selectedIDs(res))
	}
	if len(res.Missing) != 1 || res.Missing[0] != "refund_policy" {
		t.Fatalf("missing = %v, want [refund_policy]", res.Missing)
	}
}

func TestRerankerOutageFallsBackToFusedOrderAndSaysSo(t *testing.T) {
	down := func(string, Candidate) (float64, error) { return 0, errors.New("reranker timeout") }
	res := Run(demoPlan(), query, demoLists(), down)
	if !res.RerankFallback {
		t.Fatal("fallback not recorded")
	}
	if len(res.PreRerank) != len(res.PostRerank) {
		t.Fatalf("pre %v and post %v differ in length", res.PreRerank, res.PostRerank)
	}
	for i := range res.PreRerank {
		if res.PreRerank[i] != res.PostRerank[i] {
			t.Fatalf("fallback reordered candidates: pre=%v post=%v", res.PreRerank, res.PostRerank)
		}
	}
	if res.Status != "ok" {
		t.Fatalf("status = %q, want ok on baseline order", res.Status)
	}
}

func TestFusionKeepsLineageFromEveryRetriever(t *testing.T) {
	res := Run(demoPlan(), query, demoLists(), overlap)
	for _, r := range res.Selected {
		if r.ID == "refund-2025" {
			if r.Ranks["lexical"] == 0 || r.Ranks["dense"] == 0 {
				t.Fatalf("lineage lost: %v", r.Ranks)
			}
			return
		}
	}
	t.Fatal("refund-2025 not selected")
}

func TestWithoutPlanTheObsoletePolicyWins(t *testing.T) {
	top, _ := naiveTop(query, demoLists())
	if top.ID != "refund-2023" {
		t.Fatalf("naive top = %s; the demo needs similarity alone to prefer the superseded policy", top.ID)
	}
}
