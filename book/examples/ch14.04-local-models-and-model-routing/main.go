// Command routing demonstrates a model cascade that is observable: an
// eligibility check runs before any model sees the task, every route is tested
// by an acceptance check the host owns, failed attempts escalate with the
// original evidence, and cost is reported per successful outcome.
//
// The "models" are fake functions and every cost is invented. Nothing here
// calls a real model.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

// Task is one extraction request plus the metadata the router may see.
type Task struct {
	ID        string
	Slice     string // e.g. "english", "rare-language"
	Protected bool   // carries context that must stay on approved infrastructure
	Input     string
}

// Output is what a model returns. SelfConfidence is the model's own claim
// about its answer; the router never accepts on it alone.
type Output struct {
	InvoiceID      string
	Total          string
	SelfConfidence float64
}

// Endpoint is one route: a local model or an API model.
type Endpoint struct {
	Name            string
	AllowsProtected bool    // eligible for protected context (residency, contract)
	CostPerCall     float64 // invented lifecycle cost per call, not token price
	Run             func(Task) Output
}

// Attempt records one call: which route, whether it passed, and why not.
type Attempt struct {
	Endpoint string
	Accepted bool
	Failure  string
	Cost     float64
}

// Record is the per-task trace that makes routing observable.
type Record struct {
	TaskID   string
	Slice    string
	Attempts []Attempt
	Outcome  string // "accepted", "failed", "ineligible"
	Output   Output
}

// Accept is the host's acceptance test: typed fields that can be checked
// without asking the model whether it is right.
func Accept(o Output) error {
	if o.InvoiceID == "" {
		return errors.New("missing invoice_id")
	}
	if _, err := strconv.ParseFloat(o.Total, 64); err != nil {
		return fmt.Errorf("total %q is not a number", o.Total)
	}
	return nil
}

// Eligible filters routes before any model sees the task: protected context
// never reaches an endpoint that is not approved to process it.
func Eligible(t Task, chain []Endpoint) []Endpoint {
	var ok []Endpoint
	for _, e := range chain {
		if t.Protected && !e.AllowsProtected {
			continue
		}
		ok = append(ok, e)
	}
	return ok
}

// Route runs a cascade over the eligible endpoints in order, cheapest first.
func Route(t Task, chain []Endpoint) Record {
	rec := Record{TaskID: t.ID, Slice: t.Slice, Outcome: "failed"}
	routes := Eligible(t, chain) // drop endpoints not approved for this task
	if len(routes) == 0 {
		rec.Outcome = "ineligible" // fail closed; no model was called
		return rec
	}
	for _, e := range routes {
		out := e.Run(t) // always the original task, never the last answer
		err := Accept(out)
		a := Attempt{Endpoint: e.Name, Accepted: err == nil, Cost: e.CostPerCall}
		if err != nil {
			a.Failure = err.Error() // recorded before escalating
		}
		rec.Attempts = append(rec.Attempts, a)
		if err == nil {
			rec.Outcome, rec.Output = "accepted", out
			return rec
		}
	}
	return rec // every eligible route failed acceptance
}

// Stats summarizes records the way a router dashboard should.
type Stats struct {
	Tasks, Successes, Escalations int
	TotalCost                     float64
}

func Summarize(recs []Record) Stats {
	var s Stats
	for _, r := range recs {
		s.Tasks++
		if r.Outcome == "accepted" {
			s.Successes++
		}
		if len(r.Attempts) > 1 {
			s.Escalations++
		}
		for _, a := range r.Attempts {
			s.TotalCost += a.Cost
		}
	}
	return s
}

// CostPerSuccess is total spend, including failed and escalated attempts,
// divided by accepted outcomes.
func (s Stats) CostPerSuccess() float64 {
	if s.Successes == 0 {
		return 0
	}
	return s.TotalCost / float64(s.Successes)
}

// Fake models. The local model is fine on English invoices and malformed on a
// rare-language slice, while reporting high confidence either way.
func localModel(t Task) Output {
	if t.Slice == "rare-language" {
		return Output{InvoiceID: "", Total: "about forty", SelfConfidence: 0.97}
	}
	return Output{InvoiceID: "INV-" + t.ID, Total: "40.00", SelfConfidence: 0.95}
}

func apiModel(t Task) Output {
	return Output{InvoiceID: "INV-" + t.ID, Total: "40.00", SelfConfidence: 0.9}
}

var (
	local = Endpoint{Name: "local-q4", AllowsProtected: true, CostPerCall: 1, Run: localModel}
	api   = Endpoint{Name: "api-large", AllowsProtected: false, CostPerCall: 3, Run: apiModel}
)

// workload builds an invented batch: n English tasks and m rare-language tasks.
func workload(n, m int) []Task {
	var ts []Task
	for i := 0; i < n; i++ {
		ts = append(ts, Task{ID: fmt.Sprintf("e%d", i), Slice: "english", Input: "invoice text"})
	}
	for i := 0; i < m; i++ {
		ts = append(ts, Task{ID: fmt.Sprintf("r%d", i), Slice: "rare-language", Input: "invoice text"})
	}
	return ts
}

func run(ts []Task, chain []Endpoint) Stats {
	var recs []Record
	for _, t := range ts {
		recs = append(recs, Route(t, chain))
	}
	return Summarize(recs)
}

func main() {
	for _, mix := range []struct {
		name string
		n, m int
	}{{"mostly english", 9, 1}, {"mostly rare-language", 2, 8}} {
		ts := workload(mix.n, mix.m)
		cascade := run(ts, []Endpoint{local, api})
		baseline := run(ts, []Endpoint{api})
		fmt.Printf("%s: cascade cost/success=%.2f escalations=%d | api-only cost/success=%.2f\n",
			mix.name, cascade.CostPerSuccess(), cascade.Escalations, baseline.CostPerSuccess())
	}
	protected := Route(Task{ID: "p1", Slice: "rare-language", Protected: true}, []Endpoint{local, api})
	fmt.Printf("protected rare-language task: outcome=%s attempts=%d\n", protected.Outcome, len(protected.Attempts))
}
