// Command durable shows a reply workflow that survives worker crashes,
// duplicate delivery, and out-of-order events without sending a second email.
//
// Everything is in memory and invented. Store stands in for a database that
// outlives any one Worker; Mailer stands in for an email provider that accepts
// an idempotency key and can be asked whether it has seen one.
package main

import (
	"errors"
	"fmt"
)

// Event is one inbound customer message delivered by a queue. Seq orders
// messages within one conversation; delivery order is not guaranteed.
type Event struct {
	ID           string
	Conversation string
	Seq          int
	Body         string
}

// Step is the durable position of one reply inside its workflow.
type Step string

const (
	StepIntent     Step = "intent"     // key recorded, nothing sent yet
	StepDispatched Step = "dispatched" // send started; outcome unknown until recorded
	StepDone       Step = "done"       // outcome recorded, conversation advanced
	StepSkipped    Step = "skipped"    // stale or superseded event, no effect
)

// Checkpoint is what a fresh worker needs to decide the safe next action.
type Checkpoint struct {
	EventID         string
	Conversation    string
	Seq             int
	IdempotencyKey  string
	Step            Step
	WorkflowVersion string
}

// Record is one committed transition, kept for audit and replay.
type Record struct {
	EventID      string
	Conversation string
	Seq          int
	Step         Step
}

// Store is the durable state shared by every worker incarnation.
type Store struct {
	checkpoints map[string]Checkpoint // by event ID
	applied     map[string]int        // conversation -> last applied Seq
	Log         []Record
}

func NewStore() *Store {
	return &Store{checkpoints: map[string]Checkpoint{}, applied: map[string]int{}}
}

func (s *Store) save(cp Checkpoint) {
	s.checkpoints[cp.EventID] = cp
	s.Log = append(s.Log, Record{cp.EventID, cp.Conversation, cp.Seq, cp.Step})
}

// commit records the outcome and advances the conversation in one step, the
// way a single database transaction would. expected is the version the worker
// read; a mismatch means another event got there first.
func (s *Store) commit(cp Checkpoint, expected int) error {
	if s.applied[cp.Conversation] != expected {
		return errStale
	}
	cp.Step = StepDone
	s.save(cp)
	s.applied[cp.Conversation] = cp.Seq
	return nil
}

// Mailer is a fake provider. Send is a real external effect: calling it twice
// with a new key sends two emails. Accepted lets a worker reconcile.
type Mailer struct {
	accepted map[string]string // idempotency key -> body
	Sends    int               // every accepted send, for tests
}

func NewMailer() *Mailer { return &Mailer{accepted: map[string]string{}} }

func (m *Mailer) Send(key, body string) {
	m.accepted[key] = body
	m.Sends++
}

func (m *Mailer) Accepted(key string) bool {
	_, ok := m.accepted[key]
	return ok
}

// CrashPoint injects a process death at one boundary.
type CrashPoint int

const (
	NoCrash CrashPoint = iota
	CrashBeforeDispatch
	CrashAfterDispatch // provider accepted, outcome never recorded
	CrashAfterCommit   // outcome recorded, queue never acknowledged
)

var (
	ErrCrash = errors.New("worker crashed")
	errStale = errors.New("stale conversation version")
)

// Worker handles one event at a time. It keeps nothing between calls: all
// recovery comes from the Store and the Mailer.
type Worker struct {
	Store   *Store
	Mailer  *Mailer
	CrashAt CrashPoint
}

const workflowVersion = "reply-v1"

// Handle is safe to call again for the same event after any crash.
func (w *Worker) Handle(e Event) error {
	cp, seen := w.Store.checkpoints[e.ID]
	if seen && (cp.Step == StepDone || cp.Step == StepSkipped) {
		return nil // duplicate delivery of finished work
	}
	expected := w.Store.applied[e.Conversation]
	if !seen {
		if e.Seq <= expected { // an older message arrived after a newer one
			w.Store.save(Checkpoint{e.ID, e.Conversation, e.Seq, "", StepSkipped, workflowVersion})
			return nil
		}
		// Persist intent and a stable key before any effect.
		cp = Checkpoint{e.ID, e.Conversation, e.Seq, "reply-" + e.ID, StepIntent, workflowVersion}
		w.Store.save(cp)
	}
	if w.CrashAt == CrashBeforeDispatch {
		return ErrCrash
	}

	cp = w.dispatch(cp, e)
	if w.CrashAt == CrashAfterDispatch {
		return ErrCrash
	}

	if err := w.Store.commit(cp, expected); err != nil {
		return fmt.Errorf("event %s: %w", e.ID, err)
	}
	if w.CrashAt == CrashAfterCommit {
		return ErrCrash
	}
	return nil
}

// dispatch performs the side effect at most once per idempotency key.
func (w *Worker) dispatch(cp Checkpoint, e Event) Checkpoint {
	switch cp.Step {
	case StepIntent:
		cp.Step = StepDispatched // record that a send is in flight
		w.Store.save(cp)
		w.Mailer.Send(cp.IdempotencyKey, "Re: "+e.Body)
	case StepDispatched:
		// Ambiguous: we may have crashed after the provider accepted.
		// Ask the provider before doing anything that could send twice.
		if !w.Mailer.Accepted(cp.IdempotencyKey) {
			w.Mailer.Send(cp.IdempotencyKey, "Re: "+e.Body)
		}
	}
	return cp
}

// Replay reconstructs each conversation's applied Seq from the log. It takes
// no Mailer, so a diagnostic replay cannot send anything.
func Replay(log []Record) map[string]int {
	applied := map[string]int{}
	for _, r := range log {
		if r.Step == StepDone && r.Seq > applied[r.Conversation] {
			applied[r.Conversation] = r.Seq
		}
	}
	return applied
}

func main() {
	store, mailer := NewStore(), NewMailer()
	e := Event{ID: "evt-1", Conversation: "conv-42", Seq: 1, Body: "Where is my refund?"}

	// First worker dies after the provider accepted the email.
	crashing := &Worker{Store: store, Mailer: mailer, CrashAt: CrashAfterDispatch}
	fmt.Println("worker 1:", crashing.Handle(e))

	// The queue redelivers to a fresh worker, which reconciles instead of resending.
	fresh := &Worker{Store: store, Mailer: mailer}
	fmt.Println("worker 2:", fresh.Handle(e))
	fmt.Println("emails sent:", mailer.Sends)

	// A late, older message from the same conversation is skipped, not answered.
	late := Event{ID: "evt-0", Conversation: "conv-42", Seq: 0, Body: "Hello?"}
	fmt.Println("late event:", fresh.Handle(late), "| emails sent:", mailer.Sends)
	fmt.Println("replayed state:", Replay(store.Log))
}
