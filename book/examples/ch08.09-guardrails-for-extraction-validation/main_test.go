package main

import "testing"

func lastGate(r Record) GateResult { return r.Gates[len(r.Gates)-1] }

func TestValidationGates(t *testing.T) {
	c := Demo()
	c.Sources["tkt-4"] = Source{"tkt-4", "t1", "support_ticket", "Dana renews with Globex."}

	cases := []struct {
		name     string
		p        Proposal
		want     Decision
		wantGate string
	}{
		{"affirmative supported claim is accepted",
			Proposal{"Acme", "renews_with", "Globex", "t1", "tkt-1", "Acme renews with Globex", 0.81, "llm-v3"},
			Accept, "promotion"},
		{"well-shaped negated claim is rejected despite high confidence",
			Proposal{"Acme", "renews_with", "Globex", "t1", "tkt-2", "Acme is not renewing with Globex", 0.97, "llm-v3"},
			Reject, "source"},
		{"span the source never contained is rejected",
			Proposal{"Acme", "renews_with", "Globex", "t1", "tkt-1", "Acme renews with Globex forever", 0.90, "llm-v3"},
			Reject, "source"},
		{"unknown predicate is rejected structurally",
			Proposal{"Acme", "acquired", "Globex", "t1", "tkt-1", "Acme renews with Globex", 0.90, "llm-v3"},
			Reject, "structural"},
		{"wrong endpoint type is rejected semantically",
			Proposal{"Dana", "renews_with", "Globex", "t1", "tkt-4", "Dana renews with Globex", 0.90, "llm-v3"},
			Reject, "semantic"},
		{"non-authoritative source cannot grant access",
			Proposal{"Dana", "has_admin_access", "Billing", "t1", "tkt-3", "Dana asked for admin access to Billing", 0.99, "llm-v3"},
			Reject, "authority"},
		{"authoritative high-consequence claim still goes to review",
			Proposal{"Dana", "has_admin_access", "Billing", "t1", "log-1", "Dana admin access to Billing", 0.62, "rule-v1"},
			Review, "promotion"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := Validate(c, tc.p)
			if r.Final != tc.want || lastGate(r).Gate != tc.wantGate {
				t.Fatalf("got %s at %s (%s), want %s at %s", r.Final, lastGate(r).Gate, lastGate(r).Reason, tc.want, tc.wantGate)
			}
		})
	}
}

func TestCrossTenantIdentityRejected(t *testing.T) {
	c := Demo()
	c.Sources["tkt-5"] = Source{"tkt-5", "t1", "support_ticket", "Acme renews with Initech."}
	r := Validate(c, Proposal{"Acme", "renews_with", "Initech", "t1", "tkt-5", "Acme renews with Initech", 0.95, "llm-v3"})
	if r.Final != Reject || lastGate(r).Gate != "identity" {
		t.Fatalf("got %s at %s, want reject at identity", r.Final, lastGate(r).Gate)
	}
}

func TestAmbiguousIdentityGoesToReview(t *testing.T) {
	c := Demo()
	c.Entities["Acme"] = append(c.Entities["Acme"], Entity{"org:acme-labs", "company", "t1"})
	r := Validate(c, Proposal{"Acme", "renews_with", "Globex", "t1", "tkt-1", "Acme renews with Globex", 0.99, "llm-v3"})
	if r.Final != Review {
		t.Fatalf("got %s, want review", r.Final)
	}
}

func TestConfidenceNeverChangesTheDecision(t *testing.T) {
	for _, conf := range []float64{0.01, 0.5, 1.0} {
		p := Proposal{"Acme", "renews_with", "Globex", "t1", "tkt-2", "Acme is not renewing with Globex", conf, "llm-v3"}
		if r := Validate(Demo(), p); r.Final != Reject {
			t.Fatalf("confidence %.2f changed decision to %s", conf, r.Final)
		}
	}
}

func TestRecordKeepsEveryGateRun(t *testing.T) {
	r := Validate(Demo(), Proposal{"Dana", "has_admin_access", "Billing", "t1", "log-1", "Dana admin access to Billing", 0.62, "rule-v1"})
	if len(r.Gates) != len(gates) {
		t.Fatalf("record has %d gate results, want %d", len(r.Gates), len(gates))
	}
	if r.Proposal.ExtractorVersion != "rule-v1" || r.Proposal.Span == "" {
		t.Fatal("record lost provenance")
	}
}
