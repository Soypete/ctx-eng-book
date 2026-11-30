// Command diagnose runs a reproduced failure through controlled ablations:
// change one boundary at a time, record each run, and only blame the model
// after the system boundaries have been tested.
//
// The models, documents, and questions are invented fakes. Nothing here calls
// a real model; the point is the experiment bookkeeping and its ordering.
package main

import (
	"fmt"
	"strings"
)

// Doc is one retrieved record. Version distinguishes a stale copy from the
// current, authoritative one.
type Doc struct {
	Key     string
	Version int
	Value   int
}

// Question is one evaluation case. Want is the expected answer the evaluator
// checks; Keys are the facts the answer depends on.
type Question struct {
	ID   string
	Keys []string
	Want int
}

// Model answers a question from the context it is given.
type Model func(q Question, docs []Doc) int

// Run is everything that varies between experiments: how context is
// assembled and which model reads it.
type Run struct {
	Name    string
	Context func(q Question) []Doc
	Model   Model
}

// Intervention changes exactly one boundary of the baseline run.
type Intervention struct {
	Boundary string // which part of the system this tests
	Change   string // what was swapped, in words an operator can audit
	Apply    func(Run) Run
}

// Experiment is one line of the run manifest.
type Experiment struct {
	Boundary string
	Change   string
	PassRate float64
	Passed   bool
}

// Report is the full diagnosis.
type Report struct {
	Baseline    float64
	Experiments []Experiment
	Verdict     string
}

// passRate scores a run against the evaluation set.
func passRate(r Run, qs []Question) float64 {
	if len(qs) == 0 {
		return 0
	}
	ok := 0
	for _, q := range qs {
		if r.Model(q, r.Context(q)) == q.Want {
			ok++
		}
	}
	return float64(ok) / float64(len(qs))
}

// Diagnose applies each intervention to the baseline alone, in order.
// System interventions come before the model comparison, so the first
// passing boundary is the one to fix. A model swap that also passes does
// not override an earlier system finding.
func Diagnose(base Run, system []Intervention, model Intervention, qs []Question, threshold float64) Report {
	rep := Report{Baseline: passRate(base, qs)}
	if rep.Baseline >= threshold {
		rep.Verdict = "no stable failure: baseline meets threshold"
		return rep
	}
	for _, iv := range append(append([]Intervention{}, system...), model) {
		rate := passRate(iv.Apply(base), qs)
		rep.Experiments = append(rep.Experiments, Experiment{iv.Boundary, iv.Change, rate, rate >= threshold})
	}
	// System boundaries are tried before the model comparison,
	// so a model swap that also passes cannot override them.
	for _, e := range rep.Experiments[:len(system)] {
		if e.Passed {
			rep.Verdict = "fix the system boundary: " + e.Boundary
			return rep
		}
	}
	if rep.Experiments[len(system)].Passed {
		rep.Verdict = "possible model capability problem: compare models or adapt"
		return rep
	}
	rep.Verdict = "nothing passed: suspect the task definition or the evaluator"
	return rep
}

// --- invented fixtures ---------------------------------------------------

// current is the authoritative store: one current Doc per key.
var current = map[string]Doc{
	"refund_limit":  {Key: "refund_limit", Version: 2, Value: 500},
	"shipping_fee":  {Key: "shipping_fee", Version: 3, Value: 12},
	"restock_fee":   {Key: "restock_fee", Version: 1, Value: 20},
	"loyalty_bonus": {Key: "loyalty_bonus", Version: 4, Value: 40},
}

// stale holds superseded copies that a lexical index still returns.
var stale = map[string]Doc{
	"refund_limit": {Key: "refund_limit", Version: 1, Value: 250},
	"shipping_fee": {Key: "shipping_fee", Version: 2, Value: 9},
}

// rankedRetrieval returns stale copies first, then the current record:
// the passage is present but buried.
func rankedRetrieval(q Question) []Doc {
	var docs []Doc
	for _, k := range q.Keys {
		if d, ok := stale[k]; ok {
			docs = append(docs, d)
		}
		docs = append(docs, current[k])
	}
	return docs
}

// authoritativeOnly supplies the short, authoritative passages directly.
func authoritativeOnly(q Question) []Doc {
	var docs []Doc
	for _, k := range q.Keys {
		docs = append(docs, current[k])
	}
	return docs
}

// smallModel trusts the first matching doc and answers only the first key.
func smallModel(q Question, docs []Doc) int {
	for _, d := range docs {
		if d.Key == q.Keys[0] {
			return d.Value
		}
	}
	return 0
}

// largerModel prefers the newest version of each key and combines them.
func largerModel(q Question, docs []Doc) int {
	sum := 0
	for _, k := range q.Keys {
		best := Doc{Version: -1}
		for _, d := range docs {
			if d.Key == k && d.Version > best.Version {
				best = d
			}
		}
		sum += best.Value
	}
	return sum
}

func baseline() Run {
	return Run{Name: "baseline", Context: rankedRetrieval, Model: smallModel}
}

func directPassage() Intervention {
	return Intervention{
		Boundary: "retrieval and assembly",
		Change:   "supply the authoritative passage directly",
		Apply:    func(r Run) Run { r.Context = authoritativeOnly; return r },
	}
}

func compareModel() Intervention {
	return Intervention{
		Boundary: "model",
		Change:   "same context, larger model",
		Apply:    func(r Run) Run { r.Model = largerModel; return r },
	}
}

func printReport(title string, rep Report) {
	fmt.Println(title)
	fmt.Printf("  baseline pass rate: %.2f\n", rep.Baseline)
	for _, e := range rep.Experiments {
		fmt.Printf("  %-24s %-44s %.2f pass=%v\n", e.Boundary, e.Change, e.PassRate, e.Passed)
	}
	fmt.Println("  verdict:", rep.Verdict)
	fmt.Println(strings.Repeat("-", 60))
}

func main() {
	sys := []Intervention{directPassage()}

	buried := []Question{
		{ID: "q1", Keys: []string{"refund_limit"}, Want: 500},
		{ID: "q2", Keys: []string{"shipping_fee"}, Want: 12},
	}
	printReport("buried passage", Diagnose(baseline(), sys, compareModel(), buried, 0.9))

	combine := []Question{
		{ID: "q3", Keys: []string{"restock_fee", "loyalty_bonus"}, Want: 60},
		{ID: "q4", Keys: []string{"loyalty_bonus", "restock_fee"}, Want: 60},
	}
	printReport("combining two facts", Diagnose(baseline(), sys, compareModel(), combine, 0.9))
}
