package main

import "testing"

var acme = Principal{Tenant: "acme", User: "u-17", Purpose: "support"}

// Other tenants' documents win the top-k slots, so post-filtering turns a
// permitted, relevant document into an apparently empty result.
func TestPostFilterLosesPermittedDocs(t *testing.T) {
	raw, err := newIndex("search", false).Search(acme, "refund", 3)
	if err != nil {
		t.Fatal(err)
	}
	if got := PostFilter(raw, acme); len(got) != 0 {
		t.Fatalf("expected crowd-out to leave nothing, got %v", got)
	}
}

func TestScopedCandidateGenerationFindsPermittedDoc(t *testing.T) {
	s := Hydrate(acme, newIndex("search", true), "refund", 3)
	if s.Outcome != Satisfied || len(s.Docs) != 1 || s.Docs[0].ID != "a1" {
		t.Fatalf("got %+v", s)
	}
	for _, d := range s.Docs {
		if d.Tenant != acme.Tenant {
			t.Fatalf("unauthorized doc reached context: %+v", d)
		}
	}
}

func TestStoreWithoutEnforcementIsIneligible(t *testing.T) {
	s := Hydrate(acme, newIndex("search", false), "refund", 3)
	if s.Outcome != Unsupported || s.Docs != nil {
		t.Fatalf("unsupported enforcement must not contribute context: %+v", s)
	}
}

func TestDeniedIsNotEmpty(t *testing.T) {
	ix := newIndex("search", true)
	wrongPurpose := acme
	wrongPurpose.Purpose = "marketing"
	if got := Hydrate(wrongPurpose, ix, "refund", 3).Outcome; got != Denied {
		t.Fatalf("wrong purpose: got %s, want denied", got)
	}
	if got := Hydrate(acme, ix, "chargeback", 3).Outcome; got != Empty {
		t.Fatalf("no match: got %s, want empty", got)
	}
}

func TestCacheKeyIsScoped(t *testing.T) {
	other := Principal{Tenant: "globex", User: "u-17", Purpose: "support"}
	if CacheKey(acme, "search", "refund", 1) == CacheKey(other, "search", "refund", 1) {
		t.Fatal("different tenants share a cache entry")
	}
	if CacheKey(acme, "search", "refund", 1) == CacheKey(acme, "search", "refund", 2) {
		t.Fatal("policy-version change reuses a cache entry")
	}
}
