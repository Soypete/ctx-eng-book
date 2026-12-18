package main

import (
	"errors"
	"reflect"
	"testing"
)

var refund = Event{ID: "evt-1", Conversation: "conv-42", Seq: 1, Body: "Where is my refund?"}

// Crash at every boundary, redeliver to a fresh worker, and count emails.
func TestCrashAtEachBoundarySendsExactlyOneEmail(t *testing.T) {
	for _, crash := range []CrashPoint{CrashBeforeDispatch, CrashAfterDispatch, CrashAfterCommit} {
		store, mailer := NewStore(), NewMailer()
		first := &Worker{Store: store, Mailer: mailer, CrashAt: crash}
		if err := first.Handle(refund); !errors.Is(err, ErrCrash) {
			t.Fatalf("crash %d: want ErrCrash, got %v", crash, err)
		}
		fresh := &Worker{Store: store, Mailer: mailer}
		if err := fresh.Handle(refund); err != nil {
			t.Fatalf("crash %d: recovery failed: %v", crash, err)
		}
		if mailer.Sends != 1 {
			t.Errorf("crash %d: want 1 email, got %d", crash, mailer.Sends)
		}
		if got := store.checkpoints[refund.ID].Step; got != StepDone {
			t.Errorf("crash %d: want done, got %s", crash, got)
		}
	}
}

// The ambiguous step is resolved by asking the provider, not by assuming failure.
func TestDispatchedWithoutAcceptanceSendsOnce(t *testing.T) {
	store, mailer := NewStore(), NewMailer()
	w := &Worker{Store: store, Mailer: mailer, CrashAt: CrashBeforeDispatch}
	_ = w.Handle(refund)
	// Simulate a crash after marking dispatched but before the provider saw it.
	cp := store.checkpoints[refund.ID]
	cp.Step = StepDispatched
	store.save(cp)

	fresh := &Worker{Store: store, Mailer: mailer}
	if err := fresh.Handle(refund); err != nil {
		t.Fatal(err)
	}
	if mailer.Sends != 1 || !mailer.Accepted(cp.IdempotencyKey) {
		t.Fatalf("want one send under the original key, got %d", mailer.Sends)
	}
}

func TestDuplicateDeliveryIsANoOp(t *testing.T) {
	store, mailer := NewStore(), NewMailer()
	w := &Worker{Store: store, Mailer: mailer}
	for i := 0; i < 3; i++ {
		if err := w.Handle(refund); err != nil {
			t.Fatal(err)
		}
	}
	if mailer.Sends != 1 {
		t.Fatalf("want 1 email for 3 deliveries, got %d", mailer.Sends)
	}
}

// An older message that arrives after a newer one must not get a reply.
func TestOutOfOrderOlderEventIsSkipped(t *testing.T) {
	store, mailer := NewStore(), NewMailer()
	w := &Worker{Store: store, Mailer: mailer}
	newer := Event{ID: "evt-2", Conversation: "conv-42", Seq: 2, Body: "Never mind, it arrived."}
	older := Event{ID: "evt-1", Conversation: "conv-42", Seq: 1, Body: "Where is my refund?"}
	if err := w.Handle(newer); err != nil {
		t.Fatal(err)
	}
	if err := w.Handle(older); err != nil {
		t.Fatal(err)
	}
	if mailer.Sends != 1 {
		t.Fatalf("want only the newer message answered, got %d emails", mailer.Sends)
	}
	if got := store.checkpoints[older.ID].Step; got != StepSkipped {
		t.Fatalf("want older event skipped, got %s", got)
	}
}

// Other conversations are not blocked by one conversation's order.
func TestOrderingIsPerConversation(t *testing.T) {
	store, mailer := NewStore(), NewMailer()
	w := &Worker{Store: store, Mailer: mailer}
	_ = w.Handle(Event{ID: "a-2", Conversation: "conv-a", Seq: 2, Body: "x"})
	_ = w.Handle(Event{ID: "b-1", Conversation: "conv-b", Seq: 1, Body: "y"})
	if mailer.Sends != 2 {
		t.Fatalf("want both conversations answered, got %d", mailer.Sends)
	}
}

// A commit against a version someone else already advanced fails closed.
func TestCommitRejectsStaleVersion(t *testing.T) {
	store := NewStore()
	store.applied["conv-42"] = 3
	cp := Checkpoint{EventID: "evt-9", Conversation: "conv-42", Seq: 4}
	if err := store.commit(cp, 2); !errors.Is(err, errStale) {
		t.Fatalf("want errStale, got %v", err)
	}
}

// Replay reconstructs state from recorded outcomes and sends nothing.
func TestReplayReconstructsWithoutEffects(t *testing.T) {
	store, mailer := NewStore(), NewMailer()
	w := &Worker{Store: store, Mailer: mailer}
	_ = w.Handle(Event{ID: "e1", Conversation: "conv-42", Seq: 1, Body: "a"})
	_ = w.Handle(Event{ID: "e2", Conversation: "conv-42", Seq: 2, Body: "b"})
	_ = w.Handle(Event{ID: "e0", Conversation: "conv-42", Seq: 0, Body: "late"})
	before := mailer.Sends

	got := Replay(store.Log)
	if !reflect.DeepEqual(got, store.applied) {
		t.Fatalf("replay %v != live %v", got, store.applied)
	}
	if mailer.Sends != before {
		t.Fatalf("replay caused %d new sends", mailer.Sends-before)
	}
}

// The failure the post opens with: restart without the checkpoint (a fresh
// store, as if only the transcript survived) and the customer gets two emails.
func TestRestartWithoutCheckpointSendsTwice(t *testing.T) {
	mailer := NewMailer()
	first := &Worker{Store: NewStore(), Mailer: mailer, CrashAt: CrashAfterDispatch}
	_ = first.Handle(refund)
	amnesiac := &Worker{Store: NewStore(), Mailer: mailer}
	_ = amnesiac.Handle(refund)
	if mailer.Sends != 2 {
		t.Fatalf("want the naive restart to double-send, got %d", mailer.Sends)
	}
}
