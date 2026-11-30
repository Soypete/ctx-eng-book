// Package main compares extraction pipeline configurations by lifecycle cost
// per accepted assertion, subject to per-slice recall constraints.
//
// All configurations and numbers are invented for illustration.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// Stages are the ledger rows, from ingestion to maintenance. A configuration
// that records only the Extract row hides where its cost went.
var Stages = []string{"ingest", "extract", "resolve", "validate", "store", "serve", "maintain"}

// Run is one evaluated pipeline configuration over a fixed evaluation set.
type Run struct {
	Name        string
	Costs       map[string]float64 // stage -> cost units, including review and rebuilds
	Accepted    int                // assertions that passed validation and were promoted
	SliceRecall map[string]float64 // recall on each required slice of the evaluation set
}

// Total is the lifecycle cost across every ledger stage.
func (r Run) Total() float64 {
	t := 0.0
	for _, s := range Stages {
		t += r.Costs[s]
	}
	return t
}

// CostPerAccepted divides lifecycle cost by promoted assertions, not documents.
func (r Run) CostPerAccepted() float64 {
	if r.Accepted == 0 {
		return 0
	}
	return r.Total() / float64(r.Accepted)
}

// Constraint is a required outcome: a slice whose recall may not drop below Min.
type Constraint struct {
	Slice string
	Min   float64
}

// Violations lists every constraint a run fails; empty means the run is acceptable.
func Violations(r Run, cs []Constraint) []string {
	var out []string
	if r.Accepted == 0 {
		out = append(out, "no accepted assertions")
	}
	for _, c := range cs {
		if got := r.SliceRecall[c.Slice]; got < c.Min {
			out = append(out, fmt.Sprintf("%s recall %.2f < %.2f", c.Slice, got, c.Min))
		}
	}
	return out
}

// Decision is a release record: the chosen run, or the frontier when no run
// satisfies every constraint, plus the reason each rejected run was rejected.
type Decision struct {
	Chosen   string
	Frontier []string
	Rejected map[string][]string
}

// Decide picks the lowest lifecycle cost per accepted assertion among runs
// that meet every constraint. If none do, it reports the Pareto frontier
// instead of blending recall and cost into one score.
func Decide(runs []Run, cs []Constraint) Decision {
	d := Decision{Rejected: map[string][]string{}}
	var ok []Run
	for _, r := range runs {
		if v := Violations(r, cs); len(v) > 0 {
			d.Rejected[r.Name] = v // keep the reason in the release record
			continue
		}
		ok = append(ok, r)
	}
	if len(ok) > 0 {
		sort.SliceStable(ok, func(i, j int) bool { return ok[i].CostPerAccepted() < ok[j].CostPerAccepted() })
		d.Chosen = ok[0].Name
		return d
	}
	d.Frontier = frontier(runs, cs) // conflicting constraints: show the tradeoff, don't blend it
	return d
}

// frontier returns runs no other run beats on cost and on every constrained slice.
func frontier(runs []Run, cs []Constraint) []string {
	var out []string
	for i, a := range runs {
		dominated := false
		for j, b := range runs {
			if i != j && dominates(b, a, cs) {
				dominated = true
				break
			}
		}
		if !dominated && a.Accepted > 0 {
			out = append(out, a.Name)
		}
	}
	return out
}

func dominates(a, b Run, cs []Constraint) bool {
	if a.Accepted == 0 || a.CostPerAccepted() > b.CostPerAccepted() {
		return false
	}
	strict := a.CostPerAccepted() < b.CostPerAccepted()
	for _, c := range cs {
		ra, rb := a.SliceRecall[c.Slice], b.SliceRecall[c.Slice]
		if ra < rb {
			return false
		}
		if ra > rb {
			strict = true
		}
	}
	return strict
}

// CacheKey identifies a cached extraction result. Leaving out any version lets
// the cache serve output produced under obsolete semantics.
func CacheKey(sourceHash, extractorVer, schemaVer, policyVer string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{sourceHash, extractorVer, schemaVer, policyVer}, "\x00")))
	return hex.EncodeToString(sum[:])
}
