package main

import (
	"errors"
	"math"
	"testing"
)

var query = []float64{0.9, 0.9, 0.0}

func TestSimilarityAloneReturnsOutOfScopeChunks(t *testing.T) {
	ix, _ := demoIndex()
	got, err := ix.Search("embed-v3", query, nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	// The two nearest chunks are the wrong version and the wrong tenant.
	if got[0].Chunk.ID != "c1" || got[1].Chunk.ID != "c2" {
		t.Fatalf("expected c1 (acme v2) then c2 (globex), got %s, %s", got[0].Chunk.ID, got[1].Chunk.ID)
	}
}

func TestScopedSearchAndHydrationKeepOnlyEligibleEvidence(t *testing.T) {
	ix, docs := demoIndex()
	scoped, err := ix.Search("embed-v3", query, &Filter{Tenant: "acme", Version: "v3"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range scoped {
		if c.Chunk.Tenant != "acme" || c.Chunk.Version != "v3" {
			t.Fatalf("filter leaked %s", c.Chunk.ID)
		}
	}
	// c4 survives the filter but its canonical document was deleted.
	if scoped[0].Chunk.ID != "c4" {
		t.Fatalf("expected deleted-source chunk c4 ranked first before hydration, got %s", scoped[0].Chunk.ID)
	}
	got := Hydrate(scoped, docs)
	if len(got) != 1 || got[0].Chunk.ID != "c3" {
		t.Fatalf("expected only paraphrased c3 after hydration, got %v", got)
	}
}

func TestModelMismatchIsAnError(t *testing.T) {
	ix, _ := demoIndex()
	if _, err := ix.Search("embed-v4", query, nil, 3); !errors.Is(err, ErrModelMismatch) {
		t.Fatalf("expected ErrModelMismatch, got %v", err)
	}
}

func TestNormalizedDotIsCosine(t *testing.T) {
	a, b := []float64{3, 4, 0}, []float64{4, 3, 0}
	want := (3*4 + 4*3) / (5.0 * 5.0)
	if got := dot(normalize(a), normalize(b)); math.Abs(got-want) > 1e-12 {
		t.Fatalf("got %v want %v", got, want)
	}
}
