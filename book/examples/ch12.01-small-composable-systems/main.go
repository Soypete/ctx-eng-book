// Command composable runs one retriever contract test against three
// implementations of the same Go interface. All three compile against
// Retriever; only the contract test shows which ones are replaceable.
//
// All documents and sources are invented.
package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Candidate is what a retriever hands to the next stage.
type Candidate struct {
	ID         string
	Source     string
	Score      float64 // contract: in [0,1], sorted descending
	Provenance string  // contract: non-empty (which index, which version)
}

// Request carries the query plus the scope and deadline the caller enforces.
type Request struct {
	Query          string
	AllowedSources map[string]bool
	Budget         time.Duration
}

// ErrDeadline is the contract's way to say "I did not finish searching".
var ErrDeadline = errors.New("retriever: deadline exceeded")

// Retriever is the interface every implementation satisfies. Matching it
// is necessary for replacement and nowhere near sufficient.
type Retriever interface {
	Name() string
	Retrieve(req Request) ([]Candidate, error)
}

type doc struct {
	ID, Source, Text string
}

var corpus = []doc{
	{"warranty-2026", "policies", "laptop warranty covers battery and screen for two years"},
	{"returns-2026", "policies", "returns accepted within thirty days with receipt"},
	{"ticket-8812", "support-notes", "customer asked about laptop battery warranty"},
	{"payroll-q3", "hr", "laptop stipend and payroll adjustments for q3"},
}

func words(s string) []string { return strings.Fields(strings.ToLower(s)) }

// lexical scores by the share of query terms a document contains.
type lexical struct{ latency time.Duration }

func (lexical) Name() string { return "lexical" }

func (l lexical) Retrieve(req Request) ([]Candidate, error) {
	if req.Budget < l.latency {
		return nil, ErrDeadline
	}
	q := words(req.Query)
	var out []Candidate
	for _, d := range corpus {
		if !req.AllowedSources[d.Source] {
			continue
		}
		text := " " + d.Text + " "
		hits := 0
		for _, w := range q {
			if strings.Contains(text, " "+w+" ") {
				hits++
			}
		}
		if hits > 0 {
			out = append(out, Candidate{d.ID, d.Source, float64(hits) / float64(len(q)), "lexical:index-v3"})
		}
	}
	sortDesc(out)
	return out, nil
}

// vectorIndex is a toy embedding search: bag-of-words vectors, raw dot
// product. search reports whether it finished inside the budget.
type vectorIndex struct{ latency time.Duration }

func vec(s string) map[string]float64 {
	v := map[string]float64{}
	for _, w := range words(s) {
		v[w]++
	}
	return v
}

func dot(a, b map[string]float64) float64 {
	var s float64
	for k, x := range a {
		s += x * b[k]
	}
	return s
}

func (ix vectorIndex) search(query string, budget time.Duration) (scores map[string]float64, complete bool) {
	if budget < ix.latency {
		return nil, false
	}
	q := vec(query)
	scores = map[string]float64{}
	for _, d := range corpus {
		if s := dot(q, vec(d.Text)); s > 0 {
			scores[d.ID] = s
		}
	}
	return scores, true
}

// vectorDropIn is the "it satisfies the interface, ship it" adapter.
type vectorDropIn struct{ ix vectorIndex }

func (vectorDropIn) Name() string { return "vector-drop-in" }

func (v vectorDropIn) Retrieve(req Request) ([]Candidate, error) {
	scores, _ := v.ix.search(req.Query, req.Budget) // ignores "complete"
	var out []Candidate
	for _, d := range corpus { // no scope filter: "the caller handles that"
		if s, ok := scores[d.ID]; ok {
			out = append(out, Candidate{d.ID, d.Source, s, "vector:emb-v1"}) // raw dot product
		}
	}
	sortDesc(out)
	return out, nil
}

// vectorContract is the same index behind an adapter that honors the contract.
type vectorContract struct{ ix vectorIndex }

func (vectorContract) Name() string { return "vector-contract" }

func (v vectorContract) Retrieve(req Request) ([]Candidate, error) {
	scores, complete := v.ix.search(req.Query, req.Budget)
	if !complete { // An unfinished search cannot establish absence.
		return nil, ErrDeadline
	}
	q := vec(req.Query)
	var out []Candidate
	for _, d := range corpus {
		s, ok := scores[d.ID]
		if !ok || !req.AllowedSources[d.Source] {
			continue
		}
		dv := vec(d.Text)
		cos := s / (math.Sqrt(dot(q, q)) * math.Sqrt(dot(dv, dv)))
		out = append(out, Candidate{d.ID, d.Source, cos, "vector:emb-v1"})
	}
	sortDesc(out)
	return out, nil
}

func sortDesc(c []Candidate) {
	sort.SliceStable(c, func(i, j int) bool { return c[i].Score > c[j].Score })
}

// Contract runs the same checks against any Retriever and returns every
// violation it finds. An empty result means the implementation is
// replaceable as far as these checks can tell.
func Contract(r Retriever) []string {
	var v []string
	req := Request{
		Query:          "laptop battery warranty",
		AllowedSources: map[string]bool{"policies": true, "support-notes": true},
		Budget:         50 * time.Millisecond,
	}
	got, err := r.Retrieve(req)
	if err != nil {
		v = append(v, fmt.Sprintf("in-budget request failed: %v", err))
	}
	for i, c := range got {
		if c.Score < 0 || c.Score > 1 {
			v = append(v, fmt.Sprintf("%s: score %.2f outside [0,1]", c.ID, c.Score))
		}
		if i > 0 && c.Score > got[i-1].Score {
			v = append(v, fmt.Sprintf("%s: results not sorted by score", c.ID))
		}
		if c.Provenance == "" {
			v = append(v, fmt.Sprintf("%s: missing provenance", c.ID))
		}
		if !req.AllowedSources[c.Source] {
			v = append(v, fmt.Sprintf("%s: source %q outside request scope", c.ID, c.Source))
		}
	}
	// A deadline miss must be an error. An empty list means
	// "searched everything in scope and found nothing", and the next
	// stage will tell the user exactly that.
	slow := req
	slow.Budget = time.Millisecond
	late, err := r.Retrieve(slow)
	if !errors.Is(err, ErrDeadline) {
		v = append(v, fmt.Sprintf("deadline miss returned %d candidates and err=%v, want ErrDeadline", len(late), err))
	}
	return v
}

func implementations() []Retriever {
	ix := vectorIndex{latency: 20 * time.Millisecond}
	return []Retriever{
		lexical{latency: 5 * time.Millisecond},
		vectorDropIn{ix},
		vectorContract{ix},
	}
}

func main() {
	for _, r := range implementations() {
		v := Contract(r)
		if len(v) == 0 {
			fmt.Printf("%-16s replaceable\n", r.Name())
			continue
		}
		fmt.Printf("%-16s %d violations\n", r.Name(), len(v))
		for _, msg := range v {
			fmt.Printf("  - %s\n", msg)
		}
	}
}
