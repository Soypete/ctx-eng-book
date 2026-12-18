// Package main shows why a ranked search result is a candidate, not an answer:
// a small BM25 index (lexical candidate generation) next to a tenant-scoped,
// versioned entitlement lookup (authoritative relational state).
package main

import (
	"errors"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ---------- Routing ----------

// Route names the primitive an information need is sent to.
type Route string

const (
	RouteLookup  Route = "relational lookup" // exact identifier or current authority
	RouteLexical Route = "lexical search"    // literal terms, codes, rare names
	RouteDense   Route = "dense search"      // paraphrase or conceptual similarity
)

// Need is an information need as the application sees it. AccountID comes
// from authenticated task state, never from text the model produced.
type Need struct {
	Text      string
	AccountID string // set when the task is about one known record
	Attribute string // e.g. "tier": a fact the system of record owns
}

var codeLike = regexp.MustCompile(`\b[A-Z]{2,}-\d+\b`)

// Classify routes the need before any retriever runs.
func Classify(n Need) Route {
	switch {
	case n.AccountID != "" && n.Attribute != "":
		return RouteLookup // authority question: never rank for it
	case codeLike.MatchString(n.Text) || strings.Contains(n.Text, `"`):
		return RouteLexical // the spelling matters
	default:
		return RouteDense
	}
}

// ---------- Lexical candidate generation (BM25) ----------

// Doc is a searchable document. Codes is a keyword field: stored raw, not analyzed.
type Doc struct {
	ID    string
	Text  string
	Codes []string
}

// Hit is a ranked candidate. Score is BM25 and means "relevant to these terms",
// nothing about truth, freshness, or authority.
type Hit struct {
	ID    string
	Score float64
}

// Analyze is the analyzer: lowercase and split on anything that is not a
// letter or digit. "ERR-4012" becomes ["err", "4012"].
func Analyze(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
}

// Index is an in-memory inverted index with BM25 scoring.
type Index struct {
	docs   []Doc
	terms  []map[string]int // term frequencies per doc
	lens   []int
	df     map[string]int
	avgLen float64
}

// NewIndex analyzes and indexes docs.
func NewIndex(docs []Doc) *Index {
	ix := &Index{docs: docs, df: map[string]int{}}
	total := 0
	for _, d := range docs {
		tf := map[string]int{}
		toks := Analyze(d.Text)
		for _, t := range toks {
			tf[t]++
		}
		for t := range tf {
			ix.df[t]++
		}
		ix.terms = append(ix.terms, tf)
		ix.lens = append(ix.lens, len(toks))
		total += len(toks)
	}
	ix.avgLen = float64(total) / float64(len(docs))
	return ix
}

// Search ranks documents for the analyzed query with BM25 (k1=1.2, b=0.75).
func (ix *Index) Search(q string) []Hit {
	const k1, b = 1.2, 0.75
	n := float64(len(ix.docs))
	var hits []Hit
	for i, d := range ix.docs {
		score := 0.0
		for _, t := range Analyze(q) {
			f := float64(ix.terms[i][t])
			if f == 0 {
				continue
			}
			df := float64(ix.df[t])
			idf := math.Log(1 + (n-df+0.5)/(df+0.5))
			norm := k1 * (1 - b + b*float64(ix.lens[i])/ix.avgLen)
			score += idf * f * (k1 + 1) / (f + norm)
		}
		if score > 0 {
			hits = append(hits, Hit{d.ID, score})
		}
	}
	sort.Slice(hits, func(a, c int) bool { return hits[a].Score > hits[c].Score })
	return hits
}

// ExactCode filters on the raw keyword field. Use this, not ranking, when the
// exact string is the requirement.
func (ix *Index) ExactCode(code string) []string {
	var ids []string
	for _, d := range ix.docs {
		for _, c := range d.Codes {
			if c == code {
				ids = append(ids, d.ID)
			}
		}
	}
	return ids
}

// ---------- Authoritative relational lookup ----------

// Entitlement is one version of an account's tier in the system of record.
type Entitlement struct {
	TenantID    string
	AccountID   string
	Tier        string
	EffectiveAt time.Time
	Version     int
}

// ErrNotFound means the scoped record does not exist. It is an answer, not a
// cue to fall back to search.
var ErrNotFound = errors.New("entitlement not found")

// Store stands in for the account_entitlement table.
type Store struct{ Rows []Entitlement }

// TierAsOf mirrors:
//
//	SELECT tier, effective_at, version FROM account_entitlement
//	WHERE tenant_id = $1 AND account_id = $2 AND effective_at <= $3
//	ORDER BY effective_at DESC LIMIT 1;
func (s Store) TierAsOf(tenant, account string, asOf time.Time) (Entitlement, error) {
	var best *Entitlement
	for i, r := range s.Rows {
		if r.TenantID != tenant || r.AccountID != account || r.EffectiveAt.After(asOf) {
			continue // scope and effective time are part of the query, not a post-filter
		}
		if best == nil || r.EffectiveAt.After(best.EffectiveAt) {
			best = &s.Rows[i]
		}
	}
	if best == nil {
		return Entitlement{}, ErrNotFound
	}
	return *best, nil
}
