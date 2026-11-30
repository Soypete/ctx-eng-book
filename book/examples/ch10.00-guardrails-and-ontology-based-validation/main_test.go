package main

import "testing"

func TestEveryFailureHasANamedOutcomeAndNoEffect(t *testing.T) {
	tests := []struct {
		name string
		p    Proposal
		want Outcome
	}{
		{"malformed amount", Proposal{"R-100", "meals", 0}, Reject},
		{"category outside the vocabulary", Proposal{"R-100", "spa", 4200}, Reject},
		{"unknown entity asks, not guesses", Proposal{"R-999", "meals", 4200}, Clarify},
		{"over the category limit", Proposal{"R-200", "meals", 20000}, Reject},
		{"needs approval that does not exist", Proposal{"R-100", "travel", 90000}, Review},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newDemoHost()
			d := h.Run("manager-3", tc.p, "k")
			if d.Outcome != tc.want {
				t.Fatalf("got %s (%s), want %s", d.Outcome, d.Reason, tc.want)
			}
			if len(h.Ledger) != 0 {
				t.Fatalf("a non-allow decision committed a payment")
			}
		})
	}
}

func TestUnauthorizedPrincipalIsRejected(t *testing.T) {
	h := newDemoHost()
	if d := h.Run("emp-7", Proposal{"R-200", "meals", 4200}, "k"); d.Outcome != Reject {
		t.Fatalf("got %s, want reject", d.Outcome)
	}
}

func TestStalePolicyIsRejected(t *testing.T) {
	h := newDemoHost()
	h.CurrentPolicy = func() string { return "travel-2027-02" }
	if d := h.Run("manager-3", Proposal{"R-200", "meals", 4200}, "k"); d.Outcome != Reject {
		t.Fatalf("got %s, want reject", d.Outcome)
	}
}

// The proposal was valid when checked; permission was revoked before commit.
// The execution boundary must catch it, because the output check already passed.
func TestCommitReauthorizesAfterRevocation(t *testing.T) {
	h := newDemoHost()
	p := Proposal{"R-200", "meals", 4200}
	if d := h.Propose("manager-3", p); d.Outcome != Allow {
		t.Fatalf("setup: proposal should pass, got %s", d.Outcome)
	}
	h.MayPay = func(string, string) bool { return false } // revoked
	if d := h.Commit("manager-3", p, "k"); d.Outcome != Reject || d.Boundary != "execution" {
		t.Fatalf("got %s at %s, want reject at execution", d.Outcome, d.Boundary)
	}
	if len(h.Ledger) != 0 {
		t.Fatal("revoked principal was paid")
	}
}

func TestPostconditionCatchesMismatchedCommit(t *testing.T) {
	h := newDemoHost()
	h.Pay = func(key string, cents int) error { h.Ledger[key] = cents * 10; return nil }
	d := h.Run("manager-3", Proposal{"R-200", "meals", 4200}, "k")
	if d.Outcome != Review || d.Boundary != "postcondition" {
		t.Fatalf("got %s at %s, want review at postcondition", d.Outcome, d.Boundary)
	}
}

func TestRetryWithSameKeyPaysOnce(t *testing.T) {
	h := newDemoHost()
	calls := 0
	h.Pay = func(key string, cents int) error { calls++; h.Ledger[key] = cents; return nil }
	p := Proposal{"R-200", "meals", 4200}
	h.Run("manager-3", p, "k")
	h.Run("manager-3", p, "k")
	if calls != 1 {
		t.Fatalf("pay called %d times, want 1", calls)
	}
}

func TestEveryDecisionIsAudited(t *testing.T) {
	h := newDemoHost()
	h.Run("manager-3", Proposal{"R-999", "meals", 4200}, "k")
	h.Run("manager-3", Proposal{"R-200", "meals", 4200}, "k2")
	if len(h.Audit) != 3 { // clarify; allow at output; allow at postcondition
		t.Fatalf("audit has %d entries, want 3: %+v", len(h.Audit), h.Audit)
	}
}
