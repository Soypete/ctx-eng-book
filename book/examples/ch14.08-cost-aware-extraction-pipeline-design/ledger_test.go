package main

import (
	"reflect"
	"testing"
)

func byName(t *testing.T, runs []Run, name string) Run {
	t.Helper()
	for _, r := range runs {
		if r.Name == name {
			return r
		}
	}
	t.Fatalf("no run %q", name)
	return Run{}
}

// The cheapest extractor is not the cheapest pipeline.
func TestCheapestExtractorIsNotCheapestPerAcceptedAssertion(t *testing.T) {
	runs := exampleRuns()
	cheapExtract := byName(t, runs, "small-model-batched")
	baseline := byName(t, runs, "llm-every-document")
	if cheapExtract.Costs["extract"] >= baseline.Costs["extract"] {
		t.Fatal("fixture: batched config should have the cheaper extract stage")
	}
	if cheapExtract.CostPerAccepted() <= baseline.CostPerAccepted() {
		t.Fatalf("batched cost/accepted %.2f should exceed baseline %.2f once downstream stages count",
			cheapExtract.CostPerAccepted(), baseline.CostPerAccepted())
	}
}

// The lowest cost per accepted assertion still loses if it misses a required slice.
func TestConstraintsRejectCheapestConfiguration(t *testing.T) {
	runs := exampleRuns()
	cheapest := runs[0]
	for _, r := range runs {
		if r.CostPerAccepted() < cheapest.CostPerAccepted() {
			cheapest = r
		}
	}
	if cheapest.Name != "rules-only" {
		t.Fatalf("fixture: expected rules-only to be cheapest, got %s", cheapest.Name)
	}
	d := Decide(runs, required)
	if d.Chosen != "rules-plus-llm-residual" {
		t.Fatalf("chosen = %q, want rules-plus-llm-residual", d.Chosen)
	}
	if len(d.Rejected["rules-only"]) == 0 || len(d.Rejected["small-model-batched"]) == 0 {
		t.Fatalf("rejections must carry reasons: %v", d.Rejected)
	}
}

// When no run meets every constraint, report the frontier, not a blended winner.
func TestConflictingConstraintsReportFrontier(t *testing.T) {
	impossible := []Constraint{{Slice: "dates", Min: 0.99}, {Slice: "relations", Min: 0.95}}
	d := Decide(exampleRuns(), impossible)
	if d.Chosen != "" {
		t.Fatalf("chosen = %q, want none", d.Chosen)
	}
	want := []string{"llm-every-document", "rules-plus-llm-residual", "rules-only"}
	if !reflect.DeepEqual(d.Frontier, want) {
		t.Fatalf("frontier = %v, want %v", d.Frontier, want)
	}
}

// A schema or policy change must miss the cache.
func TestCacheKeyIncludesEveryVersion(t *testing.T) {
	base := CacheKey("sha:doc-17", "extractor-v4", "schema-v2", "policy-v1")
	for name, k := range map[string]string{
		"source":    CacheKey("sha:doc-17b", "extractor-v4", "schema-v2", "policy-v1"),
		"extractor": CacheKey("sha:doc-17", "extractor-v5", "schema-v2", "policy-v1"),
		"schema":    CacheKey("sha:doc-17", "extractor-v4", "schema-v3", "policy-v1"),
		"policy":    CacheKey("sha:doc-17", "extractor-v4", "schema-v2", "policy-v2"),
	} {
		if k == base {
			t.Errorf("changing %s version did not change the cache key", name)
		}
	}
	if base != CacheKey("sha:doc-17", "extractor-v4", "schema-v2", "policy-v1") {
		t.Error("cache key is not stable for unchanged inputs")
	}
}
