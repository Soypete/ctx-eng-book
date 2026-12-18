package main

import (
	"math"
	"testing"
)

func ids(cs []Candidate) map[string]Candidate {
	m := map[string]Candidate{}
	for _, c := range cs {
		m[c.ID] = c
	}
	return m
}

var dependsOnly = map[string]bool{"depends_on": true}

func allowAll(string) bool { return true }

// Similarity finds documents about payments; it does not find dependents.
func TestDenseResultsAreNotTheDependencyAnswer(t *testing.T) {
	for _, want := range []string{"checkout", "payment-api", "refunds"} {
		if _, ok := ids(denseHits)[want]; ok {
			t.Fatalf("fixture broken: dense hits already contain %s", want)
		}
	}
	got := ids(services.Dependents("payments-db", dependsOnly, 2, allowAll))
	for _, want := range []string{"checkout", "payment-api", "refunds"} {
		if _, ok := got[want]; !ok {
			t.Errorf("graph traversal missed dependent %s", want)
		}
	}
	if p := PathString(got["checkout"].Path); p != "checkout -depends_on-> payment-api -depends_on-> payments-db" {
		t.Errorf("checkout path = %q", p)
	}
}

// A "mentions" edge is not a dependency, so it must not be followed.
func TestOnlyAllowedRelationTypesAreFollowed(t *testing.T) {
	got := ids(services.Dependents("payments-db", dependsOnly, 2, allowAll))
	if _, ok := got["postmortem-0412"]; ok {
		t.Error("followed a mentions edge as if it were depends_on")
	}
}

func TestDepthLimit(t *testing.T) {
	got := ids(services.Dependents("payments-db", dependsOnly, 1, allowAll))
	if _, ok := got["checkout"]; ok {
		t.Error("depth 1 reached a two-hop dependent")
	}
	if _, ok := got["payment-api"]; !ok {
		t.Error("depth 1 missed a direct dependent")
	}
}

// A hidden node is removed during traversal: it never appears, and nothing
// reachable only through it leaks out either.
func TestAuthorizationInsideTraversal(t *testing.T) {
	got := ids(services.Dependents("payments-db", dependsOnly, 2, notRestricted))
	for _, hidden := range []string{"fraud-scorer", "invoice-mailer"} {
		if _, ok := got[hidden]; ok {
			t.Errorf("%s leaked past authorization", hidden)
		}
	}
}

func TestFuseUsesRanksAndKeepsLineage(t *testing.T) {
	graph := services.Dependents("payments-db", dependsOnly, 2, notRestricted)
	fused := Fuse([]Ranked{
		{Name: "dense", Items: denseHits},
		{Name: "lexical", Items: lexicalHits},
		{Name: "graph", Items: graph},
	}, 60)

	m := ids(fused)
	pm := m["postmortem-0412"]
	if pm.FoundBy["dense"] != 2 || pm.FoundBy["lexical"] != 1 {
		t.Errorf("postmortem lineage = %v, want dense#2 lexical#1", pm.FoundBy)
	}
	if want := 1/62.0 + 1/61.0; math.Abs(pm.Score-want) > 1e-12 {
		t.Errorf("postmortem RRF = %v, want %v", pm.Score, want)
	}
	if fused[0].ID != "postmortem-0412" {
		t.Errorf("top fused = %s; agreement across two lists should win", fused[0].ID)
	}
	// refunds was found by lexical and graph: one candidate, both ranks, path kept.
	r := m["refunds"]
	if len(r.FoundBy) != 2 || r.Path == nil {
		t.Errorf("refunds dedup lost lineage: %+v", r)
	}
	if len(fused) != len(m) {
		t.Error("duplicate IDs survived fusion")
	}
}

func TestPlanDoesNotFanOut(t *testing.T) {
	if got := Plan(Terms); len(got) != 2 || got[0] != "lexical" {
		t.Errorf("Plan(Terms) = %v", got)
	}
	if got := Plan(Relationship); len(got) != 1 || got[0] != "graph" {
		t.Errorf("Plan(Relationship) = %v", got)
	}
}
