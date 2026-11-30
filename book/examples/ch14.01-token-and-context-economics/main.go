package main

import "fmt"

// Invented rates and an invented workload of ten tasks per policy.
var rates = Rates{
	Version:        "example-2027-03",
	InputPerToken:  3.0 / 1_000_000,
	OutputPerToken: 15.0 / 1_000_000,
	ReviewPerCase:  4.00,
}

// workload builds n runs of the same size; the first failures runs fail
// validation and go to human review, which resolves them.
func workload(policy string, n, inTok, outTok, failures int) []Run {
	runs := make([]Run, 0, n)
	for i := 0; i < n; i++ {
		failed := i < failures
		runs = append(runs, Run{
			Task:         fmt.Sprintf("%s-%02d", policy, i),
			InputTokens:  inTok,
			OutputTokens: outTok,
			Reviewed:     failed,
			Success:      true, // review still reaches a correct outcome
		})
	}
	return runs
}

// Lean drops the evidence the task needs; Full admits it.
func leanRuns() []Run { return workload("lean", 10, 1_500, 300, 4) }
func fullRuns() []Run { return workload("full", 10, 6_000, 300, 1) }

func main() {
	for _, p := range []struct {
		name string
		runs []Run
	}{{"lean", leanRuns()}, {"full", fullRuns()}} {
		perSuccess, err := CostPerSuccess(p.runs, rates)
		if err != nil {
			fmt.Println(p.name, err)
			continue
		}
		fmt.Printf("%-4s  per call $%.4f  per success $%.4f  (rates %s)\n",
			p.name, MeanCallCost(p.runs, rates), perSuccess, rates.Version)
	}

	items := []Item{
		{"instructions", 800, true},
		{"refund policy", 1_200, true},
		{"order record", 600, true},
		{"chat history", 5_000, false},
		{"similar tickets", 900, false},
	}
	admitted, dropped, err := Admit(items, Budget{Window: 8_000, OutputReserve: 1_000})
	fmt.Println("admitted:", names(admitted))
	fmt.Println("dropped: ", names(dropped), "err:", err)

	_, _, err = Admit(items, Budget{Window: 3_000, OutputReserve: 1_000})
	fmt.Println("small window:", err)
}

func names(items []Item) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Name)
	}
	return out
}
