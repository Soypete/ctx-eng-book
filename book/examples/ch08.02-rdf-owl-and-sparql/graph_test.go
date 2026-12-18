package main

import "testing"

// Entailment infers a type for an untyped subject instead of rejecting it.
func TestDomainInfersInsteadOfRejecting(t *testing.T) {
	g := Graph{{"ex:vendor-99", "ex:supplies", "ex:product-17"}}
	got := Entail(g, schema)
	if !got.Has(Triple{"ex:vendor-99", RDFType, "ex:Vendor"}) {
		t.Fatal("expected rdfs:domain to infer ex:vendor-99 a ex:Vendor")
	}
}

// The asserted graph fails the shape: the typo is not a known Product.
func TestShapeRejectsTypoOnAssertedGraph(t *testing.T) {
	report := Validate(incoming, activeVendor)
	if len(report) != 1 || report[0].Path != "ex:supplies" {
		t.Fatalf("want one ex:supplies violation, got %v", report)
	}
}

// Validating after rdfs:range entailment hides the same typo: the reasoner
// has already concluded the typo is a Product. The entailment regime is part
// of what "valid" means.
func TestRangeEntailmentHidesTypo(t *testing.T) {
	entailed := Entail(incoming, schema)
	if !entailed.Has(Triple{"ex:prodcut-17", RDFType, "ex:Product"}) {
		t.Fatal("expected rdfs:range to type the typo as ex:Product")
	}
	if report := Validate(entailed, activeVendor); len(report) != 0 {
		t.Fatalf("want an empty report on the entailed graph, got %v", report)
	}
}

// Missing required values fail closed at the boundary.
func TestShapeRequiresTenantAndProduct(t *testing.T) {
	g := Graph{{"ex:vendor-7", RDFType, "ex:ActiveVendor"}}
	if report := Validate(g, activeVendor); len(report) != 2 {
		t.Fatalf("want tenant and supplies violations, got %v", report)
	}
}

// The query is bounded and ordered, and the typo'd edge never joins to a
// category, so the vendor does not appear.
func TestQueryIsBoundedAndOrdered(t *testing.T) {
	g := Graph{
		{"ex:vendor-2", RDFType, "ex:Vendor"},
		{"ex:vendor-1", RDFType, "ex:Vendor"},
		{"ex:vendor-2", "ex:supplies", "ex:p-a"},
		{"ex:vendor-1", "ex:supplies", "ex:p-b"},
		{"ex:vendor-1", "ex:supplies", "ex:p-a"},
		{"ex:p-a", "ex:category", "ex:electronics"},
		{"ex:p-b", "ex:category", "ex:electronics"},
	}
	rows := VendorsInCategory(g, "ex:electronics", 2)
	want := []Row{{"ex:vendor-1", "ex:p-a"}, {"ex:vendor-1", "ex:p-b"}}
	if len(rows) != 2 || rows[0] != want[0] || rows[1] != want[1] {
		t.Fatalf("got %v, want %v", rows, want)
	}
	if rows := VendorsInCategory(Entail(incoming, schema), "ex:electronics", 100); len(rows) != 0 {
		t.Fatalf("typo'd edge should not match the category pattern, got %v", rows)
	}
}
