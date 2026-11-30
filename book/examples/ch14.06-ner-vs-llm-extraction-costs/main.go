package main

import "fmt"

// Invented candidates for one contract: supplier relations with evidence spans.
var (
	prompted = Candidate{
		Name: "prompted-llm", Contract: "supplier-relation/v3",
		Development: 2_000, InferencePerItem: 0.02,
		ReviewRate: 0.15, ReviewPerItem: 1.50, AcceptRate: 0.85,
		ErrorRate: 0.03, ErrorPerItem: 4, ChangeCost: 800,
	}
	trained = Candidate{
		Name: "trained-extractor", Contract: "supplier-relation/v3",
		Development: 8_000, Annotation: 12_000, InferencePerItem: 0.001,
		ReviewRate: 0.05, ReviewPerItem: 1.50, AcceptRate: 0.92,
		ErrorRate: 0.02, ErrorPerItem: 4, ChangeCost: 9_000,
	}
	cheapCall = Candidate{
		Name: "small-llm-no-review", Contract: "supplier-relation/v3",
		Development: 1_000, InferencePerItem: 0.002,
		ReviewRate: 0, AcceptRate: 0.60,
		ErrorRate: 0.20, ErrorPerItem: 4, ChangeCost: 800,
	}
)

func main() {
	horizons := []struct {
		label string
		h     Horizon
	}{
		{"pilot, schema still moving", Horizon{Volume: 20_000, Changes: 4}},
		{"stable, high volume", Horizon{Volume: 2_000_000, Changes: 1}},
	}
	for _, hz := range horizons {
		ranked, err := Rank([]Candidate{prompted, trained, cheapCall}, hz.h)
		if err != nil {
			panic(err)
		}
		fmt.Println(hz.label)
		for _, c := range ranked {
			fmt.Printf("  %-20s per call $%.3f  per accepted $%.3f\n", c.Name, c.PerCall(), c.PerAccepted(hz.h))
		}
	}
}
