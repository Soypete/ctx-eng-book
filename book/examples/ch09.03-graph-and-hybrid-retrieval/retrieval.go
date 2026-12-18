// Package main shows graph and hybrid retrieval as planned candidate
// generation: a typed, bounded graph traversal for relationship questions,
// text retrieval for wording questions, and Reciprocal Rank Fusion that keeps
// the lineage of every candidate. All data is invented; nothing calls a model.
package main

import (
	"sort"
	"strings"
)

// Edge is a typed relationship with the source that asserted it.
type Edge struct {
	From, To   string
	Rel        string // e.g. "depends_on", "mentions"
	Provenance string // where the edge came from
}

// Graph is a tiny in-memory edge list.
type Graph struct{ Edges []Edge }

// Candidate is one retrieval result plus the lineage needed to audit it.
type Candidate struct {
	ID      string         // canonical source or entity ID, used for dedup
	FoundBy map[string]int // retriever name -> 1-based rank in its list
	Path    []Edge         // graph path that produced it, if any
	Score   float64        // fused RRF score
}

// Principal decides what the caller may see. Authorization runs inside
// candidate generation, so a hidden node never takes a rank position.
type Principal func(id string) bool

// Dependents walks depends_on edges backwards from target: "who depends on X?"
// It follows only the allowed relation types, stops at maxDepth, and skips
// nodes the principal cannot see (and everything reachable only through them).
func (g Graph) Dependents(target string, rels map[string]bool, maxDepth int, can Principal) []Candidate {
	type item struct {
		id   string
		path []Edge
	}
	seen := map[string]bool{target: true}
	frontier := []item{{id: target}}
	var out []Candidate
	for depth := 0; depth < maxDepth && len(frontier) > 0; depth++ {
		var next []item
		for _, cur := range frontier {
			for _, e := range g.Edges {
				if e.To != cur.id || !rels[e.Rel] || seen[e.From] {
					continue
				}
				seen[e.From] = true
				if !can(e.From) {
					continue // authorization is part of generation, not cleanup
				}
				path := append(append([]Edge{}, cur.path...), e)
				out = append(out, Candidate{ID: e.From, Path: path})
				next = append(next, item{id: e.From, path: path})
			}
		}
		frontier = next
	}
	return out
}

// Ranked is one retriever's ordered output.
type Ranked struct {
	Name  string
	Items []Candidate
}

// Fuse combines ranked lists with Reciprocal Rank Fusion:
// score(d) = sum over lists of 1 / (k + rank). It uses rank positions, not raw
// scores, so BM25 and cosine numbers never have to be made comparable.
// Duplicates merge by canonical ID and keep every retriever's rank and path.
func Fuse(lists []Ranked, k float64) []Candidate {
	byID := map[string]*Candidate{}
	for _, l := range lists {
		for i, c := range l.Items {
			got, ok := byID[c.ID]
			if !ok {
				got = &Candidate{ID: c.ID, FoundBy: map[string]int{}}
				byID[c.ID] = got
			}
			got.FoundBy[l.Name] = i + 1
			got.Score += 1 / (k + float64(i+1))
			if got.Path == nil {
				got.Path = c.Path
			}
		}
	}
	out := make([]Candidate, 0, len(byID))
	for _, c := range byID {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Shape is the evidence the validated task needs.
type Shape string

const (
	Terms        Shape = "terms"        // wording or paraphrase
	Relationship Shape = "relationship" // an explicit path
	Mixed        Shape = "mixed"
)

// Plan picks candidate generators from the evidence shape instead of running
// every retriever on every request.
func Plan(s Shape) []string {
	switch s {
	case Terms:
		return []string{"lexical", "dense"}
	case Relationship:
		return []string{"graph"}
	default:
		return []string{"lexical", "dense", "graph"}
	}
}

// PathString renders a path for logs and for the context the model sees.
func PathString(p []Edge) string {
	parts := make([]string, 0, len(p))
	for i := len(p) - 1; i >= 0; i-- {
		parts = append(parts, p[i].From+" -"+p[i].Rel+"->")
	}
	if len(p) > 0 {
		parts = append(parts, p[0].To)
	}
	return strings.Join(parts, " ")
}
