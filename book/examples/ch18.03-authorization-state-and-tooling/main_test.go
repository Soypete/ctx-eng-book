package main

import "testing"

var held = Grants{"shift-lead": 5000}

func newLedger() *Ledger { return &Ledger{byKey: map[string]Effect{}} }

func TestResume(t *testing.T) {
	tests := []struct {
		name                  string
		chatCents, recordCent int
		decision              string
	}{
		// The shortcut is right when nothing changed, which is why it survives demos.
		{"nothing changed", 4000, 4000, "refunded $40"},
		{"grant revoked", 4000, 0, "stop: approver's grant is gone"},
		// A bad proposal must neither go out nor block the approved refund.
		{"model says $400", 40000, 4000, "refunded $40"},
		{"already sent", 8000, 4000, "already sent: receipt recorded"},
		{"old worker wakes", 4000, 0, "stop: another worker owns this run"},
	}
	if len(tests) != len(scenarios()) {
		t.Fatalf("%d scenarios, %d tests", len(scenarios()), len(tests))
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := scenarios()[i]
			c, r := run(s)
			if s.Name != tt.name || c.Cents != tt.chatCents || r.Cents != tt.recordCent || r.Decision != tt.decision {
				t.Errorf("%s: chat %d, record %d %q; want %d, %d %q",
					s.Name, c.Cents, r.Cents, r.Decision, tt.chatCents, tt.recordCent, tt.decision)
			}
		})
	}
}

func TestGrantLimitIsCheckedNow(t *testing.T) {
	db, l := newStore(NotSent, 1), newLedger()
	if resumeFromRecord(db, runID, 1, Grants{"shift-lead": 2500}, l); l.totalCents() != 0 {
		t.Error("refund exceeded the approver's current limit")
	}
}

// Two workers read the same row before either writes. Checking the loaded copy
// would let both through; the conditional save lets only one.
func TestOnlyOneWorkerCanMarkSent(t *testing.T) {
	db := newStore(NotSent, 1)
	a, b := db.load(runID), db.load(runID)
	if a.Status != NotSent || b.Status != NotSent {
		t.Fatal("both workers should have loaded an unsent refund")
	}
	if !db.markSent(runID, a.Lease) {
		t.Error("first save should succeed")
	}
	if db.markSent(runID, b.Lease) {
		t.Error("second save should fail")
	}
}

// The lease moves after the worker loaded the record but before it saved.
func TestLostLeaseFailsTheSave(t *testing.T) {
	db := newStore(NotSent, 1)
	old := db.load(runID)
	row := db.rows[runID]
	row.Lease++
	db.rows[runID] = row
	if db.markSent(runID, old.Lease) || db.load(runID).Status != NotSent {
		t.Error("a worker without the lease changed the record")
	}
}

// "Sent" must be in the store, not just in memory, when the provider is called.
func TestSentIsSavedBeforeACrash(t *testing.T) {
	db, l := newStore(NotSent, 1), newLedger()
	db.markSent(runID, 1) // then the worker dies before calling the provider
	got := resumeFromRecord(db, runID, 1, held, l)
	if got != "stop: outcome unknown, needs a person" || l.totalCents() != 0 || db.load(runID).Status != Sent {
		t.Errorf("got %q, refunded %d, status %s", got, l.totalCents(), db.load(runID).Status)
	}
}

func TestSecondResumeDoesNothing(t *testing.T) {
	db, l := newStore(NotSent, 1), newLedger()
	resumeFromRecord(db, runID, 1, held, l)
	if got := resumeFromRecord(db, runID, 1, held, l); got != "already done: rcpt-"+refundKey || l.totalCents() != 4000 {
		t.Errorf("got %q, refunded %d", got, l.totalCents())
	}
}
