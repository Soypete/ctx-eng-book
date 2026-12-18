// Command provenance shows derived context items that inherit their parents'
// restrictions and that a source deletion can find through lineage.
//
// All data is invented. Storage is in memory.
package main

import (
	"errors"
	"fmt"
	"sort"
)

// Item is one context item: a source record or something derived from one.
type Item struct {
	ID        string
	Kind      string   // "source", "summary", "fact", ...
	Parents   []string // empty for source items
	Transform string   // version of the code or prompt that produced it
	Tenant    string
	Purposes  []string // purposes this item may be used for
	Retention int      // days the item may be kept
	Content   string
	Tombstone bool // set when a parent was deleted or revoked
}

// Store holds items and a reverse lineage index (parent -> children).
type Store struct {
	items    map[string]*Item
	children map[string][]string
}

func NewStore() *Store {
	return &Store{items: map[string]*Item{}, children: map[string][]string{}}
}

var ErrMixedTenants = errors.New("parents belong to different tenants")

// AddSource records an item that came straight from an authorized source.
func (s *Store) AddSource(it Item) {
	it.Kind = "source"
	s.items[it.ID] = &it
}

// Derive creates a child item whose restrictions are at least as strict as
// every parent's: shared tenant, purposes all parents allow, shortest retention.
func (s *Store) Derive(id, kind, transform, content string, parentIDs ...string) (*Item, error) {
	child := &Item{ID: id, Kind: kind, Parents: parentIDs, Transform: transform, Content: content}
	for i, pid := range parentIDs {
		p, ok := s.items[pid]
		if !ok || p.Tombstone {
			return nil, fmt.Errorf("parent %s missing or tombstoned", pid)
		}
		// Inherit from the first parent, then only ever narrow.
		if i == 0 {
			child.Tenant, child.Purposes, child.Retention = p.Tenant, p.Purposes, p.Retention
			continue
		}
		if p.Tenant != child.Tenant {
			return nil, ErrMixedTenants // no rule makes this child safe for both
		}
		child.Purposes = intersect(child.Purposes, p.Purposes) // narrow, never widen
		child.Retention = min(child.Retention, p.Retention)
	}
	s.items[id] = child
	for _, pid := range parentIDs {
		s.children[pid] = append(s.children[pid], id)
	}
	return child, nil
}

// Delete removes a source and tombstones every descendant, returning their IDs.
func (s *Store) Delete(sourceID string) []string {
	var hit []string
	queue := []string{sourceID}
	seen := map[string]bool{}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, c := range s.children[id] {
			if seen[c] {
				continue
			}
			seen[c] = true
			s.items[c].Tombstone = true
			s.items[c].Content = ""
			hit = append(hit, c)
			queue = append(queue, c)
		}
	}
	delete(s.items, sourceID)
	sort.Strings(hit)
	return hit
}

// Usable reports whether an item may enter context for a purpose.
func (s *Store) Usable(id, tenant, purpose string) bool {
	it, ok := s.items[id]
	if !ok || it.Tombstone || it.Tenant != tenant {
		return false
	}
	for _, p := range it.Purposes {
		if p == purpose {
			return true
		}
	}
	return false
}

// AuditView is what an auditor may see: lineage metadata, never content.
type AuditView struct {
	ID, Kind, Transform string
	Parents             []string
	Tombstone           bool
}

func (s *Store) Audit(id string) (AuditView, bool) {
	it, ok := s.items[id]
	if !ok {
		return AuditView{}, false
	}
	return AuditView{ID: it.ID, Kind: it.Kind, Transform: it.Transform, Parents: it.Parents, Tombstone: it.Tombstone}, true
}

func intersect(a, b []string) []string {
	in := map[string]bool{}
	for _, x := range b {
		in[x] = true
	}
	var out []string
	for _, x := range a {
		if in[x] {
			out = append(out, x)
		}
	}
	return out
}

func main() {
	s := NewStore()
	s.AddSource(Item{ID: "ticket:18#p4", Tenant: "acme", Purposes: []string{"resolve_support_case"}, Retention: 30, Content: "Customer reports a damaged order."})
	s.AddSource(Item{ID: "order:91@v7", Tenant: "acme", Purposes: []string{"resolve_support_case", "billing"}, Retention: 365, Content: "Order 91, two items, shipped."})

	sum, _ := s.Derive("ctx-44", "summary", "support-summary-v3", "Damaged order 91; refund likely.", "ticket:18#p4", "order:91@v7")
	fmt.Printf("%s purposes=%v retention=%dd\n", sum.ID, sum.Purposes, sum.Retention)
	fmt.Println("billing may use ctx-44:", s.Usable("ctx-44", "acme", "billing"))

	s.Derive("ctx-45", "fact", "refund-extract-v1", "refund_candidate=order:91", "ctx-44")
	fmt.Println("delete ticket:18#p4 tombstones:", s.Delete("ticket:18#p4"))
	fmt.Println("support may use ctx-44:", s.Usable("ctx-44", "acme", "resolve_support_case"))

	v, _ := s.Audit("ctx-44")
	fmt.Printf("audit: %+v\n", v)
}
