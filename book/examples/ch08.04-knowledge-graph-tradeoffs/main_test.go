package main

import "testing"

// A fixed join misses dependencies deeper than its hard-coded depth; the graph
// projection finds them. This is the case where a graph may earn its cost.
func TestGraphWinsOnVariableDepth(t *testing.T) {
	src := fixture()
	qs := questions()
	base := Evaluate(FixedJoin{src}, qs, src)
	pilot := Evaluate(Build(src), qs, src)
	if base.Recall >= 1 {
		t.Fatalf("baseline recall = %.2f, want < 1 on deep chain", base.Recall)
	}
	if pilot.Recall != 1 || pilot.Precision != 1 {
		t.Fatalf("pilot = %+v, want perfect on fresh projection", pilot)
	}
}

// When every competency question is shallow, the existing join answers it and
// the decision is to keep it.
func TestShallowQuestionsKeepExistingInterface(t *testing.T) {
	src := fixture()
	qs := []Question{{"storefront", []string{"mobile-app"}}, {"checkout", []string{"mobile-app", "storefront"}}}
	base := Evaluate(FixedJoin{src}, qs, src)
	g := Build(src)
	pilot := Evaluate(g, qs, src)
	if base != pilot {
		t.Fatalf("baseline %+v != pilot %+v on shallow questions", base, pilot)
	}
	if got := Decide(base, pilot, pilot, 0.2); got != "keep existing interface: graph does not earn its cost" {
		t.Fatalf("decision = %q", got)
	}
}

// A stale projection returns plausible paths that the source no longer
// supports, and says so only if it carries its version.
func TestStaleProjectionReturnsPlausibleWrongPaths(t *testing.T) {
	src := fixture()
	g := Build(src)
	src.Delete(Edge{"storefront", "checkout"})
	after := []Question{{"payments", []string{"checkout"}}}

	stale := Evaluate(g, after, src)
	if stale.Recall != 1 {
		t.Fatalf("stale recall = %.2f; the right answer should still be present", stale.Recall)
	}
	if stale.Precision >= 1 || stale.StaleAnswers != 1 {
		t.Fatalf("stale = %+v, want extra deleted paths and one stale answer", stale)
	}

	rebuilt := Evaluate(Build(src), after, src)
	if rebuilt.Precision != 1 || rebuilt.StaleAnswers != 0 {
		t.Fatalf("rebuilt = %+v, want fresh and exact", rebuilt)
	}
}

// Adoption requires both a measured gain and a working rebuild.
func TestDecideRequiresRebuild(t *testing.T) {
	base := Score{Precision: 1, Recall: 0.5}
	pilot := Score{Precision: 1, Recall: 1}
	if got := Decide(base, pilot, Score{Precision: 0.5, Recall: 1, StaleAnswers: 1}, 0.2); got != "keep existing interface: projection cannot be rebuilt reliably" {
		t.Fatalf("decision with failed rebuild = %q", got)
	}
	if got := Decide(base, pilot, pilot, 0.2); got != "adopt graph projection with rebuild and correction controls" {
		t.Fatalf("decision with good rebuild = %q", got)
	}
}
