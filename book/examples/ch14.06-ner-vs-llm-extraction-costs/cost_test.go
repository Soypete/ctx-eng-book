package main

import (
	"errors"
	"testing"
)

var (
	pilot  = Horizon{Volume: 20_000, Changes: 4}
	stable = Horizon{Volume: 2_000_000, Changes: 1}
)

// The cheapest call is not the cheapest accepted assertion.
func TestCheapCallIsNotCheapContext(t *testing.T) {
	if cheapCall.PerCall() >= prompted.PerCall() {
		t.Fatalf("setup: expected cheapCall to be cheaper per call")
	}
	for _, h := range []Horizon{pilot, stable} {
		r, err := Rank([]Candidate{prompted, trained, cheapCall}, h)
		if err != nil {
			t.Fatal(err)
		}
		if r[0].Name == cheapCall.Name {
			t.Fatalf("horizon %+v: cheap call should not win per accepted assertion", h)
		}
	}
}

// There is no universal winner: the ranking depends on volume and change.
func TestRankingFlipsWithHorizon(t *testing.T) {
	first := func(h Horizon) string {
		r, err := Rank([]Candidate{prompted, trained, cheapCall}, h)
		if err != nil {
			t.Fatal(err)
		}
		return r[0].Name
	}
	if got := first(pilot); got != "prompted-llm" {
		t.Errorf("pilot winner = %s, want prompted-llm", got)
	}
	if got := first(stable); got != "trained-extractor" {
		t.Errorf("stable winner = %s, want trained-extractor", got)
	}
}

// Candidates measured against different contracts are not comparable.
func TestRankRejectsMixedContracts(t *testing.T) {
	spansOnly := trained
	spansOnly.Name, spansOnly.Contract = "ner-tagger", "org-spans/v1"
	if _, err := Rank([]Candidate{prompted, spansOnly}, stable); !errors.Is(err, ErrMixedContracts) {
		t.Fatalf("err = %v, want ErrMixedContracts", err)
	}
}

// Zero accepted output is not free output: it must rank last, not first.
func TestZeroAcceptedRanksLast(t *testing.T) {
	nothing := cheapCall
	nothing.Name, nothing.AcceptRate = "accepts-nothing", 0
	r, err := Rank([]Candidate{nothing, prompted, trained}, pilot)
	if err != nil {
		t.Fatal(err)
	}
	if r[len(r)-1].Name != nothing.Name {
		t.Fatalf("zero-acceptance candidate ranked %v, want last", r)
	}
}
