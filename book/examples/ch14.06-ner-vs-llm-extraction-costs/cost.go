// Package main compares extraction methods by lifecycle cost per accepted
// assertion instead of price per call. Every number in this example is
// invented; plug in measurements from your own evaluation set.
package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Candidate is one extraction method measured against an assertion contract.
type Candidate struct {
	Name     string
	Contract string // the output contract and version this candidate was evaluated on

	// One-time costs.
	Development float64
	Annotation  float64

	// Per-item costs and rates, measured on the versioned evaluation set.
	InferencePerItem float64
	ReviewRate       float64 // share of items routed to human review
	ReviewPerItem    float64 // cost of one review
	AcceptRate       float64 // share of items that become accepted assertions
	ErrorRate        float64 // share of accepted assertions later found wrong
	ErrorPerItem     float64 // cost to find, fix, and rebuild one wrong assertion

	// Cost of absorbing one schema or distribution change (relabel, retrain,
	// re-prompt, regression test, reprocess history).
	ChangeCost float64
}

// Horizon is the period the decision has to pay for.
type Horizon struct {
	Volume  float64 // documents processed
	Changes float64 // schema or distribution changes absorbed
}

// PerCall is the number most comparisons stop at.
func (c Candidate) PerCall() float64 { return c.InferencePerItem }

// TotalCost prices the whole lifecycle over a horizon.
func (c Candidate) TotalCost(h Horizon) float64 {
	accepted := h.Volume * c.AcceptRate
	return c.Development + c.Annotation +
		h.Volume*c.InferencePerItem +
		h.Volume*c.ReviewRate*c.ReviewPerItem +
		accepted*c.ErrorRate*c.ErrorPerItem +
		h.Changes*c.ChangeCost
}

// PerAccepted is the comparison unit: lifecycle cost per accepted assertion.
// With no accepted assertions the unit cost is undefined, not free, so it
// returns +Inf and Rank sorts that candidate last.
func (c Candidate) PerAccepted(h Horizon) float64 {
	accepted := h.Volume * c.AcceptRate
	if accepted <= 0 {
		return math.Inf(1)
	}
	return c.TotalCost(h) / accepted
}

// ErrMixedContracts means the candidates were not evaluated on the same task.
var ErrMixedContracts = errors.New("candidates were evaluated on different assertion contracts")

// Rank orders candidates by cost per accepted assertion. It refuses to rank
// candidates measured against different contracts: a cheaper NER tagger that
// only labels spans is not competing with a relation extractor.
func Rank(cands []Candidate, h Horizon) ([]Candidate, error) {
	for _, c := range cands {
		if c.Contract != cands[0].Contract {
			return nil, fmt.Errorf("%w: %q vs %q", ErrMixedContracts, cands[0].Contract, c.Contract)
		}
	}
	out := append([]Candidate(nil), cands...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].PerAccepted(h) < out[j].PerAccepted(h) })
	return out, nil
}
