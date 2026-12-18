package main

import "fmt"

// shared stage costs that do not differ between configurations (invented).
func withShared(m map[string]float64) map[string]float64 {
	m["ingest"], m["store"], m["serve"] = 100, 80, 60
	return m
}

// exampleRuns are four invented configurations evaluated on one evaluation set.
func exampleRuns() []Run {
	return []Run{
		{Name: "llm-every-document", Accepted: 1000,
			Costs:       withShared(map[string]float64{"extract": 900, "resolve": 120, "validate": 150, "maintain": 90}),
			SliceRecall: map[string]float64{"dates": 0.95, "relations": 0.91}},
		{Name: "small-model-batched", Accepted: 840,
			Costs:       withShared(map[string]float64{"extract": 200, "resolve": 600, "validate": 700, "maintain": 360}),
			SliceRecall: map[string]float64{"dates": 0.82, "relations": 0.86}},
		{Name: "rules-plus-llm-residual", Accepted: 980,
			Costs:       withShared(map[string]float64{"extract": 380, "resolve": 150, "validate": 200, "maintain": 110}),
			SliceRecall: map[string]float64{"dates": 0.96, "relations": 0.90}},
		{Name: "rules-only", Accepted: 700,
			Costs:       withShared(map[string]float64{"extract": 120, "resolve": 130, "validate": 160, "maintain": 100}),
			SliceRecall: map[string]float64{"dates": 0.97, "relations": 0.60}},
	}
}

var required = []Constraint{{Slice: "dates", Min: 0.90}, {Slice: "relations", Min: 0.88}}

func main() {
	runs := exampleRuns()
	for _, r := range runs {
		fmt.Printf("%-24s extract=%4.0f total=%5.0f accepted=%4d cost/accepted=%.2f\n",
			r.Name, r.Costs["extract"], r.Total(), r.Accepted, r.CostPerAccepted())
	}
	d := Decide(runs, required)
	fmt.Println("chosen:", d.Chosen)
	for _, r := range runs {
		if v, ok := d.Rejected[r.Name]; ok {
			fmt.Printf("rejected %s: %v\n", r.Name, v)
		}
	}
}
