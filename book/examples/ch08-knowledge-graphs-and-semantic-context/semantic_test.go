package main

import "testing"

func TestAbsenceWithoutCoverageIsUnknown(t *testing.T) {
	a := demoStore().Ask("vendor:copperleaf", "has_signed_dpa", day("2026-12-01"))
	if a.Status != Unknown {
		t.Fatalf("uncovered vendor: got %s, want unknown", a.Status)
	}
}

func TestAbsenceWithCoverageIsNo(t *testing.T) {
	s := demoStore()
	s.Covered["vendor:copperleaf"] = map[string]bool{"has_signed_dpa": true}
	a := s.Ask("vendor:copperleaf", "has_signed_dpa", day("2026-12-01"))
	if a.Status != No || len(a.Evidence) != 0 {
		t.Fatalf("covered vendor with no assertion: got %s %v, want no", a.Status, a.Evidence)
	}
}

func TestExpiredAssertionIsNoWithEvidence(t *testing.T) {
	a := demoStore().Ask("vendor:harbor", "has_signed_dpa", day("2026-12-01"))
	if a.Status != No || len(a.Evidence) != 1 {
		t.Fatalf("expired DPA: got %s with %d evidence, want no with 1", a.Status, len(a.Evidence))
	}
}

func TestSameAssertionWasYesWhileInForce(t *testing.T) {
	a := demoStore().Ask("vendor:harbor", "has_signed_dpa", day("2025-06-01"))
	if a.Status != Yes {
		t.Fatalf("harbor in 2025: got %s, want yes", a.Status)
	}
}

func TestYesCarriesSource(t *testing.T) {
	a := demoStore().Ask("vendor:ridgeline", "has_signed_dpa", day("2026-12-01"))
	if a.Status != Yes || len(a.Evidence) != 1 || a.Evidence[0].Source == "" {
		t.Fatalf("ridgeline: got %+v, want yes with a source", a)
	}
}

func TestFutureAssertionDoesNotApplyYet(t *testing.T) {
	a := demoStore().Ask("vendor:ridgeline", "has_signed_dpa", day("2026-01-15"))
	if a.Status != No {
		t.Fatalf("before ValidFrom: got %s, want no", a.Status)
	}
}
