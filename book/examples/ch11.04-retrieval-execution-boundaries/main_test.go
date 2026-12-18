package main

import (
	"errors"
	"testing"
)

func fixture() ([]Record, ReadGrant) {
	store := []Record{
		{"a1", "acct-a", "duplicate charge refund"},
		{"b1", "acct-b", "duplicate charge refund refund refund"},
		{"a2", "acct-a", "address change"},
	}
	return store, ReadGrant{Actor: "assistant", Account: "acct-a", Purpose: "explain charge"}
}

func TestUnauthorizedRecordsAreNeverScored(t *testing.T) {
	store, g := fixture()
	scored := map[string]bool{}
	spy := func(r Record, q string) int { scored[r.ID] = true; return TermOverlap(r, q) }
	got := Retrieve(store, g, "duplicate charge refund", 5, spy)
	if scored["b1"] {
		t.Fatal("record outside the read grant influenced ranking")
	}
	if len(got) != 2 || got[0].ID != "a1" {
		t.Fatalf("got %+v", got)
	}
}

func newExec() *Executor {
	policy := func(actor, action string) bool { return actor == "support-lead" && action == "refund" }
	return &Executor{Policy: policy, Payments: map[string]*Payment{"pay-17": {AmountCents: 4500, Version: 3}}}
}

var good = Effect{TaskID: "t-1", Action: "refund", PaymentID: "pay-17", AmountCents: 4500, Version: 3}

func TestReadAccessDoesNotAuthorizeRefund(t *testing.T) {
	x := newExec()
	// The assistant could read pay-17; that grants nothing at the executor.
	if err := x.Commit("assistant", good, Approval{By: "support-lead", Effect: good}); !errors.Is(err, ErrDenied) {
		t.Fatalf("want ErrDenied, got %v", err)
	}
}

func TestChangedAmountInvalidatesApproval(t *testing.T) {
	x := newExec()
	changed := good
	changed.AmountCents = 45000 // the injected "$450" from retrieved text
	if err := x.Commit("support-lead", changed, Approval{By: "support-lead", Effect: good}); !errors.Is(err, ErrNotApproved) {
		t.Fatalf("want ErrNotApproved, got %v", err)
	}
	if x.Refunds != 0 {
		t.Fatal("refund executed")
	}
}

func TestStaleVersionIsRejected(t *testing.T) {
	x := newExec()
	x.Payments["pay-17"].Version = 4 // a partial refund landed after the read
	if err := x.Commit("support-lead", good, Approval{By: "support-lead", Effect: good}); !errors.Is(err, ErrStale) {
		t.Fatalf("want ErrStale, got %v", err)
	}
}

func TestPolicyChangeBetweenReadAndCommit(t *testing.T) {
	x := newExec()
	x.Policy = func(string, string) bool { return false } // lead's refund right revoked
	if err := x.Commit("support-lead", good, Approval{By: "support-lead", Effect: good}); !errors.Is(err, ErrDenied) {
		t.Fatalf("want ErrDenied, got %v", err)
	}
}

func TestReplayCommitsOnce(t *testing.T) {
	x := newExec()
	a := Approval{By: "support-lead", Effect: good}
	if err := x.Commit("support-lead", good, a); err != nil {
		t.Fatal(err)
	}
	if err := x.Commit("support-lead", good, a); !errors.Is(err, ErrAlreadyDone) {
		t.Fatalf("want ErrAlreadyDone, got %v", err)
	}
	if x.Refunds != 1 {
		t.Fatalf("refunds = %d", x.Refunds)
	}
}
