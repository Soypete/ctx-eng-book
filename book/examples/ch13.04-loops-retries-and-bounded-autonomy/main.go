package main

import "fmt"

// The demo replays the post's opening failure: the model keeps proposing the
// same invalid call and says it has fixed the problem each time.
func main() {
	p := Policy{
		Required:         []string{"order_id", "refund_amount"},
		MaxSteps:         50,
		NoProgressWindow: 3,
		MaxTransient:     2,
		Budget:           10_000,
	}
	stuck := func(r *Run) Step {
		if r.Steps == 0 {
			return Step{Outcome: Success, Filled: []string{"order_id"}, Cost: 400}
		}
		return Step{Outcome: Invalid, ClaimsDone: true, Cost: 400}
	}
	r := Execute(p, stuck)
	fmt.Printf("state=%s steps=%d spent=%d filled=%v\n", r.State, r.Steps, r.Spent, r.Filled)
	for _, rec := range r.Log {
		fmt.Printf("  step %d outcome=%s progress=%v\n", rec.Step, rec.Outcome, rec.Progress)
	}
}
