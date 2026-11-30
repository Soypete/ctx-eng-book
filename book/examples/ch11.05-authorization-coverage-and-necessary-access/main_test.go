package main

import "testing"

func TestSelectStarIsAuthorizedButImprecise(t *testing.T) {
	p, plan, all := fixture()
	r := Evaluate(p, plan, Gate(p, all))
	if len(r.Unauthorized) != 0 {
		t.Fatalf("every item is allowed; got unauthorized %v", r.Unauthorized)
	}
	if r.Coverage != 1 {
		t.Fatalf("coverage = %v, want 1", r.Coverage)
	}
	if r.Included != 200 || r.Precision != 3.0/200 {
		t.Fatalf("included=%d precision=%v, want 200 and %v", r.Included, r.Precision, 3.0/200)
	}
}

func TestPlanBoundedRetrievalIsPreciseAndSufficient(t *testing.T) {
	p, plan, all := fixture()
	r := Evaluate(p, plan, Project(plan, Gate(p, all)))
	if r.Precision != 1 || r.Coverage != 1 || r.Included != 3 {
		t.Fatalf("got %+v, want 3 items, precision 1, coverage 1", r)
	}
}

func TestMinimizationAloneCanStarveTheTask(t *testing.T) {
	p, plan, _ := fixture()
	r := Evaluate(p, plan, []Item{"order/1050#total"})
	if r.Precision != 1 {
		t.Fatalf("precision = %v, want 1", r.Precision)
	}
	if len(r.MissingRequired) != 2 {
		t.Fatalf("missing = %v, want two required totals", r.MissingRequired)
	}
}

func TestUnauthorizedInclusionIsReportedNotAveraged(t *testing.T) {
	p, plan, _ := fixture()
	secret := Item("payroll/7#salary")
	// The task plan wants it; the policy does not allow it.
	plan.Required[secret] = true
	included := []Item{"order/1048#total", "order/1049#total", "order/1050#total", secret}

	r := Evaluate(p, plan, included)
	if len(r.Unauthorized) != 1 || r.Unauthorized[0] != secret {
		t.Fatalf("unauthorized = %v, want [%s]", r.Unauthorized, secret)
	}
	if r.NecessaryAuthorized != 3 {
		t.Fatalf("necessary and authorized = %d, want 3: a needed but forbidden item must not count", r.NecessaryAuthorized)
	}
	for _, it := range Gate(p, Project(plan, included)) {
		if it == secret {
			t.Fatal("gate let a task-required but unauthorized item through")
		}
	}
}
