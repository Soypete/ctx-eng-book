// Command necessaryaccess measures necessary-access precision: of the items a
// retriever put into context, how many were both authorized and needed by a
// reviewed task plan. Unauthorized inclusion is reported on its own line so it
// can never hide inside a precision score.
package main

import (
	"fmt"
	"sort"
)

// Item is one unit of context: a field of a row, e.g. "order/1042#total".
type Item string

// Policy is what the actor may read. It is an authorization decision.
type Policy struct {
	Allowed map[Item]bool
}

// TaskPlan is a reviewed, versioned statement of what this task needs.
type TaskPlan struct {
	Version  string
	Required map[Item]bool
}

// Report keeps minimization, sufficiency, and security as separate numbers.
type Report struct {
	Included            int
	NecessaryAuthorized int
	Unauthorized        []Item
	MissingRequired     []Item
	Precision           float64 // necessary and authorized / included
	Coverage            float64 // required items present / required items
}

// Gate drops anything the policy does not allow, even if the task wants it.
func Gate(p Policy, candidates []Item) []Item {
	var out []Item
	for _, it := range candidates {
		if p.Allowed[it] {
			out = append(out, it)
		}
	}
	return out
}

// Project keeps only the items the task plan declares.
func Project(plan TaskPlan, candidates []Item) []Item {
	var out []Item
	for _, it := range candidates {
		if plan.Required[it] {
			out = append(out, it)
		}
	}
	return out
}

// Evaluate scores what was actually included in context.
func Evaluate(p Policy, plan TaskPlan, included []Item) Report {
	r := Report{Included: len(included)}
	present := map[Item]bool{}
	for _, it := range included {
		present[it] = true
		switch {
		case !p.Allowed[it]:
			r.Unauthorized = append(r.Unauthorized, it)
		case plan.Required[it]:
			r.NecessaryAuthorized++
		}
	}
	for it := range plan.Required {
		if !present[it] {
			r.MissingRequired = append(r.MissingRequired, it)
		}
	}
	sort.Slice(r.MissingRequired, func(i, j int) bool { return r.MissingRequired[i] < r.MissingRequired[j] })
	if r.Included > 0 {
		r.Precision = float64(r.NecessaryAuthorized) / float64(r.Included)
	}
	if n := len(plan.Required); n > 0 {
		r.Coverage = float64(n-len(r.MissingRequired)) / float64(n)
	}
	return r
}

// fixture builds an invented customer table: 50 orders, 4 fields each, all
// readable by the support role. The task needs the totals of 3 recent orders.
func fixture() (Policy, TaskPlan, []Item) {
	p := Policy{Allowed: map[Item]bool{}}
	var selectStar []Item
	for i := 1001; i <= 1050; i++ {
		for _, f := range []string{"total", "status", "address", "card_last4"} {
			it := Item(fmt.Sprintf("order/%d#%s", i, f))
			p.Allowed[it] = true
			selectStar = append(selectStar, it)
		}
	}
	plan := TaskPlan{Version: "refund-check/v3", Required: map[Item]bool{
		"order/1048#total": true, "order/1049#total": true, "order/1050#total": true,
	}}
	return p, plan, selectStar
}

func show(name string, r Report) {
	fmt.Printf("%-14s included=%3d precision=%.3f coverage=%.2f unauthorized=%d\n",
		name, r.Included, r.Precision, r.Coverage, len(r.Unauthorized))
}

func main() {
	p, plan, selectStar := fixture()
	show("select-star", Evaluate(p, plan, Gate(p, selectStar)))
	show("plan-bounded", Evaluate(p, plan, Project(plan, Gate(p, selectStar))))
	show("starved", Evaluate(p, plan, []Item{"order/1050#total"}))
}
