package main

import "testing"

func TestRuleFieldsNeverCallModel(t *testing.T) {
	calls := 0
	model := func(d string) []Candidate { calls++; return fakeModel(d) }
	Run(sampleTicket, DefaultContract(), DefaultRoute(model), []string{"ticket_id", "opened_on"})
	if calls != 0 {
		t.Fatalf("model called %d times for rule-routed fields", calls)
	}
}

func TestRuleFieldsAccepted(t *testing.T) {
	res := Run(sampleTicket, DefaultContract(), DefaultRoute(fakeModel), []string{"ticket_id", "opened_on"})
	want := map[string]string{"ticket_id": "INC-20431", "opened_on": "2026-11-02"}
	for _, r := range res {
		if r.Decision != Accept || r.Candidate.Value != want[r.Candidate.Field] {
			t.Errorf("%s: got %s %q (%s)", r.Candidate.Field, r.Decision, r.Candidate.Value, r.Reason)
		}
	}
}

func TestModelCauseSupportedGoesToReviewInventedRejected(t *testing.T) {
	res := Run(sampleTicket, DefaultContract(), DefaultRoute(fakeModel), []string{"cause"})
	if len(res) != 2 {
		t.Fatalf("want 2 cause candidates, got %d", len(res))
	}
	if res[0].Decision != Review {
		t.Errorf("supported model cause: want review, got %s (%s)", res[0].Decision, res[0].Reason)
	}
	if res[1].Decision != Reject || res[1].Reason != "span not found in source" {
		t.Errorf("invented model cause: want reject for missing span, got %s (%s)", res[1].Decision, res[1].Reason)
	}
}

func TestContractDoesNotTrustRules(t *testing.T) {
	k := DefaultContract()
	bad := Candidate{Field: "ticket_id", Value: "INC-99999", Span: "INC-99999", Method: Rule, MethodVersion: "ticket-re/1"}
	if d, why := k.Validate(sampleTicket, bad); d != Reject {
		t.Fatalf("rule candidate with unsupported span: want reject, got %s (%s)", d, why)
	}
}

func TestMissingFormatAbstainsInsteadOfGuessing(t *testing.T) {
	res := Run("INC-20431 opened last Tuesday.", DefaultContract(), DefaultRoute(fakeModel), []string{"opened_on"})
	if res[0].Decision != Review || res[0].Reason != "extractor abstained" {
		t.Fatalf("want abstention routed to review, got %s (%s)", res[0].Decision, res[0].Reason)
	}
}

func TestUnknownFieldAndMissingVersionRejected(t *testing.T) {
	k := DefaultContract()
	for _, c := range []Candidate{
		{Field: "owner_team", Value: "payments", Span: "payments", Method: Model, MethodVersion: "fake-llm/2026-11"},
		{Field: "ticket_id", Value: "INC-20431", Span: "INC-20431", Method: Rule},
	} {
		if d, why := k.Validate(sampleTicket, c); d != Reject {
			t.Errorf("%+v: want reject, got %s (%s)", c, d, why)
		}
	}
}
