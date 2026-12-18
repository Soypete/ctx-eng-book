package main

import (
	"errors"
	"strings"
	"testing"
)

// The top search hit for an authority question is a stale note that says
// "Enterprise"; the system of record says "Pro". Ranking is not authority.
func TestSearchIsNotAuthority(t *testing.T) {
	hits := NewIndex(notes).Search("what plan tier is acme on?")
	if hits[0].ID != "note-17" {
		t.Fatalf("top hit = %s, want the stale note-17", hits[0].ID)
	}
	if !strings.Contains(notes[0].Text, "Enterprise") {
		t.Fatal("fixture: note-17 should mention Enterprise")
	}
	e, err := store.TierAsOf("t1", "acme", day("2026-11-29"))
	if err != nil || e.Tier != "Pro" || e.Version != 2 {
		t.Fatalf("lookup = %+v, %v; want Pro v2", e, err)
	}
}

// BM25 is ranking, not exact matching: after analysis the top hit for
// "ERR-4012" is a chat log that never contains the raw string.
func TestBM25IsNotExactMatch(t *testing.T) {
	ix := NewIndex(tickets)
	top := ix.Search("ERR-4012")[0]
	if top.ID != "chat-88" {
		t.Fatalf("top = %s, want chat-88", top.ID)
	}
	if strings.Contains(tickets[0].Text, "ERR-4012") {
		t.Fatal("fixture: chat-88 must not contain the raw code")
	}
	got := ix.ExactCode("ERR-4012")
	if len(got) != 1 || got[0] != "runbook-4012" {
		t.Fatalf("exact = %v, want [runbook-4012]", got)
	}
}

// Same account name, different tenant: scope is part of the query.
func TestLookupIsTenantScoped(t *testing.T) {
	e, err := store.TierAsOf("t2", "acme", day("2026-11-29"))
	if err != nil || e.Tier != "Enterprise" || e.TenantID != "t2" {
		t.Fatalf("t2 lookup = %+v, %v", e, err)
	}
	if _, err := store.TierAsOf("t3", "acme", day("2026-11-29")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("t3 lookup err = %v, want ErrNotFound", err)
	}
}

// Effective time answers "which version governed this decision?"
func TestLookupAsOf(t *testing.T) {
	e, err := store.TierAsOf("t1", "acme", day("2026-06-01"))
	if err != nil || e.Tier != "Enterprise" || e.Version != 1 {
		t.Fatalf("June lookup = %+v, %v; want Enterprise v1", e, err)
	}
	if _, err := store.TierAsOf("t1", "acme", day("2026-01-01")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("before first record err = %v, want ErrNotFound", err)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		need Need
		want Route
	}{
		{Need{Text: "what tier is acme on?", AccountID: "acme", Attribute: "tier"}, RouteLookup},
		{Need{Text: "what does ERR-4012 mean?"}, RouteLexical},
		{Need{Text: `docs mentioning "signing key rotation"`}, RouteLexical},
		{Need{Text: "why do logins fail intermittently?"}, RouteDense},
	}
	for _, c := range cases {
		if got := Classify(c.need); got != c.want {
			t.Errorf("Classify(%q) = %s, want %s", c.need.Text, got, c.want)
		}
	}
}
