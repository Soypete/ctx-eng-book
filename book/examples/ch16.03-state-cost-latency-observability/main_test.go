package main

import (
	"reflect"
	"testing"
)

func cohort(t *testing.T, task, ver string) *Cohort {
	t.Helper()
	c := Aggregate(Sample())[Key{task, ver}]
	if c == nil {
		t.Fatalf("no cohort %s/%s", task, ver)
	}
	return c
}

// A cheaper run is not a cheaper outcome: v2 refunds fail fast, so cost per
// run falls while cost per success rises.
func TestCostPerRunFallsWhileCostPerSuccessRises(t *testing.T) {
	v1, v2 := cohort(t, "refund", "v1"), cohort(t, "refund", "v2")
	if !(v2.CostPerRun() < v1.CostPerRun()) {
		t.Fatalf("cost/run should fall: v1 %.1f v2 %.1f", v1.CostPerRun(), v2.CostPerRun())
	}
	s1, _ := v1.CostPerSuccess()
	s2, _ := v2.CostPerSuccess()
	if !(s2 > s1) {
		t.Fatalf("cost/success should rise: v1 %.1f v2 %.1f", s1, s2)
	}
}

// The overall mean improves while one task slice grows a slow tail.
func TestTailRegressionHidesInOneSlice(t *testing.T) {
	byVer := map[string][]Run{}
	for _, r := range Sample() {
		byVer[r.InputVersion] = append(byVer[r.InputVersion], r)
	}
	if !(MeanLatency(byVer["v2"]) < MeanLatency(byVer["v1"])) {
		t.Fatal("overall mean should look better on v2")
	}
	p1, p2 := cohort(t, "refund", "v1").P95(), cohort(t, "refund", "v2").P95()
	if !(p2 > 3*p1) {
		t.Fatalf("refund p95 should regress: v1 %d v2 %d", p1, p2)
	}
	if l1, l2 := cohort(t, "lookup", "v1").P95(), cohort(t, "lookup", "v2").P95(); l2 > l1 {
		t.Fatalf("lookup should not regress: v1 %d v2 %d", l1, l2)
	}
}

// Metric labels are a fixed, low-cardinality set; run IDs only appear as
// bounded exemplars, and exemplars point at runs that did not succeed.
func TestLabelsStayLowCardinalityAndExemplarsLinkToFailures(t *testing.T) {
	var fields []string
	kt := reflect.TypeOf(Key{})
	for i := 0; i < kt.NumField(); i++ {
		fields = append(fields, kt.Field(i).Name)
	}
	if !reflect.DeepEqual(fields, []string{"TaskClass", "InputVersion"}) {
		t.Fatalf("metric labels changed: %v", fields)
	}
	cohorts := Aggregate(Sample())
	if len(cohorts) != 4 {
		t.Fatalf("100s of runs should collapse to 4 series, got %d", len(cohorts))
	}
	outcome := map[string]string{}
	for _, r := range Sample() {
		outcome[r.RunID] = r.Outcome
	}
	for k, c := range cohorts {
		if len(c.Exemplars) > maxExemplars {
			t.Fatalf("%v: unbounded exemplars", k)
		}
		for _, id := range c.Exemplars {
			if outcome[id] == "succeeded" {
				t.Fatalf("%v: exemplar %s is a success", k, id)
			}
		}
	}
	for _, id := range cohorts[Key{"refund", "v2"}].Exemplars {
		if outcome[id] != "timeout" {
			t.Fatalf("regressing slice should link to its slow tail, got %s", id)
		}
	}
}

func TestCostPerSuccessUndefinedWithoutSuccesses(t *testing.T) {
	c := Aggregate([]Run{{RunID: "x", TaskClass: "t", InputVersion: "v", Outcome: "failed", CostCents: 5}})[Key{"t", "v"}]
	if _, ok := c.CostPerSuccess(); ok {
		t.Fatal("cost per success must be undefined with zero successes")
	}
}
