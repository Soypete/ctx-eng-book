package main

import (
	"slices"
	"testing"
	"time"
)

var now = time.Date(2027, 2, 3, 12, 0, 0, 0, time.UTC)

func retrieve(t *testing.T, s *Store, session Session, purpose string, args ToolArgs) ([]string, Decision) {
	t.Helper()
	env := NewEnvelope(session, Task{Actor: "agent:support", Purpose: purpose}, args, "req-test")
	facts, d := s.Retrieve(env, now)
	var ids []string
	for _, f := range facts {
		ids = append(ids, f.ID)
	}
	return ids, d
}

func TestModelSuppliedUserIDIsIgnored(t *testing.T) {
	ids, _ := retrieve(t, demoStore(), Session{"user:184", "acme"}, "resolve_support_case",
		ToolArgs{UserID: "user:207", ResourceType: "shipping_address"})
	if !slices.Equal(ids, []string{"f2"}) {
		t.Fatalf("got %v, want only the session user's current fact f2", ids)
	}
}

func TestCrossTenantSameUserIDIsDenied(t *testing.T) {
	_, d := retrieve(t, demoStore(), Session{"user:184", "acme"}, "resolve_support_case",
		ToolArgs{ResourceType: "shipping_address"})
	if d.Denied["f4"] != "other tenant" {
		t.Fatalf("globex record for the same user ID: got %q", d.Denied["f4"])
	}
}

func TestPurposeMismatchBlocksInferredFact(t *testing.T) {
	_, d := retrieve(t, demoStore(), Session{"user:184", "acme"}, "resolve_support_case",
		ToolArgs{ResourceType: "shipping_address"})
	if d.Denied["f5"] != "purpose not permitted" {
		t.Fatalf("marketing-only inference reached support context: %q", d.Denied["f5"])
	}
}

func TestSupersededFactIsNotReturned(t *testing.T) {
	_, d := retrieve(t, demoStore(), Session{"user:184", "acme"}, "resolve_support_case",
		ToolArgs{ResourceType: "shipping_address"})
	if d.Denied["f1"] != "superseded by f2" {
		t.Fatalf("old address: got %q", d.Denied["f1"])
	}
}

func TestWithdrawnConsentDeniesOnNextRetrieval(t *testing.T) {
	s := demoStore()
	session := Session{"user:184", "acme"}
	args := ToolArgs{ResourceType: "shipping_address"}
	if ids, _ := retrieve(t, s, session, "resolve_support_case", args); len(ids) != 1 {
		t.Fatalf("before withdrawal: got %v", ids)
	}
	s.Revoked["user:184/resolve_support_case"] = true
	ids, d := retrieve(t, s, session, "resolve_support_case", args)
	if len(ids) != 0 || d.Denied["f2"] != "consent withdrawn" {
		t.Fatalf("after withdrawal: got %v, reason %q", ids, d.Denied["f2"])
	}
}

func TestExpiredFactIsDenied(t *testing.T) {
	s := demoStore()
	s.Facts[1].ExpiresAt = now
	_, d := retrieve(t, s, Session{"user:184", "acme"}, "resolve_support_case",
		ToolArgs{ResourceType: "shipping_address"})
	if d.Denied["f2"] != "expired" {
		t.Fatalf("got %q", d.Denied["f2"])
	}
}

func TestDecisionRecordsPurposeAndPolicy(t *testing.T) {
	_, d := retrieve(t, demoStore(), Session{"user:184", "acme"}, "resolve_support_case",
		ToolArgs{ResourceType: "shipping_address"})
	if d.Principal != "user:184" || d.Purpose != "resolve_support_case" ||
		d.PolicyVersion != PolicyVersion || !slices.Equal(d.Returned, []string{"f2"}) {
		t.Fatalf("decision record incomplete: %+v", d)
	}
}
