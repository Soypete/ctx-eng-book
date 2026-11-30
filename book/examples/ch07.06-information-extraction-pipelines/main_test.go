package main

import (
	"strings"
	"testing"
)

var testDocs = map[string]string{
	"doc-481": "Board notes. Dana said Acme may acquire Beta after regulatory approval.",
	"doc-502": "Press release. Acme completed its acquisition of Gamma on 3 March.",
	"tkt-9":   "The customer claims the package never arrived.",
}

func span(doc, passage string) [2]int { return locate(testDocs[doc], passage) }

func resolved(text, id string) Mention { return Mention{Text: text, EntityID: id} }

func hasReason(d Decision, want string) bool {
	for _, r := range d.Reasons {
		if strings.Contains(r, want) {
			return true
		}
	}
	return false
}

// A bare triple turns a reported possibility into a completed fact.
func TestTripleFromHedgedSentenceIsQuarantined(t *testing.T) {
	ev := "Dana said Acme may acquire Beta after regulatory approval."
	r := Record{Subject: resolved("Acme", "org-acme"), Object: resolved("Beta", "org-beta"),
		Modality: "asserted", SourceDoc: "doc-481", Span: span("doc-481", ev), Evidence: ev}
	d := Validate(r, testDocs)
	if d.Promote || !hasReason(d, "hedged evidence") {
		t.Fatalf("want quarantine for hedged evidence, got %+v", d)
	}
}

// The richer record is honest, but it stays Dana's claim, not a company fact.
func TestAttributedPossibilityStaysAClaim(t *testing.T) {
	ev := "Dana said Acme may acquire Beta after regulatory approval."
	r := Record{Subject: resolved("Acme", "org-acme"), Object: resolved("Beta", "org-beta"),
		Modality: "possible", Condition: "regulatory approval", AttributedTo: "Dana",
		SourceDoc: "doc-481", Span: span("doc-481", ev), Evidence: ev}
	d := Validate(r, testDocs)
	if d.Promote || !hasReason(d, "attributed claim") {
		t.Fatalf("want attributed claim kept out of promotion, got %+v", d)
	}
	if hasReason(d, "hedged evidence") {
		t.Fatalf("possible modality should match hedged evidence, got %+v", d)
	}
}

// Text the source does not contain is generation, not extraction.
func TestEvidenceAbsentFromSourceIsRejected(t *testing.T) {
	r := Record{Subject: resolved("Acme", "org-acme"), Object: resolved("Beta", "org-beta"),
		Modality: "asserted", SourceDoc: "doc-481", Span: [2]int{13, 32},
		Evidence: "Acme acquired Beta."}
	d := Validate(r, testDocs)
	if d.Promote || !hasReason(d, "generated, not extracted") {
		t.Fatalf("want generated evidence rejected, got %+v", d)
	}
}

// A customer's claim is not a delivery fact.
func TestCustomerClaimIsNotPromoted(t *testing.T) {
	ev := "The customer claims the package never arrived."
	r := Record{Subject: resolved("package", "pkg-77"), Object: resolved("customer", "cust-12"),
		Modality: "negated", AttributedTo: "customer",
		SourceDoc: "tkt-9", Span: span("tkt-9", ev), Evidence: ev}
	if d := Validate(r, testDocs); d.Promote {
		t.Fatalf("customer claim promoted: %+v", d)
	}
}

// Detecting a mention is not resolving an identity.
func TestUnresolvedEntityIsQuarantined(t *testing.T) {
	ev := "Acme completed its acquisition of Gamma on 3 March."
	r := Record{Subject: resolved("Acme", "org-acme"), Object: Mention{Text: "Gamma"},
		Modality: "asserted", SourceDoc: "doc-502", Span: span("doc-502", ev), Evidence: ev}
	d := Validate(r, testDocs)
	if d.Promote || !hasReason(d, "unresolved entity") {
		t.Fatalf("want unresolved entity quarantined, got %+v", d)
	}
}

func TestMissingSourceIsQuarantined(t *testing.T) {
	r := Record{Subject: resolved("Acme", "org-acme"), Object: resolved("Gamma", "org-gamma"),
		Modality: "asserted", SourceDoc: "deleted-doc", Span: [2]int{0, 4}, Evidence: "Acme"}
	if d := Validate(r, testDocs); d.Promote || !hasReason(d, "not retained") {
		t.Fatalf("want missing source quarantined, got %+v", d)
	}
}

// Only a plain, sourced, resolved assertion is promoted.
func TestPlainSourcedAssertionIsPromoted(t *testing.T) {
	ev := "Acme completed its acquisition of Gamma on 3 March."
	r := Record{Subject: resolved("Acme", "org-acme"), Object: resolved("Gamma", "org-gamma"),
		Modality: "asserted", SourceDoc: "doc-502", Span: span("doc-502", ev), Evidence: ev}
	if d := Validate(r, testDocs); !d.Promote {
		t.Fatalf("want promotion, got %+v", d)
	}
}
