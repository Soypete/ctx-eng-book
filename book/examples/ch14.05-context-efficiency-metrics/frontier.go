// Package main compares context policies on a constrained frontier instead of
// a single efficiency score.
package main

import (
	"fmt"
	"sort"
)

// Measurement is one context policy measured on a versioned evaluation set.
// All values in this example are invented.
type Measurement struct {
	Policy          string
	SuccessRate     float64 // share of tasks meeting the success contract (higher is better)
	AuthzViolations int     // runs that used context the caller was not allowed to see
	P95LatencyMS    int     // tail latency for the whole run
	CostCents       float64 // model, retrieval, and tool spend per run
	InputTokens     int     // average input tokens per run
	ReviewMinutes   float64 // human review per run
}

// Constraints are the hard floors and ceilings for one task class.
type Constraints struct {
	MinSuccess         float64
	MaxAuthzViolations int
	MaxP95LatencyMS    int
}

// Infeasible reports the first hard constraint a measurement breaks, or "".
func Infeasible(m Measurement, c Constraints) string {
	switch {
	case m.AuthzViolations > c.MaxAuthzViolations:
		return "authorization"
	case m.P95LatencyMS > c.MaxP95LatencyMS:
		return "latency"
	case m.SuccessRate < c.MinSuccess:
		return "success"
	}
	return ""
}

// Dominates reports whether a is no worse than b on every dimension and
// strictly better on at least one.
func Dominates(a, b Measurement) bool {
	noWorse := a.SuccessRate >= b.SuccessRate &&
		a.AuthzViolations <= b.AuthzViolations &&
		a.P95LatencyMS <= b.P95LatencyMS &&
		a.CostCents <= b.CostCents &&
		a.InputTokens <= b.InputTokens &&
		a.ReviewMinutes <= b.ReviewMinutes
	better := a.SuccessRate > b.SuccessRate ||
		a.AuthzViolations < b.AuthzViolations ||
		a.P95LatencyMS < b.P95LatencyMS ||
		a.CostCents < b.CostCents ||
		a.InputTokens < b.InputTokens ||
		a.ReviewMinutes < b.ReviewMinutes
	return noWorse && better
}

// Frontier drops infeasible policies first, then dominated ones. It returns
// the remaining policies and the reason each other policy was removed.
func Frontier(ms []Measurement, c Constraints) ([]Measurement, map[string]string) {
	removed := map[string]string{}
	var feasible []Measurement
	for _, m := range ms {
		// Hard constraints are a gate, not a weight.
		if why := Infeasible(m, c); why != "" {
			removed[m.Policy] = "infeasible: " + why
			continue
		}
		feasible = append(feasible, m)
	}
	var front []Measurement
	for _, m := range feasible {
		dominated := false
		for _, other := range feasible {
			if Dominates(other, m) {
				removed[m.Policy] = "dominated by " + other.Policy
				dominated = true
				break
			}
		}
		if !dominated {
			front = append(front, m)
		}
	}
	sort.Slice(front, func(i, j int) bool { return front[i].CostCents < front[j].CostCents })
	return front, removed
}

// Choose applies the operational preference to the frontier: the lowest cost
// policy that survived. It returns "" when nothing is feasible.
func Choose(front []Measurement) string {
	if len(front) == 0 {
		return ""
	}
	return front[0].Policy // Frontier sorts by cost.
}

// WeightedScore is the anti-pattern: one undocumented number built from the
// dashboard's columns. It has no column for authorization.
func WeightedScore(m Measurement) float64 {
	return m.SuccessRate*100 -
		m.CostCents*10 -
		float64(m.InputTokens)/1000*2 -
		float64(m.P95LatencyMS)/1000*5 -
		m.ReviewMinutes*5
}

// BestByScore returns the policy with the highest weighted score.
func BestByScore(ms []Measurement) string {
	best, bestScore := "", 0.0
	for i, m := range ms {
		if s := WeightedScore(m); i == 0 || s > bestScore {
			best, bestScore = m.Policy, s
		}
	}
	return best
}

// Policies is an invented evaluation of four context policies for one
// support-answer task class.
var Policies = []Measurement{
	{"full-context", 0.94, 0, 2900, 3.1, 12000, 0.4},
	{"trimmed-prompt", 0.93, 3, 1800, 0.7, 3500, 0.9},
	{"scoped-retrieval", 0.95, 0, 2600, 1.6, 5200, 0.3},
	{"cached-summary", 0.90, 0, 1200, 0.9, 2800, 1.2},
}

func main() {
	c := Constraints{MinSuccess: 0.90, MaxAuthzViolations: 0, MaxP95LatencyMS: 3000}
	fmt.Println("weighted score picks:", BestByScore(Policies))

	front, removed := Frontier(Policies, c)
	for _, m := range Policies {
		if why, ok := removed[m.Policy]; ok {
			fmt.Printf("  %-17s %s\n", m.Policy, why)
		} else {
			fmt.Printf("  %-17s on the frontier\n", m.Policy)
		}
	}
	fmt.Println("frontier picks:", Choose(front))

	// Same measurements, stricter success floor: a new decision without
	// rerunning the evaluation.
	c.MinSuccess = 0.93
	front, _ = Frontier(Policies, c)
	fmt.Println("with a 0.93 success floor:", Choose(front))
}
