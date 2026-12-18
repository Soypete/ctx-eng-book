package main

import (
	"errors"
	"testing"
)

func TestRecoveryKeepsOperationIdentity(t *testing.T) {
	w := Workflow{Key: "one-operation", State: "ready_to_transfer"}
	receipts := map[string]string{}
	effects, calls, notifies := 0, 0, 0
	transfer := func(key string) (string, error) {
		calls++
		if _, ok := receipts[key]; !ok {
			effects++
			receipts[key] = "receipt"
		}
		if calls == 1 {
			return "", errors.New("response lost after commit")
		}
		return receipts[key], nil
	}
	notify := func(string) error {
		notifies++
		if notifies == 1 {
			return errors.New("timeout")
		}
		return nil
	}
	advance(&w, transfer, notify)
	if w.State != "transfer_unknown" || notifies != 0 {
		t.Fatal(w)
	}
	advance(&w, transfer, notify)
	if w.State != "notification_pending" {
		t.Fatal(w)
	}
	advance(&w, transfer, notify)
	advance(&w, transfer, notify)
	if w.State != "completed" || effects != 1 || calls != 2 || notifies != 2 {
		t.Fatalf("%+v effects=%d calls=%d notices=%d", w, effects, calls, notifies)
	}
}
func TestNotificationBudget(t *testing.T) {
	w := Workflow{Key: "one", Receipt: "confirmed", State: "notification_pending"}
	transfer := func(string) (string, error) { t.Fatal("must not transfer"); return "", nil }
	notify := func(string) error { return errors.New("unavailable") }
	for i := 0; i < 5; i++ {
		advance(&w, transfer, notify)
	}
	if w.State != "notification_failed" || w.NotifyAttempts != maxNotifyAttempts {
		t.Fatal(w)
	}
}
func TestMissingKeyDenied(t *testing.T) {
	w := Workflow{}
	advance(&w, func(string) (string, error) { t.Fatal("must not execute"); return "", nil }, func(string) error { t.Fatal("must not notify"); return nil })
	if w.State != "denied" {
		t.Fatal(w)
	}
}

func TestUnknownOutcomeBudget(t *testing.T) {
	w := Workflow{Key: "one-operation", State: "ready_to_transfer"}
	calls := 0
	transfer := func(string) (string, error) { calls++; return "", errors.New("unknown") }
	for i := 0; i < 8; i++ {
		advance(&w, transfer, func(string) error { t.Fatal("must not notify"); return nil })
	}
	if w.State != "reconciliation_required" || calls != maxTransferAttempts {
		t.Fatal(w, calls)
	}
}
