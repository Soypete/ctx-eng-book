package main

import "testing"

func TestRowSplitLeaksGroupSplitDoesNot(t *testing.T) {
	examples := fixtureExamples()
	if got := LeakedGroups(SplitByRow(examples)); len(got) == 0 {
		t.Fatal("expected a row split to leak customers into test")
	}
	if got := LeakedGroups(SplitByGroup(examples)); len(got) != 0 {
		t.Fatalf("group split leaked %v", got)
	}
}

func TestGroupSplitKeepsEveryPartitionNonEmpty(t *testing.T) {
	s := SplitByGroup(fixtureExamples())
	if len(s.Train) == 0 || len(s.Dev) == 0 || len(s.Test) == 0 {
		t.Fatalf("empty partition: train=%d dev=%d test=%d", len(s.Train), len(s.Dev), len(s.Test))
	}
}

func TestDecide(t *testing.T) {
	good := []SliceResult{{"a", 0.80, 0.90}, {"b", 0.85, 0.86}}
	regressed := []SliceResult{{"a", 0.80, 0.99}, {"b", 0.88, 0.79}}
	flat := []SliceResult{{"a", 0.80, 0.80}, {"b", 0.85, 0.85}}

	cases := []struct {
		name string
		eval SystemEval
		want Decision
	}{
		{"leaked split invalidates scores", SystemEval{LeakedGroups: 1, Slices: good}, InvalidEval},
		{"authorization violation blocks", SystemEval{AuthzViolations: 1, Slices: good}, RetainBase},
		{"better mean cannot hide a slice regression", SystemEval{Slices: regressed}, RetainBase},
		{"no gain keeps the simpler route", SystemEval{Slices: flat}, RetainBase},
		{"no evidence keeps the base route", SystemEval{}, RetainBase},
		{"every slice holds and mean improves", SystemEval{Slices: good}, Canary},
	}
	for _, c := range cases {
		if got := Decide(c.eval, 0.02, 0.01); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}
