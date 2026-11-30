package main

import (
	"fmt"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

// Invented data. Two tenants both have an account called "acme".
var notes = []Doc{
	{ID: "note-17", Text: "Acme asked about moving their plan tier up to Enterprise next quarter. Acme plan tier review pending."},
	{ID: "note-22", Text: "Acme support call about SSO setup for the plan admin."},
	{ID: "note-31", Text: "Globex renewal call, no changes."},
}

var tickets = []Doc{
	{ID: "chat-88", Text: "err 4012 again, err 4012 after deploy"},
	{ID: "runbook-4012", Text: "Runbook for ERR-4012: token refresh fails after signing key rotation in the auth service", Codes: []string{"ERR-4012"}},
	{ID: "runbook-4013", Text: "Runbook for ERR-4013: session cookie rejected by the edge proxy", Codes: []string{"ERR-4013"}},
}

var store = Store{Rows: []Entitlement{
	{TenantID: "t1", AccountID: "acme", Tier: "Enterprise", EffectiveAt: day("2026-03-01"), Version: 1},
	{TenantID: "t1", AccountID: "acme", Tier: "Pro", EffectiveAt: day("2026-10-01"), Version: 2},
	{TenantID: "t2", AccountID: "acme", Tier: "Enterprise", EffectiveAt: day("2026-01-15"), Version: 1},
}}

func main() {
	need := Need{Text: "what plan tier is acme on?", AccountID: "acme", Attribute: "tier"}
	fmt.Printf("route: %s\n", Classify(need))

	top := NewIndex(notes).Search(need.Text)[0]
	fmt.Printf("search top hit: %s (BM25 %.2f)\n", top.ID, top.Score)

	e, err := store.TierAsOf("t1", "acme", day("2026-11-29"))
	if err != nil {
		panic(err)
	}
	fmt.Printf("lookup: tier=%s version=%d effective=%s\n", e.Tier, e.Version, e.EffectiveAt.Format("2006-01-02"))

	ix := NewIndex(tickets)
	fmt.Printf("BM25 top for ERR-4012: %s\n", ix.Search("ERR-4012")[0].ID)
	fmt.Printf("exact code ERR-4012:   %v\n", ix.ExactCode("ERR-4012"))
}
