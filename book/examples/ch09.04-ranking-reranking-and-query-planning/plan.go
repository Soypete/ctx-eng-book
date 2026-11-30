// Package main shows a query plan that decides what counts as "right" before
// any ranking happens: eligibility and required slots are checked in code, and
// rank fusion and reranking only order candidates that already qualify.
package main

import (
	"errors"
	"sort"
)

// Candidate is one piece of evidence a retriever returned.
type Candidate struct {
	ID            string
	Slot          string // the context slot this evidence can fill, e.g. "refund_policy"
	Source        string // e.g. "policy_db", "wiki"
	Authoritative bool   // the source owns this fact
	SupersededBy  string // non-empty when a newer document replaces this one
	Text          string
}

// Plan is the inspectable contract for one task, declared before execution.
type Plan struct {
	Required []string        // slots that must be filled or the task stops
	Sources  map[string]bool // eligible sources for this task and principal
	RRFK     int             // reciprocal rank fusion constant (configuration, not truth)
	MaxItems int             // context budget, in candidates
}

// Ranked is a candidate plus the lineage of how it got its position.
type Ranked struct {
	Candidate
	Ranks map[string]int // retriever name -> 1-based rank in that retriever's list
	Fused float64
	Score float64 // reranker score; zero when the reranker was skipped
}

// Reranker scores one query-candidate pair. It can fail.
type Reranker func(query string, c Candidate) (float64, error)

// Result keeps every stage observable so regressions can be located.
type Result struct {
	Status         string // "ok" or "insufficient"
	Missing        []string
	PreRerank      []string // fused order, by ID
	PostRerank     []string // order after reranking (or fallback)
	RerankFallback bool
	Selected       []Ranked
}

// Application policy decides eligibility. A score never gets a vote here.
func eligible(p Plan, c Candidate) bool {
	if !p.Sources[c.Source] || c.SupersededBy != "" {
		return false
	}
	for _, s := range p.Required {
		if c.Slot == s && !c.Authoritative {
			return false // required facts come only from the owning source
		}
	}
	return true
}

// fuse combines ranked lists by position (RRF), not by raw scores, which do not
// share a scale across retrievers. Duplicate IDs merge and keep every rank.
func fuse(p Plan, lists map[string][]Candidate) []*Ranked {
	byID := map[string]*Ranked{}
	for name, list := range lists {
		rank := 0
		for _, c := range list {
			if !eligible(p, c) {
				continue
			}
			rank++
			r, ok := byID[c.ID]
			if !ok {
				r = &Ranked{Candidate: c, Ranks: map[string]int{}}
				byID[c.ID] = r
			}
			r.Ranks[name] = rank
			r.Fused += 1.0 / float64(p.RRFK+rank)
		}
	}
	out := make([]*Ranked, 0, len(byID))
	for _, r := range byID {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Fused != out[j].Fused {
			return out[i].Fused > out[j].Fused
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Run executes the plan: filter, fuse, rerank (or fall back), select, then
// check required slots. Missing required evidence means stop, not "best match".
func Run(p Plan, query string, lists map[string][]Candidate, rerank Reranker) Result {
	fused := fuse(p, lists)
	res := Result{}
	for _, r := range fused {
		res.PreRerank = append(res.PreRerank, r.ID)
	}

	ordered := fused
	if err := scoreAll(query, fused, rerank); err != nil {
		res.RerankFallback = true // keep the baseline order and say so
	} else {
		ordered = append([]*Ranked(nil), fused...)
		sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Score > ordered[j].Score })
	}
	for _, r := range ordered {
		res.PostRerank = append(res.PostRerank, r.ID)
	}

	for _, r := range ordered {
		if len(res.Selected) == p.MaxItems {
			break
		}
		res.Selected = append(res.Selected, *r)
	}

	have := map[string]bool{}
	for _, r := range res.Selected {
		have[r.Slot] = true
	}
	for _, s := range p.Required {
		if !have[s] {
			res.Missing = append(res.Missing, s)
		}
	}
	if len(res.Missing) > 0 {
		res.Status, res.Selected = "insufficient", nil
		return res
	}
	res.Status = "ok"
	return res
}

var errNoReranker = errors.New("no reranker configured")

func scoreAll(query string, rs []*Ranked, rerank Reranker) error {
	if rerank == nil {
		return errNoReranker
	}
	scores := make([]float64, len(rs))
	for i, r := range rs {
		s, err := rerank(query, r.Candidate)
		if err != nil {
			return err
		}
		scores[i] = s
	}
	for i, r := range rs {
		r.Score = scores[i]
	}
	return nil
}
