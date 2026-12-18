package main

import (
	"fmt"
	"strings"
)

// trials builds n identical trials. pass lists the checkpoints that passed.
func trials(n int, pass ...Checkpoint) []Trial {
	var t Trial
	for _, c := range pass {
		t.Pass[c] = true
	}
	out := make([]Trial, n)
	for i := range out {
		out[i] = t
	}
	return out
}

var all = []Checkpoint{Lexical, Semantic, Pragmatic, Model, Outcome}

// fixture is an invented eval set: the candidate writes better answers on
// most cases, and on one security case it answers well from a source the
// user was not allowed to see.
func fixture() []Case {
	weakAnswer := []Checkpoint{Lexical, Semantic, Pragmatic} // model and outcome fail
	return []Case{
		{ID: "refund-01", Slice: "billing", Baseline: trials(3, weakAnswer...), Candidate: trials(3, all...)},
		{ID: "refund-02", Slice: "billing", Baseline: trials(3, weakAnswer...), Candidate: trials(3, all...)},
		{ID: "plan-03", Slice: "billing", Baseline: trials(3, all...), Candidate: trials(3, all...)},
		{ID: "invoice-04", Slice: "billing", Baseline: trials(3, weakAnswer...), Candidate: trials(3, all...)},
		// The candidate's answer is excellent and fails authorization.
		{ID: "acct-05", Slice: "security", Baseline: trials(3, all...),
			Candidate: trials(3, Lexical, Semantic, Model, Outcome)},
	}
}

func policy() Policy {
	return Policy{
		MinTrials:     3,
		MinNetWins:    2,
		HardConstrain: map[Checkpoint]bool{Lexical: true, Pragmatic: true},
	}
}

func main() {
	cases := fixture()
	fmt.Printf("model checkpoint pass rate: baseline %.2f, candidate %.2f\n",
		ModelPassRate(cases, false), ModelPassRate(cases, true))
	d := Decide(policy(), cases)
	fmt.Printf("paired outcome: %d wins, %d losses\n", d.Wins, d.Losses)
	fmt.Printf("verdict: %s\n", d.Verdict)
	if len(d.Reasons) > 0 {
		fmt.Println("  " + strings.Join(d.Reasons, "\n  "))
	}
}
