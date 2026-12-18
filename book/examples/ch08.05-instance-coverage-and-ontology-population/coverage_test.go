package main

import "testing"

func TestNodesPresentButPathsMissing(t *testing.T) {
	src, g, scope := sample()
	r := PathCoverage(src, g, scope)
	if r.Eligible != 4 {
		t.Fatalf("eligible = %d, want 4 (other-tenant record must not count)", r.Eligible)
	}
	if r.StudentNodes != r.Eligible {
		t.Fatalf("student nodes = %d, want all %d present", r.StudentNodes, r.Eligible)
	}
	if r.PathsAnswered != 1 {
		t.Fatalf("paths answered = %d, want 1", r.PathsAnswered)
	}
	want := map[string]string{"s2": "enrolled_in", "s3": "due_at", "s4": "enrolled_in"}
	if len(r.Gaps) != len(want) {
		t.Fatalf("gaps = %v, want %v", r.Gaps, want)
	}
	for _, gap := range r.Gaps {
		if want[gap.StudentID] != gap.Missing {
			t.Errorf("%s missing %q, want %q", gap.StudentID, gap.Missing, want[gap.StudentID])
		}
	}
}

func TestStaleOfferingEdgeDoesNotCount(t *testing.T) {
	src, g, scope := sample()
	// s4's only edge points at a spring offering the source never enrolled them in.
	g.HasAssignment["alg-201-spring"] = []string{"ps-1"}
	g.DueAt["ps-1"] = day("2027-02-01")
	for _, gap := range PathCoverage(src, g, scope).Gaps {
		if gap.StudentID == "s4" && gap.Missing == "enrolled_in" {
			return
		}
	}
	t.Fatal("s4 should still be missing enrolled_in: the edge is not source-backed")
}

func TestNoDenominatorNoPercentage(t *testing.T) {
	_, g, scope := sample()
	scope.Tenant = "district-z"
	if _, ok := PathCoverage(nil, g, scope).Ratio(); ok {
		t.Fatal("ratio must not be reported without eligible source records")
	}
}

func TestOutsideTermIsNotEligible(t *testing.T) {
	src, g, scope := sample()
	scope.Cutoff = day("2027-01-15")
	if r := PathCoverage(src, g, scope); r.Eligible != 0 {
		t.Fatalf("eligible = %d after the term ended, want 0", r.Eligible)
	}
}
