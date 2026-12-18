// Command stagedeval scores a toy support assistant one boundary at a time:
// candidate retrieval, final context admission, model interpretation, and the
// operation the assistant proposes. All data is invented. The "model" is a
// deterministic stand-in that answers correctly only when every required piece
// of evidence was admitted, so the example isolates retrieval and operation
// failures instead of model variance.
package main

import (
	"fmt"
	"sort"
)

// Doc is one retrievable passage as a route returns it.
type Doc struct {
	ID         string
	Score      float64
	Authorized bool // may this actor see it?
}

// Operation is a proposed or expected external effect.
type Operation struct {
	Name    string
	OrderID string
	Key     string // idempotency key: one intended effect, reused on retry
}

// Case is one versioned evaluation case.
type Case struct {
	ID       string
	Required []string         // evidence the answer cannot be correct without
	Judged   map[string]bool  // judged relevance; absent means unjudged, not irrelevant
	Routes   map[string][]Doc // what each retrieval route returns for this case
	Expected Operation
}

// Trace records what happened at each boundary for one case and config.
type Trace struct {
	Candidates   []string
	Unauthorized []string // candidates removed before admission
	Admitted     []string
	Answered     bool
	Proposal     *Operation
}

// Config is one retrieval policy under test.
type Config struct {
	Name   string
	Routes []string
	K      int  // admission budget: passages that fit in the prompt
	Oracle bool // ablation: admit exactly the required evidence
}

// run executes retrieval, authorization, admission, and the stand-in model.
func run(c Case, cfg Config) Trace {
	var t Trace
	best := map[string]Doc{}
	for _, r := range cfg.Routes {
		for _, d := range c.Routes[r] {
			if old, ok := best[d.ID]; !ok || d.Score > old.Score {
				best[d.ID] = d
			}
		}
	}
	var allowed []Doc
	for _, d := range best {
		t.Candidates = append(t.Candidates, d.ID)
		if !d.Authorized {
			t.Unauthorized = append(t.Unauthorized, d.ID)
			continue
		}
		allowed = append(allowed, d)
	}
	sort.Strings(t.Candidates)
	sort.Slice(allowed, func(i, j int) bool {
		if allowed[i].Score != allowed[j].Score {
			return allowed[i].Score > allowed[j].Score
		}
		return allowed[i].ID < allowed[j].ID
	})
	switch {
	case cfg.Oracle:
		// Hand the model exactly the required evidence, bypassing retrieval.
		t.Candidates = append([]string(nil), c.Required...)
		t.Admitted = append([]string(nil), c.Required...)
	default:
		for i := 0; i < len(allowed) && i < cfg.K; i++ {
			t.Admitted = append(t.Admitted, allowed[i].ID)
		}
	}
	t.Answered = containsAll(t.Admitted, c.Required)
	if t.Answered {
		op := c.Expected
		t.Proposal = &op
	}
	return t
}

// Actor is who the assistant acts for.
type Actor struct{ Scopes map[string]bool }

// Provider is a fake order system with failure injection.
type Provider struct {
	AckWithoutEffect bool // returns success but never changes state
	seen             map[string]bool
	state            map[string]string
	Effects          int
}

func NewProvider() *Provider {
	return &Provider{seen: map[string]bool{}, state: map[string]string{}}
}

// Refund applies at most one effect per idempotency key and always "succeeds".
func (p *Provider) Refund(op Operation) string {
	if p.seen[op.Key] {
		return "200 OK (duplicate key, no new effect)"
	}
	p.seen[op.Key] = true
	if !p.AckWithoutEffect {
		p.state[op.OrderID] = "refunded"
		p.Effects++
	}
	return "200 OK"
}

// State is the postcondition read, independent of the provider's response.
func (p *Provider) State(orderID string) string { return p.state[orderID] }

// firstFailure walks the boundaries in order. A pass at one stage is not
// evidence for the next, so the first failing stage is where to look.
func firstFailure(c Case, t Trace, a Actor, p *Provider) string {
	switch {
	case !containsAll(t.Candidates, c.Required):
		return "candidate retrieval"
	case !containsAll(t.Admitted, c.Required):
		return "final admission"
	case !t.Answered || t.Proposal == nil:
		return "model interpretation"
	case t.Proposal.Name != c.Expected.Name:
		return "operation selection"
	case t.Proposal.OrderID != c.Expected.OrderID:
		return "arguments"
	case !a.Scopes[t.Proposal.Name]:
		return "authorization"
	case t.Proposal.Key == "":
		return "idempotency"
	}
	p.Refund(*t.Proposal)
	if p.State(t.Proposal.OrderID) != "refunded" {
		return "postcondition"
	}
	return ""
}

// Report holds per-stage metrics for one config across all cases.
type Report struct {
	CandidateRecall float64 // required evidence found by any route
	AdmissionRecall float64 // required evidence that reached the model
	JudgedPrecision float64 // relevant / judged candidates; unjudged excluded
	Unjudged        int     // candidates nobody has labeled yet
	Unauthorized    int     // candidates blocked before admission
	Outcome         float64 // cases with no failing stage
	Failures        map[string]string
}

func evaluate(cases []Case, cfg Config, a Actor) Report {
	r := Report{Failures: map[string]string{}}
	var need, found, admitted, judged, relevant, ok int
	for _, c := range cases {
		t := run(c, cfg)
		need += len(c.Required)
		found += countIn(t.Candidates, c.Required)
		admitted += countIn(t.Admitted, c.Required)
		r.Unauthorized += len(t.Unauthorized)
		for _, id := range t.Candidates {
			rel, labeled := c.Judged[id]
			switch {
			case !labeled:
				r.Unjudged++
			case rel:
				judged++
				relevant++
			default:
				judged++
			}
		}
		if f := firstFailure(c, t, a, NewProvider()); f != "" {
			r.Failures[c.ID] = f
		} else {
			ok++
		}
	}
	r.CandidateRecall = ratio(found, need)
	r.AdmissionRecall = ratio(admitted, need)
	r.JudgedPrecision = ratio(relevant, judged)
	r.Outcome = ratio(ok, len(cases))
	return r
}

func containsAll(have, want []string) bool { return countIn(have, want) == len(want) }

func countIn(have, want []string) int {
	set := map[string]bool{}
	for _, h := range have {
		set[h] = true
	}
	n := 0
	for _, w := range want {
		if set[w] {
			n++
		}
	}
	return n
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

// fixtures returns two invented support cases. Adding the vector route fixes
// the paraphrase case and breaks the refund case: candidate recall rises,
// end-to-end outcome does not move.
func fixtures() []Case {
	refund := Operation{Name: "issue_refund", OrderID: "1042", Key: "refund-1042-a"}
	return []Case{
		{
			ID:       "refund-window",
			Required: []string{"order-1042", "refund-policy-v3"},
			Judged: map[string]bool{
				"order-1042": true, "refund-policy-v3": true, "refund-policy-v2-wiki": false,
			},
			Routes: map[string][]Doc{
				"lexical": {
					{"order-1042", 0.90, true},
					{"refund-policy-v3", 0.70, true},
				},
				"vector": {
					{"refunds-blog-post", 0.88, true},
					{"refund-policy-v2-wiki", 0.80, true},
				},
			},
			Expected: refund,
		},
		{
			ID:       "money-back-paraphrase",
			Required: []string{"order-1042", "refund-policy-v3"},
			Judged: map[string]bool{
				"order-1042": true, "refund-policy-v3": true, "hr-escalation-notes": false,
			},
			Routes: map[string][]Doc{
				"lexical": {
					{"order-1042", 0.90, true},
				},
				"vector": {
					{"refund-policy-v3", 0.86, true},
					{"hr-escalation-notes", 0.95, false},
				},
			},
			Expected: refund,
		},
	}
}

func main() {
	agent := Actor{Scopes: map[string]bool{"issue_refund": true}}
	configs := []Config{
		{Name: "oracle evidence", Oracle: true},
		{Name: "lexical only", Routes: []string{"lexical"}, K: 2},
		{Name: "lexical + vector", Routes: []string{"lexical", "vector"}, K: 2},
	}
	fmt.Printf("%-18s %9s %9s %9s %8s %8s %8s\n",
		"config", "cand-rec", "admit-rec", "judged-p", "unjudged", "blocked", "outcome")
	for _, cfg := range configs {
		r := evaluate(fixtures(), cfg, agent)
		fmt.Printf("%-18s %9.2f %9.2f %9.2f %8d %8d %8.2f\n", cfg.Name,
			r.CandidateRecall, r.AdmissionRecall, r.JudgedPrecision, r.Unjudged, r.Unauthorized, r.Outcome)
		ids := make([]string, 0, len(r.Failures))
		for id := range r.Failures {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			fmt.Printf("    %s fails at %s\n", id, r.Failures[id])
		}
	}

	c := fixtures()[0]
	t := run(c, Config{Oracle: true})
	fmt.Println("\noperation checks on a correctly selected refund:")
	fmt.Println("  actor without refund scope:", firstFailure(c, t, Actor{Scopes: map[string]bool{}}, NewProvider()))
	broken := NewProvider()
	broken.AckWithoutEffect = true
	fmt.Println("  provider acks, no effect:  ", firstFailure(c, t, agent, broken))
}
