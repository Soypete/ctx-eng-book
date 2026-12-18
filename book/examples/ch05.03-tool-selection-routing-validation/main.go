package main

import (
	"errors"
	"fmt"
)

const maxNotifyAttempts = 2
const maxTransferAttempts = 3

type Workflow struct {
	TransferAttempts    int
	Key, Receipt, State string
	NotifyAttempts      int
}

// advance starts after identity, exact-effect approval, and authorization checks.
// Unknown transfer outcomes retain the key. The fake service resolves repeats.
func advance(w *Workflow, transfer func(string) (string, error), notify func(string) error) {
	if w.State == "completed" || w.State == "notification_failed" || w.State == "reconciliation_required" {
		return
	}
	if w.Key == "" {
		w.State = "denied"
		return
	}
	if w.State == "denied" {
		return
	}
	if w.Receipt == "" {
		if w.TransferAttempts >= maxTransferAttempts {
			w.State = "reconciliation_required"
			return
		}
		w.TransferAttempts++
		receipt, err := transfer(w.Key)
		if err != nil || receipt == "" {
			w.State = "transfer_unknown"
			return
		}
		w.Receipt = receipt
	}
	// A committed transfer only permits notification recovery.
	if w.Receipt != "" {
		if w.NotifyAttempts >= maxNotifyAttempts {
			w.State = "notification_failed"
			return
		}
		w.NotifyAttempts++
		if err := notify(w.Receipt); err != nil {
			w.State = "notification_pending"
			return
		}
		w.State = "completed"
	}
}

func main() {
	w := Workflow{Key: "approved-operation-a", State: "ready_to_transfer"}
	effects, notifications := 0, 0
	transfer := func(key string) (string, error) { effects++; return "receipt-a", nil }
	notify := func(receipt string) error {
		notifications++
		if notifications == 1 {
			return errors.New("timeout")
		}
		return nil
	}
	advance(&w, transfer, notify)
	fmt.Println(w.State)
	advance(&w, transfer, notify)
	fmt.Printf("%s: transfer effects=%d, notification attempts=%d\n", w.State, effects, notifications)
}
