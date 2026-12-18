// Package main measures provenance coverage against per-type evidence
// contracts instead of asking whether an item has "some citation".
package main

import (
	"fmt"
	"sort"
)

// Item is one candidate piece of context with its lineage fields.
type Item struct {
	ID     string
	Type   string            // record, api, passage, graph_path, derived
	Role   string            // background, evidence, action
	Fields map[string]string // lineage fields that survived retrieval
}

// Contracts lists the lineage fields each item type must carry. Confidence is
// deliberately absent: an authoritative record does not need an invented score.
var Contracts = map[string][]string{
	"record":     {"source", "record_key", "snapshot", "effective_time"},
	"api":        {"service", "operation", "response_id", "retrieved_at"},
	"passage":    {"document", "revision", "locator", "published_at"},
	"graph_path": {"node_ids", "path", "dataset_version", "assertion_sources"},
	"derived":    {"parent_ids", "transform_version", "policy_decision", "lifecycle"},
}

// Missing returns the required fields the item lacks. An item whose type has
// no contract is reported as missing the contract itself.
func Missing(it Item) []string {
	req, ok := Contracts[it.Type]
	if !ok {
		return []string{"contract"}
	}
	var out []string
	for _, f := range req {
		if it.Fields[f] == "" {
			out = append(out, f)
		}
	}
	return out
}

// HasCitation is the naive check this example argues against: any pointer
// to a source counts, whatever the item type needs.
func HasCitation(it Item) bool {
	for _, f := range []string{"source", "document", "service", "node_ids", "parent_ids", "url"} {
		if it.Fields[f] != "" {
			return true
		}
	}
	return false
}

// Ratio keeps numerator and denominator so a report never hides its base.
type Ratio struct{ Num, Den int }

func (r Ratio) String() string { return fmt.Sprintf("%d/%d", r.Num, r.Den) }

// Report holds item coverage overall and by type, and field coverage keyed
// by "type.field".
type Report struct {
	Items  Ratio
	ByType map[string]Ratio
	Fields map[string]Ratio
}

// Measure computes item and field coverage for the included items.
func Measure(items []Item) Report {
	r := Report{ByType: map[string]Ratio{}, Fields: map[string]Ratio{}}
	for _, it := range items {
		ok := len(Missing(it)) == 0
		t := r.ByType[it.Type]
		t.Den++
		r.Items.Den++
		if ok {
			t.Num++
			r.Items.Num++
		}
		r.ByType[it.Type] = t
		for _, f := range Contracts[it.Type] {
			key := it.Type + "." + f
			fr := r.Fields[key]
			fr.Den++
			if it.Fields[f] != "" {
				fr.Num++
			}
			r.Fields[key] = fr
		}
	}
	return r
}

// Outcome is what the assembler does with an item before inclusion.
type Outcome string

const (
	Include Outcome = "include"
	Degrade Outcome = "include-degraded" // optional background, labeled
	Exclude Outcome = "exclude"          // evidence the answer cannot cite
	Block   Outcome = "block-for-review" // an action with no lineage is an incident
)

// Gate picks an outcome by consequence, not by a single threshold.
func Gate(it Item) Outcome {
	if len(Missing(it)) == 0 {
		return Include
	}
	switch it.Role {
	case "background":
		return Degrade
	case "action":
		return Block
	default:
		return Exclude
	}
}

// SortedKeys returns map keys in a stable order for printing.
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
