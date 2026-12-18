package main

import "testing"

func TestProtectedContextNeverReachesIneligibleEndpoint(t *testing.T) {
	calledAPI := false
	spy := api
	spy.Run = func(t Task) Output { calledAPI = true; return apiModel(t) }

	rec := Route(Task{ID: "p1", Slice: "rare-language", Protected: true}, []Endpoint{local, spy})
	if calledAPI {
		t.Fatal("protected task was sent to an endpoint not approved for it")
	}
	if rec.Outcome != "failed" || len(rec.Attempts) != 1 {
		t.Fatalf("want one failed local attempt and no escalation, got %+v", rec)
	}
}

func TestNoEligibleRouteFailsClosed(t *testing.T) {
	rec := Route(Task{ID: "p2", Protected: true}, []Endpoint{api})
	if rec.Outcome != "ineligible" || len(rec.Attempts) != 0 {
		t.Fatalf("want ineligible with zero calls, got %+v", rec)
	}
}

func TestFailedAcceptanceEscalatesWithOriginalTaskAndRecordedFailure(t *testing.T) {
	orig := Task{ID: "r1", Slice: "rare-language", Input: "original invoice text"}
	var seen Task
	spy := api
	spy.Run = func(t Task) Output { seen = t; return apiModel(t) }

	rec := Route(orig, []Endpoint{local, spy})
	if seen != orig {
		t.Fatalf("escalation received %+v, want the original task %+v", seen, orig)
	}
	if len(rec.Attempts) != 2 || rec.Attempts[0].Accepted || rec.Attempts[0].Failure == "" {
		t.Fatalf("want a recorded local failure before the API attempt, got %+v", rec.Attempts)
	}
	if rec.Outcome != "accepted" || rec.Attempts[1].Endpoint != "api-large" {
		t.Fatalf("want accepted on api-large, got %+v", rec)
	}
}

func TestSelfConfidenceDoesNotPassAcceptance(t *testing.T) {
	out := localModel(Task{Slice: "rare-language"})
	if out.SelfConfidence < 0.9 {
		t.Fatal("fixture should be a confident wrong answer")
	}
	if Accept(out) == nil {
		t.Fatal("a confident but malformed output was accepted")
	}
}

func TestCascadeIsCheaperOnlyForTheMixItWasMeasuredOn(t *testing.T) {
	mostlyEnglish := workload(9, 1)
	if c, b := run(mostlyEnglish, []Endpoint{local, api}), run(mostlyEnglish, []Endpoint{api}); c.CostPerSuccess() >= b.CostPerSuccess() {
		t.Fatalf("on the mix it suits, cascade %.2f should beat api-only %.2f", c.CostPerSuccess(), b.CostPerSuccess())
	}

	shifted := workload(2, 8)
	c, b := run(shifted, []Endpoint{local, api}), run(shifted, []Endpoint{api})
	if c.CostPerSuccess() <= b.CostPerSuccess() {
		t.Fatalf("after the slice mix shifts, cascade %.2f should cost more per success than api-only %.2f",
			c.CostPerSuccess(), b.CostPerSuccess())
	}
	if c.Escalations != 8 {
		t.Fatalf("want every rare-language task to escalate, got %d", c.Escalations)
	}
}
