package main

import "testing"

func TestVerifyCallCanLowerExpectedCost(t *testing.T) {
	oneShot := Workflow{Steps: []Step{{"generate", 10, 1}}, ExpectedRecovery: 20, ExpectedHumanReview: 6}
	verified := Workflow{Steps: []Step{{"generate", 10, 1}, {"verify", 4, 1}}, ExpectedRecovery: 3, ExpectedHumanReview: 0.9}
	if got, want := ExpectedRunCost(oneShot), 36.0; got != want {
		t.Fatalf("one-shot cost = %v, want %v", got, want)
	}
	if ExpectedRunCost(verified) >= ExpectedRunCost(oneShot) {
		t.Fatal("a second call that cuts recovery should be cheaper per run in this scenario")
	}
}

func TestExtraCallIsNotFreeWhenItBuysNothing(t *testing.T) {
	oneShot := Workflow{Steps: []Step{{"generate", 10, 1}}, ExpectedRecovery: 3}
	loop := Workflow{Steps: []Step{{"generate", 10, 2.5}}, ExpectedRecovery: 3}
	if ExpectedRunCost(loop) <= ExpectedRunCost(oneShot) {
		t.Fatal("iterations that do not reduce recovery must cost more")
	}
}

func TestLoopStopsOnRepeatedObservation(t *testing.T) {
	calls := 0
	out := RunBounded(10, func(Observation) Observation {
		calls++
		return Observation{Defect: "undefined: parseConfig"}
	})
	if out.State != "no_progress" || calls != 2 {
		t.Fatalf("got %s after %d calls, want no_progress after 2", out.State, calls)
	}
}

func TestLoopStopsOnVagueFailure(t *testing.T) {
	out := RunBounded(10, func(Observation) Observation { return Observation{} })
	if out.State != "no_progress" || out.Attempts != 1 {
		t.Fatalf("got %+v, want no_progress after 1", out)
	}
}

func TestLoopContinuesWhileObservationsChange(t *testing.T) {
	defects := []string{"undefined: parseConfig", "missing return", ""}
	out := RunBounded(5, func(prev Observation) Observation {
		switch prev.Defect {
		case "":
			return Observation{Defect: defects[0]}
		case defects[0]:
			return Observation{Defect: defects[1]}
		default:
			return Observation{Pass: true}
		}
	})
	if out.State != "passed" || out.Attempts != 3 {
		t.Fatalf("got %+v, want passed after 3", out)
	}
}

func TestLoopRespectsBudget(t *testing.T) {
	n := 0
	out := RunBounded(3, func(Observation) Observation {
		n++
		return Observation{Defect: string(rune('a' + n))}
	})
	if out.State != "budget_exhausted" || n != 3 {
		t.Fatalf("got %+v after %d calls, want budget_exhausted after 3", out, n)
	}
}

func TestMergeRejectsUnsourcedAndSurfacesConflicts(t *testing.T) {
	accepted, rejected, conflicts := Merge([]Finding{
		{Worker: "a", Claim: "dep:license", Value: "MIT", Evidence: "LICENSE@v1.2"},
		{Worker: "b", Claim: "dep:license", Value: "GPL-3.0", Evidence: "go.sum note"},
		{Worker: "c", Claim: "dep:license", Value: "MIT", Evidence: "LICENSE@v1.2"},
		{Worker: "d", Claim: "dep:cve", Value: "none", Evidence: ""},
		{Worker: "e", Claim: "dep:owner", Value: "platform", Evidence: "CODEOWNERS"},
		{Worker: "f", Claim: "dep:size", Failed: true, Evidence: "timeout"},
	})
	if len(rejected) != 2 {
		t.Fatalf("rejected %d findings, want 2 (unsourced and failed)", len(rejected))
	}
	// Two workers agree on MIT, but a sourced disagreement is still a conflict:
	// the parent reconciles on evidence, not on a 2-to-1 vote.
	if len(conflicts) != 1 || conflicts[0] != "dep:license" {
		t.Fatalf("conflicts = %v, want [dep:license]", conflicts)
	}
	if _, ok := accepted["dep:license"]; ok {
		t.Fatal("conflicted claim must not be accepted")
	}
	if accepted["dep:owner"].Worker != "e" {
		t.Fatal("sourced, uncontested finding should be accepted with its worker recorded")
	}
}
