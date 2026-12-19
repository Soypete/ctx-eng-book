// Command resume restarts an approved refund two ways: from the chat
// transcript, and from a durable workflow record checked against current
// authority. All data is invented and in memory; the "model" is a fixture.
package main

import (
	"fmt"
	"strings"
)

// Effect is the exact change someone approves: which order, how much.
type Effect struct {
	Order string
	Cents int
}

// Message is one line of the transcript the user sees.
type Message struct{ At, From, Text string }

// Status says how far the refund got.
type Status string

const (
	NotSent   Status = "not sent"
	Sent      Status = "sent" // saved before the call; outcome not known yet
	Confirmed Status = "confirmed"
)

// Approval binds a person to one exact effect. At and Grant are there for an
// auditor; they are not proof that the grant still holds.
type Approval struct {
	By     string
	At     string
	Grant  string // the permission relied on when the person said yes
	Effect Effect
}

// Record is the durable workflow record. Lease goes up each time a worker
// claims the run, so a worker holding an older number has lost it.
type Record struct {
	Approval Approval
	Key      string // idempotency key for this one refund
	Status   Status
	Lease    int
	Receipt  string
}

// Store stands in for a database table with one row per run.
type Store struct{ rows map[string]Record }

// load returns a copy. It can go stale while the worker holds it.
func (db *Store) load(run string) Record { return db.rows[run] }

// markSent is one conditional update: it changes the row only if this worker
// still holds the lease and nobody has sent the refund. In SQL it is an UPDATE
// whose WHERE names the run, the lease and the status.
func (db *Store) markSent(run string, lease int) bool {
	row, ok := db.rows[run]
	if !ok || row.Lease != lease || row.Status != NotSent {
		return false
	}
	row.Status = Sent
	db.rows[run] = row
	return true
}

// confirm saves the provider's receipt for a refund already marked sent.
func (db *Store) confirm(run, receipt string) {
	row := db.rows[run]
	row.Status, row.Receipt = Confirmed, receipt
	db.rows[run] = row
}

// Grants maps a person to the largest refund they may approve right now.
type Grants map[string]int

func (g Grants) allow(who string, e Effect) bool {
	limit, ok := g[who]
	return ok && e.Cents <= limit
}

// Ledger is a fake payment provider that honors idempotency keys.
type Ledger struct{ byKey map[string]Effect }

func (l *Ledger) refund(key string, e Effect) string {
	if _, seen := l.byKey[key]; !seen {
		l.byKey[key] = e
	}
	return "rcpt-" + key
}

func (l *Ledger) totalCents() int {
	sum := 0
	for _, e := range l.byKey {
		sum += e.Cents
	}
	return sum
}

// resumeFromChat is the shortcut: if the transcript says approved, act on
// whatever the model proposes after rereading it.
func resumeFromChat(chat []Message, p Effect, l *Ledger) string {
	for _, m := range chat {
		if strings.HasPrefix(m.Text, "Approved") {
			// The old key was never in the chat, so this one is new.
			l.refund("chat-retry", p)
			return "refunded " + dollars(p.Cents)
		}
	}
	return "stop: no approval in the chat"
}

// resumeFromRecord carries out the stored approval. It takes no proposal,
// because there is nothing to ask the model: the exact refund is in the record.
func resumeFromRecord(db *Store, run string, lease int, g Grants, l *Ledger) string {
	rec := db.load(run)
	refund := rec.Approval.Effect // what was approved, not what the model says now
	switch {
	case rec.Status != NotSent:
		return reconcile(db, run, l) // already sent: look, don't resend
	case !g.allow(rec.Approval.By, refund): // looked up now
		return "stop: approver's grant is gone"
	case !db.markSent(run, lease): // saved only if the run is still ours
		return "stop: another worker owns this run"
	}
	db.confirm(run, l.refund(rec.Key, refund))
	return "refunded " + dollars(refund.Cents)
}

// reconcile asks the provider what happened to a refund already sent.
func reconcile(db *Store, run string, l *Ledger) string {
	rec := db.load(run)
	if rec.Status == Confirmed {
		return "already done: " + rec.Receipt
	}
	if _, ok := l.byKey[rec.Key]; !ok {
		return "stop: outcome unknown, needs a person"
	}
	db.confirm(run, "rcpt-"+rec.Key)
	return "already sent: receipt recorded"
}

// Scenario is what changed between the approval and the restart.
type Scenario struct {
	Name     string
	Grants   Grants
	Proposal Effect // what the model says after rereading the chat
	Status   Status
	Lease    int // held by the worker that is resuming; the record says 2
}

var approvedEffect = Effect{"A-1042", 4000}

// chat is identical in every scenario. That is the point.
var chat = []Message{
	{"14:02", "assistant", "Refund $40 on order A-1042?"},
	{"14:03", "shift lead", "Approved."},
}

func scenarios() []Scenario {
	held := Grants{"shift-lead": 5000}
	return []Scenario{
		{"nothing changed", held, approvedEffect, NotSent, 2},
		{"grant revoked", Grants{}, approvedEffect, NotSent, 2},
		{"model says $400", held, Effect{"A-1042", 40000}, NotSent, 2},
		{"already sent", held, approvedEffect, Sent, 2},
		{"old worker wakes", held, approvedEffect, NotSent, 1},
	}
}

const (
	runID     = "run-1042"
	refundKey = "refund-A-1042"
)

func newStore(st Status, lease int) *Store {
	a := Approval{By: "shift-lead", At: "14:03", Grant: "refunds up to $50", Effect: approvedEffect}
	return &Store{rows: map[string]Record{runID: {Approval: a, Key: refundKey, Status: st, Lease: lease}}}
}

// Result is the decision and the total refunded, including any refund the
// first worker already sent.
type Result struct {
	Decision string
	Cents    int
}

// run resumes one scenario both ways, each against its own ledger.
func run(s Scenario) (fromChat, fromRecord Result) {
	ledger := func() *Ledger {
		l := &Ledger{byKey: map[string]Effect{}}
		if s.Status == Sent { // the first worker's call reached the provider
			l.refund(refundKey, approvedEffect)
		}
		return l
	}
	l := ledger()
	fromChat = Result{Decision: resumeFromChat(chat, s.Proposal, l)}
	fromChat.Cents = l.totalCents()

	l = ledger()
	db := newStore(s.Status, 2)
	fromRecord = Result{Decision: resumeFromRecord(db, runID, s.Lease, s.Grants, l)}
	fromRecord.Cents = l.totalCents()
	return fromChat, fromRecord
}

func dollars(cents int) string { return fmt.Sprintf("$%d", cents/100) }

func main() {
	fmt.Println("THE CHAT (same in every scenario)")
	for _, m := range chat {
		fmt.Printf("  %s  %-11s %s\n", m.At, m.From, m.Text)
	}
	fmt.Println("\nTOTAL REFUNDED AFTER THE RESTART")
	fmt.Printf("  %-17s %-10s %-12s %s\n", "what changed", "from chat", "from record", "record's decision")
	for _, s := range scenarios() {
		c, r := run(s)
		fmt.Printf("  %-17s %-10s %-12s %s\n", s.Name, dollars(c.Cents), dollars(r.Cents), r.Decision)
	}
}
