// Command graphpilot runs a reversible knowledge-graph pilot: it scores an
// existing fixed-depth query and a graph projection on the same competency
// questions, then injects a source deletion to show what a stale projection
// costs before it is rebuilt. All services and dependencies are invented.
package main

import (
	"fmt"
	"sort"
)

// Edge says service From depends on service To. The source table is
// authoritative; the graph projection is a derived copy.
type Edge struct{ From, To string }

// Source is the authoritative dependency table.
type Source struct {
	Version int
	Edges   []Edge
}

// Delete removes a dependency and bumps the source version.
func (s *Source) Delete(e Edge) {
	kept := s.Edges[:0]
	for _, x := range s.Edges {
		if x != e {
			kept = append(kept, x)
		}
	}
	s.Edges = kept
	s.Version++
}

// Question is a competency question with a known answer set: which services
// are affected if Target changes?
type Question struct {
	Target string
	Want   []string
}

// Answerer answers a competency question and reports the source version it read.
type Answerer interface {
	Affected(target string) (services []string, version int)
}

// FixedJoin is the existing interface: a two-hop join against the live source.
type FixedJoin struct{ Src *Source }

func (f FixedJoin) Affected(target string) ([]string, int) {
	seen := map[string]bool{}
	for _, a := range f.Src.Edges {
		if a.To != target {
			continue
		}
		seen[a.From] = true
		for _, b := range f.Src.Edges {
			if b.To == a.From {
				seen[b.From] = true
			}
		}
	}
	return keys(seen), f.Src.Version
}

// Projection is the smallest graph pilot: a reverse adjacency list copied
// from the source at one version, traversed to any depth.
type Projection struct {
	version int
	rev     map[string][]string
}

// Build (or rebuild) the projection from the source of truth.
func Build(src *Source) *Projection {
	p := &Projection{version: src.Version, rev: map[string][]string{}}
	for _, e := range src.Edges {
		p.rev[e.To] = append(p.rev[e.To], e.From)
	}
	return p
}

func (p *Projection) Affected(target string) ([]string, int) {
	seen := map[string]bool{}
	queue := []string{target}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		for _, up := range p.rev[n] {
			if !seen[up] {
				seen[up] = true
				queue = append(queue, up)
			}
		}
	}
	return keys(seen), p.version
}

// Score is what the pilot measures for one answerer over the eval set.
type Score struct {
	Precision, Recall float64
	StaleAnswers      int // answers read from a version older than the source
}

// Evaluate scores an answerer on fixed competency questions.
func Evaluate(a Answerer, qs []Question, src *Source) Score {
	var tp, got, want, stale int
	for _, q := range qs {
		ans, v := a.Affected(q.Target)
		if v < src.Version {
			stale++
		}
		w := map[string]bool{}
		for _, s := range q.Want {
			w[s] = true
		}
		for _, s := range ans {
			if w[s] {
				tp++
			}
		}
		got += len(ans)
		want += len(q.Want)
	}
	return Score{ratio(tp, got), ratio(tp, want), stale}
}

// Decide adopts the graph only if it beats the baseline by a margin chosen
// before the pilot ran, and only if a rebuild after a source change restores
// fresh, equally good answers. Anything else keeps the existing interface.
func Decide(baseline, pilot, afterRebuild Score, minGain float64) string {
	if pilot.Recall-baseline.Recall < minGain {
		return "keep existing interface: graph does not earn its cost"
	}
	if afterRebuild.StaleAnswers > 0 || afterRebuild.Precision < pilot.Precision {
		return "keep existing interface: projection cannot be rebuilt reliably"
	}
	return "adopt graph projection with rebuild and correction controls"
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func ratio(n, d int) float64 {
	if d == 0 {
		return 1
	}
	return float64(n) / float64(d)
}

// Fixture: a dependency chain deeper than the existing join can see.
func fixture() *Source {
	return &Source{Version: 1, Edges: []Edge{
		{"checkout", "payments"},
		{"storefront", "checkout"},
		{"mobile-app", "storefront"},
		{"reports", "ledger"},
		{"payments", "ledger"},
	}}
}

func questions() []Question {
	return []Question{
		{"ledger", []string{"checkout", "mobile-app", "payments", "reports", "storefront"}},
		{"payments", []string{"checkout", "mobile-app", "storefront"}},
	}
}

func main() {
	src := fixture()
	qs := questions()
	graph := Build(src)

	baseline := Evaluate(FixedJoin{src}, qs, src)
	pilot := Evaluate(graph, qs, src)
	fmt.Printf("baseline (two-hop join): %+v\n", baseline)
	fmt.Printf("pilot (graph projection): %+v\n", pilot)

	// Inject a source correction: storefront no longer calls checkout.
	src.Delete(Edge{"storefront", "checkout"})
	after := []Question{
		{"ledger", []string{"checkout", "payments", "reports"}},
		{"payments", []string{"checkout"}},
	}
	stale := Evaluate(graph, after, src)
	fmt.Printf("stale projection after deletion: %+v\n", stale)

	graph = Build(src)
	rebuilt := Evaluate(graph, after, src)
	fmt.Printf("rebuilt projection: %+v\n", rebuilt)

	fmt.Println("decision:", Decide(baseline, pilot, rebuilt, 0.2))
}
