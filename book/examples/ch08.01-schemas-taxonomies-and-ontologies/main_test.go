package main

import (
	"errors"
	"testing"
)

var acme = "vendor:acme-industrial"

func fixture() ([]Edge, []Agreement) {
	edges := []Edge{{acme, "supplies", "product:bolt-17"}}
	agreements := []Agreement{{
		ID: "supply-agreement:981", Supplier: acme, Product: "product:bolt-17",
		Region: "region:east", EffectiveFrom: day("2026-01-01"), EffectiveTo: day("2026-07-01"),
		Source: "contract:44",
	}}
	return edges, agreements
}

// The flat edge says yes to an order the agreement does not cover.
func TestFlatEdgeOverclaims(t *testing.T) {
	edges, agreements := fixture()
	if !FlatSupplies(edges, acme, "product:bolt-17") {
		t.Fatal("flat edge should report a relationship")
	}
	if _, err := CanSupply(agreements, acme, "product:bolt-17", "region:west", day("2026-03-01")); err == nil {
		t.Fatal("wrong region must not be authorized")
	}
	if _, err := CanSupply(agreements, acme, "product:bolt-17", "region:east", day("2026-12-28")); err == nil {
		t.Fatal("expired agreement must not be authorized")
	}
}

// When the agreement does cover the order, the answer carries its source.
func TestAgreementCarriesSource(t *testing.T) {
	_, agreements := fixture()
	a, err := CanSupply(agreements, acme, "product:bolt-17", "region:east", day("2026-03-01"))
	if err != nil {
		t.Fatalf("active agreement rejected: %v", err)
	}
	if a.Source != "contract:44" {
		t.Fatalf("source = %q, want contract:44", a.Source)
	}
}

func TestAmbiguousNameIsNotIdentity(t *testing.T) {
	names := map[string][]string{"Acme": {acme, "vendor:acme-foods"}}
	if _, err := ResolveVendor(names, "Acme"); !errors.Is(err, ErrAmbiguousName) {
		t.Fatalf("err = %v, want ErrAmbiguousName", err)
	}
	names["Acme Industrial"] = []string{acme}
	if id, err := ResolveVendor(names, "Acme Industrial"); err != nil || id != acme {
		t.Fatalf("got %q, %v", id, err)
	}
}

// A record missing a decision-relevant field is rejected, not used.
func TestInvalidAgreementNeverAuthorizes(t *testing.T) {
	_, agreements := fixture()
	agreements[0].Source = ""
	agreements[0].EffectiveTo = day("2027-01-01")
	if err := Validate(agreements[0]); err == nil {
		t.Fatal("missing source should fail validation")
	}
	if _, err := CanSupply(agreements, acme, "product:bolt-17", "region:east", day("2026-03-01")); err == nil {
		t.Fatal("invalid agreement must not authorize")
	}
}
