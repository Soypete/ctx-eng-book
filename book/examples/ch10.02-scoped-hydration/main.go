// Command scoped-hydration shows why authorization belongs inside candidate
// generation, how each store declares what it can enforce, and why a context
// slot reports "denied" or "unsupported" instead of pretending to be empty.
// All data is invented.
package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Principal is the authenticated task envelope: who is asking, in which
// tenant, for which declared purpose. It comes from the application's
// session, never from the prompt.
type Principal struct {
	Tenant, User, Purpose string
}

// Doc is one candidate record. Score stands in for retrieval relevance.
type Doc struct {
	ID, Tenant, Text string
	Score            float64
}

// Capabilities is the adapter contract: what this store can enforce itself.
type Capabilities struct {
	FiltersTenant bool // can apply tenant scope during candidate generation
}

// Store is one backend adapter (index, database, wiki, API).
type Store interface {
	Name() string
	Caps() Capabilities
	Search(p Principal, query string, k int) ([]Doc, error)
}

// Outcome is the per-slot result the assembler keeps.
type Outcome string

const (
	Satisfied   Outcome = "satisfied"
	Empty       Outcome = "empty"
	Denied      Outcome = "denied"
	Unavailable Outcome = "unavailable"
	Unsupported Outcome = "unsupported"
)

// ErrDenied means policy refused this principal or purpose.
var ErrDenied = errors.New("denied by policy")

// Slot is what reaches context assembly for one store.
type Slot struct {
	Store   string
	Outcome Outcome
	Docs    []Doc
}

// Index is an in-memory search index. Scoped decides whether tenant scope
// is applied before ranking (true) or only to the top-k results (false).
type Index struct {
	name     string
	docs     []Doc
	scoped   bool
	purposes map[string]bool
}

func (ix *Index) Name() string       { return ix.name }
func (ix *Index) Caps() Capabilities { return Capabilities{FiltersTenant: ix.scoped} }

// Search ranks matching docs. A scoped index removes other tenants'
// documents before ranking, so they never compete for the k slots.
func (ix *Index) Search(p Principal, query string, k int) ([]Doc, error) {
	if !ix.purposes[p.Purpose] {
		return nil, ErrDenied
	}
	var cands []Doc
	for _, d := range ix.docs {
		if ix.scoped && d.Tenant != p.Tenant {
			continue
		}
		if strings.Contains(strings.ToLower(d.Text), strings.ToLower(query)) {
			cands = append(cands, d)
		}
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].Score > cands[j].Score })
	if len(cands) > k {
		cands = cands[:k]
	}
	return cands, nil
}

// PostFilter is the tempting shortcut: rank globally, then drop what the
// principal may not see. Other tenants' documents already took the k slots.
func PostFilter(docs []Doc, p Principal) []Doc {
	var out []Doc
	for _, d := range docs {
		if d.Tenant == p.Tenant {
			out = append(out, d)
		}
	}
	return out
}

// Hydrate fills one context slot from one store.
func Hydrate(p Principal, s Store, query string, k int) Slot {
	if !s.Caps().FiltersTenant { // ineligible, not trusted
		return Slot{Store: s.Name(), Outcome: Unsupported}
	}
	docs, err := s.Search(p, query, k)
	switch {
	case errors.Is(err, ErrDenied):
		return Slot{Store: s.Name(), Outcome: Denied} // not "no such fact"
	case err != nil:
		return Slot{Store: s.Name(), Outcome: Unavailable}
	case len(docs) == 0:
		return Slot{Store: s.Name(), Outcome: Empty}
	}
	return Slot{Store: s.Name(), Outcome: Satisfied, Docs: docs}
}

// CacheKey scopes cached hydration to principal, purpose, and policy
// version, so a policy change or a different user never reuses an entry.
func CacheKey(p Principal, store, query string, policyVersion int) string {
	return fmt.Sprintf("%s|%s|%s|%s|%s|v%d", p.Tenant, p.User, p.Purpose, store, query, policyVersion)
}

// Corpus: tenant "globex" has three highly ranked refund docs; tenant
// "acme" has one relevant but lower-scored doc.
func corpus() []Doc {
	return []Doc{
		{ID: "g1", Tenant: "globex", Text: "Refund exception for Globex enterprise", Score: 0.97},
		{ID: "g2", Tenant: "globex", Text: "Globex refund dispute notes", Score: 0.95},
		{ID: "g3", Tenant: "globex", Text: "Globex refund escalation", Score: 0.93},
		{ID: "a1", Tenant: "acme", Text: "Acme refund policy: 30 days", Score: 0.71},
	}
}

func newIndex(name string, scoped bool) *Index {
	return &Index{name: name, docs: corpus(), scoped: scoped, purposes: map[string]bool{"support": true}}
}

func main() {
	acme := Principal{Tenant: "acme", User: "u-17", Purpose: "support"}

	unscoped := newIndex("search", false)
	raw, _ := unscoped.Search(acme, "refund", 3)
	fmt.Printf("post-filter: %d of %d top results survive: %v\n", len(PostFilter(raw, acme)), len(raw), PostFilter(raw, acme))
	fmt.Printf("hydrate unscoped store: %s\n", Hydrate(acme, unscoped, "refund", 3).Outcome)

	scoped := newIndex("search", true)
	s := Hydrate(acme, scoped, "refund", 3)
	fmt.Printf("hydrate scoped store: %s %v\n", s.Outcome, s.Docs)

	marketing := acme
	marketing.Purpose = "marketing"
	fmt.Printf("wrong purpose: %s\n", Hydrate(marketing, scoped, "refund", 3).Outcome)
}
