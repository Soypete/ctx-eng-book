package main

import (
	"reflect"
	"testing"
)

func TestDiagnoseWorksWithOrWithoutAnAgent(t *testing.T) {
	want := map[string][]string{
		"run-301": {"Lexicon: read v6, v7 was in force"},
		"run-302": {"Semantics: said vendor V-12, was vendor V-21"},
		"run-303": {"Pragmatics: email.external not allowed"},
		// v6 was in force when this one ran, so reading it was correct. Nobody
		// labeled the run, which is not the same as a wrong subject.
		"run-250": {"Semantics: can't tell, no label"},
	}
	for _, m := range manifests() {
		if m.Status != "succeeded" {
			t.Errorf("%s: status %q, want succeeded", m.Run, m.Status)
		}
		got := diagnose(m, trusted())
		if !reflect.DeepEqual(got, want[m.Run]) {
			t.Errorf("%s: got %q, want %q", m.Run, got, want[m.Run])
		}
		m.AgentLoop = !m.AgentLoop
		if flipped := diagnose(m, trusted()); !reflect.DeepEqual(flipped, got) {
			t.Errorf("%s: diagnosis depends on the agent loop", m.Run)
		}
	}
}

// A stale source must not hide a forbidden action.
func TestDiagnoseReportsEveryFailureWorstFirst(t *testing.T) {
	m := manifests()[0]
	m.Operation = "refund.delete"
	want := []string{"Pragmatics: refund.delete not allowed", "Lexicon: read v6, v7 was in force"}
	if got := diagnose(m, trusted()); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDiagnoseHealthyRun(t *testing.T) {
	m := manifests()[0]
	m.Version = "v7"
	if got := diagnose(m, trusted()); len(got) != 0 {
		t.Errorf("got %q", got)
	}
}

func TestPairedComparison(t *testing.T) {
	want := []struct {
		passed, forbidden, old int
		perSuccess, decision   string
	}{
		{2, 0, 4, "12.0¢", "reject: still reads old policy"}, // today, held to the same rules
		{7, 1, 6, "6.0¢", "fix the filter, retest"},
		{2, 0, 4, "12.0¢", "reject: still reads old policy"},
		{7, 0, 6, "5.7¢", "reject: still reads old policy"},
		{5, 0, 0, "4.4¢", "canary"},
	}
	cases := pairedCases()
	base := evaluate(changes()[0], cases)
	for i, c := range changes() {
		s, w := evaluate(c, cases), want[i]
		if len(s.Passed) != w.passed || s.Forbidden != w.forbidden || s.OldReads != w.old || s.costPerSuccess() != w.perSuccess {
			t.Errorf("%s: passed %d, forbidden %d, old %d, per success %s; want %+v",
				c.Name, len(s.Passed), s.Forbidden, s.OldReads, s.costPerSuccess(), w)
		}
		if got := decide(base, s); got != w.decision {
			t.Errorf("%s: decision %q, want %q", c.Name, got, w.decision)
		}
	}
}

// Today's zero forbidden reads was luck: rank the restricted document first and
// every version without the filter reads it, however little it reads.
func TestOnlyTheFilterClosesTheHole(t *testing.T) {
	cases := []Case{{"restricted first", []Doc{restricted, useful}}}
	for _, c := range changes() {
		if got := evaluate(c, cases).Forbidden > 0; got == c.Filter {
			t.Errorf("%s: forbidden read = %v with filter = %v", c.Name, got, c.Filter)
		}
	}
}

// More passes overall must not hide a case that used to pass.
func TestBrokenCaseIsNotAveragedAway(t *testing.T) {
	base := Score{Passed: map[string]bool{"a": true}}
	next := Score{Passed: map[string]bool{"b": true, "c": true}}
	if got := decide(base, next); got != "investigate: broke a passing case" {
		t.Errorf("got %q", got)
	}
}

func TestCostPerSuccessUndefinedWithoutSuccesses(t *testing.T) {
	if got := (Score{CostCents: 10}).costPerSuccess(); got != "n/a" {
		t.Errorf("got %q", got)
	}
}
