package main

import "testing"

func contractFor(t *testing.T, typ string) Contract {
	t.Helper()
	for _, c := range contracts {
		if c.Type == typ {
			return c
		}
	}
	t.Fatalf("no contract %q", typ)
	return Contract{}
}

func TestRoutesByAssertionType(t *testing.T) {
	want := map[string]Route{
		"invoice_number":     Parser, // structured field: parse it, don't prompt for it
		"due_date":           Rules,  // stable pattern, even though consequence is high
		"party_role":         Model,  // repeated labeling task with an evaluated model
		"renewal_terms":      LLM,    // ambiguous language, low consequence, evaluated LLM
		"penalty_obligation": Human,  // consequence exceeds automated confidence
	}
	for typ, route := range want {
		if got := Choose(contractFor(t, typ)).Route; got != route {
			t.Errorf("%s: got %s, want %s", typ, got, route)
		}
	}
}

func TestUnevaluatedRouteFallsBackToHuman(t *testing.T) {
	c := Contract{Type: "clause_summary", Consequence: Display, AutoCeiling: Automated}
	if d := Choose(c); d.Route != Human {
		t.Fatalf("unstructured text without an evaluated route went to %s", d.Route)
	}
}

func TestSharedValidationRejectsUngroundedLLMOutput(t *testing.T) {
	c := contractFor(t, "renewal_terms")
	a := fakeExtract(c, Choose(c))
	out := Validate(source, c, a)
	if out.Promoted {
		t.Fatal("paraphrased span was promoted")
	}
	if len(out.Problems) != 1 || out.Problems[0] != "span not found in source" {
		t.Fatalf("problems = %v", out.Problems)
	}
}

func TestSharedValidationRejectsUnknownLabel(t *testing.T) {
	c := contractFor(t, "party_role")
	a := fakeExtract(c, Choose(c))
	a.Value = "vendor"
	if Validate(source, c, a).Promoted {
		t.Fatal("label outside the contract was promoted")
	}
}

func TestRouteDecisionIsRecorded(t *testing.T) {
	c := contractFor(t, "due_date")
	a := fakeExtract(c, Choose(c))
	if a.Route != Rules || a.Reason == "" || a.ExtractorVersion == "" || a.PolicyVersion != policyVersion {
		t.Fatalf("route record incomplete: %+v", a)
	}
	a.PolicyVersion = ""
	if Validate(source, c, a).Promoted {
		t.Fatal("assertion without a policy version was promoted")
	}
}

func TestDisagreementEscalatesInsteadOfAveraging(t *testing.T) {
	rules := Assertion{Type: "due_date", Value: "2027-04-15", Route: Rules}
	llm := Assertion{Type: "due_date", Value: "2027-04-05", Route: LLM}
	got, ok := Reconcile(rules, llm)
	if ok || got.Route != Human {
		t.Fatalf("disagreement resolved automatically: %+v", got)
	}
}

func TestAgreementStillNeedsValidation(t *testing.T) {
	c := contractFor(t, "renewal_terms")
	a := fakeExtract(c, Choose(c))
	b := a // a second method sharing the same upstream error
	agreed, ok := Reconcile(a, b)
	if !ok {
		t.Fatal("identical outputs should agree")
	}
	if Validate(source, c, agreed).Promoted {
		t.Fatal("agreement skipped grounding check")
	}
}
