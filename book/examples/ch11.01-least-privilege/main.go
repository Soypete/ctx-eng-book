package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Date(2027, 2, 15, 9, 0, 0, 0, time.UTC)
	// An invented support lead who can read policies and approve refunds.
	lead := Actor{ID: "support-lead-7", Tenant: "acme",
		Actions: map[Action]bool{Read: true, Search: true, Approve: true}}
	policy := Policy{
		"summarize-policy": {Read: true, Search: true},
		"approve-refund":   {Read: true, Approve: true},
	}
	task := Task{Purpose: "summarize-policy", Resources: []string{"policy/refunds-draft"},
		Actions: []Action{Read}, TTL: 5 * time.Minute, MaxCalls: 3}

	env, err := Derive(lead, policy, task, now)
	if err != nil {
		panic(err)
	}

	// The model proposes three calls; one was injected by text in the draft.
	for _, r := range []Request{
		{"acme", "policy/refunds-draft", Read},
		{"acme", "refund/order-1042", Approve},
		{"globex", "policy/refunds-draft", Read},
	} {
		if err := env.Authorize(r, now.Add(time.Minute)); err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("allow %s %s\n", r.Action, r.Resource)
	}
	fmt.Printf("audit records: %d\n", len(env.Audit))
}
