// Command distillgate compares a teacher workflow, a distilled student, a
// small local model, and a narrow classifier against one system contract,
// then promotes the cheapest candidate that passes every required slice.
// All numbers are invented for illustration.
package main

import (
	"fmt"
	"math"
	"sort"
)

// SliceResult is a held-out evaluation result for one slice of traffic.
type SliceResult struct {
	Name      string
	Successes int
	Total     int
}

// Candidate is one deployable artifact measured as a complete workflow.
type Candidate struct {
	Name         string
	CostPerCall  float64 // illustrative dollars per call, including serving
	P95LatencyMS int
	Slices       []SliceResult
}

// Contract is the production system contract every candidate must meet.
type Contract struct {
	RequiredSlices  []string
	MinSliceSuccess float64
	MaxP95LatencyMS int
}

// Verdict records why a candidate passed or failed.
type Verdict struct {
	Candidate      string
	Pass           bool
	Pooled         float64
	CostPerSuccess float64
	Reasons        []string
}

// Pooled returns the success rate across all evaluated slices.
func Pooled(c Candidate) float64 {
	succ, total := 0, 0
	for _, s := range c.Slices {
		succ += s.Successes
		total += s.Total
	}
	if total == 0 {
		return 0
	}
	return float64(succ) / float64(total)
}

// Evaluate checks one candidate against the contract, slice by slice.
func Evaluate(c Candidate, k Contract) Verdict {
	v := Verdict{Candidate: c.Name, Pooled: Pooled(c), CostPerSuccess: math.Inf(1)}
	bySlice := map[string]SliceResult{}
	succ, total := 0, 0
	for _, s := range c.Slices {
		bySlice[s.Name] = s
		succ += s.Successes
		total += s.Total
	}
	for _, name := range k.RequiredSlices {
		s, ok := bySlice[name]
		if !ok || s.Total == 0 {
			// An unmeasured slice is an unsupported slice, not a pass.
			v.Reasons = append(v.Reasons, name+": not evaluated")
			continue
		}
		if rate := float64(s.Successes) / float64(s.Total); rate < k.MinSliceSuccess {
			v.Reasons = append(v.Reasons, fmt.Sprintf("%s: %.2f below floor", name, rate))
		}
	}
	if c.P95LatencyMS > k.MaxP95LatencyMS {
		v.Reasons = append(v.Reasons, fmt.Sprintf("p95 %dms over budget", c.P95LatencyMS))
	}
	if succ > 0 {
		v.CostPerSuccess = c.CostPerCall * float64(total) / float64(succ)
	}
	v.Pass = len(v.Reasons) == 0
	return v
}

// Choose promotes the passing candidate with the lowest cost per success.
// If nothing passes, it returns the fallback: keep the teacher workflow.
func Choose(cands []Candidate, k Contract, fallback string) (string, []Verdict) {
	verdicts := make([]Verdict, 0, len(cands))
	for _, c := range cands {
		verdicts = append(verdicts, Evaluate(c, k))
	}
	passing := []Verdict{}
	for _, v := range verdicts {
		if v.Pass {
			passing = append(passing, v)
		}
	}
	if len(passing) == 0 {
		return fallback, verdicts
	}
	sort.SliceStable(passing, func(i, j int) bool {
		return passing[i].CostPerSuccess < passing[j].CostPerSuccess
	})
	return passing[0].Candidate, verdicts
}

// Scenario returns the invented ticket-routing comparison used in the post.
func Scenario() ([]Candidate, Contract) {
	k := Contract{
		RequiredSlices:  []string{"english", "portuguese", "account-takeover"},
		MinSliceSuccess: 0.85,
		MaxP95LatencyMS: 3000,
	}
	cands := []Candidate{
		{Name: "teacher-workflow", CostPerCall: 0.040, P95LatencyMS: 2400, Slices: []SliceResult{
			{"english", 470, 500}, {"portuguese", 88, 100}, {"account-takeover", 18, 20}}},
		{Name: "distilled-student", CostPerCall: 0.004, P95LatencyMS: 400, Slices: []SliceResult{
			{"english", 498, 500}, {"portuguese", 61, 100}, {"account-takeover", 19, 20}}},
		{Name: "small-local-model", CostPerCall: 0.002, P95LatencyMS: 900, Slices: []SliceResult{
			{"english", 460, 500}, {"portuguese", 87, 100}}},
		{Name: "routing-classifier", CostPerCall: 0.0005, P95LatencyMS: 30, Slices: []SliceResult{
			{"english", 480, 500}, {"portuguese", 90, 100}, {"account-takeover", 17, 20}}},
	}
	return cands, k
}

func main() {
	cands, k := Scenario()
	chosen, verdicts := Choose(cands, k, "retain teacher-workflow")
	for _, v := range verdicts {
		status := "PASS"
		if !v.Pass {
			status = "FAIL"
		}
		fmt.Printf("%-20s pooled=%.3f cost/success=$%.4f %s %v\n",
			v.Candidate, v.Pooled, v.CostPerSuccess, status, v.Reasons)
	}
	fmt.Println("promote:", chosen)
}
