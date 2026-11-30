package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Date(2027, 4, 16, 9, 0, 0, 0, time.UTC)

	// Retrieval: why did the answer quote the old refund window?
	cands := []Candidate{
		{DocID: "refund-policy", Version: "v7", Score: 0.91, Tokens: 900, Authorized: true, UpdatedAt: now.Add(-48 * time.Hour)},
		{DocID: "refund-faq-2026", Version: "v2", Score: 0.88, Tokens: 400, Authorized: true, UpdatedAt: now.Add(-24 * time.Hour)},
		{DocID: "refund-policy-2027", Version: "v1", Score: 0.80, Tokens: 700, Authorized: true, UpdatedAt: now.Add(-2 * time.Hour)},
		{DocID: "finance-runbook", Version: "v4", Score: 0.79, Tokens: 300, Authorized: false, UpdatedAt: now.Add(-time.Hour)},
		{DocID: "shipping-faq", Version: "v9", Score: 0.30, Tokens: 200, Authorized: true, UpdatedAt: now.Add(-time.Hour)},
	}
	p := Policy{Version: "admit-2027-04", MaxAge: 30 * 24 * time.Hour, MinScore: 0.5, MaxTokens: 1500}
	l := Admit(cands, p, now)
	fmt.Println("manifest:", l.Manifest)
	for _, id := range []string{"refund-policy-2027", "finance-runbook", "shipping-faq", "refund-exceptions"} {
		fmt.Printf("  %-20s %s\n", id, l.Explain(id))
	}

	// Tools: did the refund happen? Attempt 1 timed out on worker A during a
	// rolling deploy; worker B retried with the same key.
	attempts := []Attempt{
		{IdempotencyKey: "refund-8812", Worker: "worker-a", Number: 1, Authorized: true, Sent: true, TimedOut: true},
		{IdempotencyKey: "refund-8812", Worker: "worker-b", Number: 2, Authorized: true, Sent: true, Receipt: "rcpt-4471"},
		{IdempotencyKey: "refund-9020", Worker: "worker-a", Number: 1, Authorized: true, Sent: true, TimedOut: true},
	}
	groups := ByKey(attempts)
	for _, key := range []string{"refund-8812", "refund-9020"} {
		ops := groups[key]
		fmt.Printf("%s: %s after %d attempt(s)\n", key, Classify(ops), len(ops))
	}
}
