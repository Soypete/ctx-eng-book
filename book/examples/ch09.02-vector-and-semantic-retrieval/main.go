// Command vector-retrieval shows dense retrieval as candidate generation:
// nearest neighbors are proposals that must pass scope filters and a
// canonical-source check before they reach a prompt.
//
// The vectors are hand-written stand-ins for an embedding model so the
// example runs offline and deterministically. All data is invented.
package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Chunk is one evidence-aligned unit in the vector index. The index holds a
// derived copy; DocID points back to the canonical source.
type Chunk struct {
	ID      string
	DocID   string
	Tenant  string
	Version string // product version the chunk documents
	Text    string
	Vec     []float64
}

// Index is a versioned retrieval system: the embedding model is part of its
// contract, not an implementation detail.
type Index struct {
	EmbeddingModel string
	Chunks         []Chunk
}

// Filter carries constraints known before similarity ranking.
type Filter struct {
	Tenant  string
	Version string
}

// Doc is the canonical record the index was built from.
type Doc struct {
	ID      string
	Deleted bool
}

// Candidate is a ranked chunk with its similarity score.
type Candidate struct {
	Chunk Chunk
	Score float64
}

var ErrModelMismatch = errors.New("query embedded with a different model than the index")

func normalize(v []float64) []float64 {
	var n float64
	for _, x := range v {
		n += x * x
	}
	n = math.Sqrt(n)
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = x / n
	}
	return out
}

func dot(a, b []float64) float64 {
	var s float64
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

// Search ranks chunks by cosine similarity. A nil filter ranks everything,
// which is the "similarity is enough" mistake the post argues against.
func (ix Index) Search(model string, q []float64, f *Filter, k int) ([]Candidate, error) {
	// The query and the index must come from the same embedding model.
	if model != ix.EmbeddingModel {
		return nil, ErrModelMismatch
	}
	qn := normalize(q)
	var cands []Candidate
	for _, c := range ix.Chunks {
		// Scope is metadata, applied before ranking, not hoped for in the vector.
		if f != nil && (c.Tenant != f.Tenant || c.Version != f.Version) {
			continue
		}
		cands = append(cands, Candidate{c, dot(normalize(c.Vec), qn)})
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].Score > cands[j].Score })
	if len(cands) > k {
		cands = cands[:k]
	}
	return cands, nil
}

// Hydrate resolves candidates against the canonical store, dropping any whose
// source is gone or was deleted after the index was built.
func Hydrate(cands []Candidate, docs map[string]Doc) []Candidate {
	var out []Candidate
	for _, c := range cands {
		d, ok := docs[c.Chunk.DocID]
		if !ok || d.Deleted {
			continue
		}
		out = append(out, c)
	}
	return out
}

// Vectors use three invented "concept" axes: [credentials, rotation, billing].
func demoIndex() (Index, map[string]Doc) {
	ix := Index{EmbeddingModel: "embed-v3", Chunks: []Chunk{
		{"c1", "acme-runbook", "acme", "v2", "Rotating API keys (v2): regenerate from Settings.", []float64{0.9, 0.9, 0.0}},
		{"c2", "globex-runbook", "globex", "v3", "Globex: cycle tokens via the admin CLI.", []float64{0.9, 0.85, 0.05}},
		{"c3", "acme-guide", "acme", "v3", "Replace a credential: issue a new secret, then revoke the old one.", []float64{0.8, 0.7, 0.1}},
		{"c4", "acme-old-faq", "acme", "v3", "Key rollover FAQ (withdrawn).", []float64{0.85, 0.75, 0.0}},
		{"c5", "acme-billing", "acme", "v3", "Update the card on file.", []float64{0.1, 0.0, 0.95}},
	}}
	docs := map[string]Doc{
		"acme-runbook":   {ID: "acme-runbook"},
		"globex-runbook": {ID: "globex-runbook"},
		"acme-guide":     {ID: "acme-guide"},
		"acme-old-faq":   {ID: "acme-old-faq", Deleted: true},
		"acme-billing":   {ID: "acme-billing"},
	}
	return ix, docs
}

func main() {
	ix, docs := demoIndex()
	q := []float64{0.9, 0.9, 0.0} // "How do I rotate my API key?" from an acme v3 user

	raw, _ := ix.Search("embed-v3", q, nil, 3)
	fmt.Println("similarity only:")
	for _, c := range raw {
		fmt.Printf("  %.3f %s/%s %s\n", c.Score, c.Chunk.Tenant, c.Chunk.Version, c.Chunk.Text)
	}

	scoped, _ := ix.Search("embed-v3", q, &Filter{Tenant: "acme", Version: "v3"}, 2)
	fmt.Println("scoped and hydrated:")
	for _, c := range Hydrate(scoped, docs) {
		fmt.Printf("  %.3f %s/%s %s\n", c.Score, c.Chunk.Tenant, c.Chunk.Version, c.Chunk.Text)
	}

	if _, err := ix.Search("embed-v4", q, nil, 3); err != nil {
		fmt.Println("model upgrade without reindex:", err)
	}
}
