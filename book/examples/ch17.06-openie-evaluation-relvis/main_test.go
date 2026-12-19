package main

import (
	"reflect"
	"testing"
)

// The post's claim: the score moves while the output and reference stay put.
func TestOnlyTheGraderMovesTheScore(t *testing.T) {
	cases := fixtures()
	out, ref := fingerprint(cases, extracted), fingerprint(cases, reference)
	for _, tc := range []struct {
		g    Grader
		want int
	}{{exactV1, 1}, {lenientV2, 4}, {repairedV3, 2}} {
		s := grade(cases, tc.g)
		if len(s.Matched) != tc.want || s.Extracted != 5 || s.Reference != 5 {
			t.Errorf("%s matched %d of %d, want %d of 5", tc.g.Version, len(s.Matched), s.Extracted, tc.want)
		}
	}
	if fingerprint(cases, extracted) != out || fingerprint(cases, reference) != ref {
		t.Error("grading changed its inputs")
	}
}

// The planted bugs are real, and the repaired grader has neither.
func TestOppositesNeverMatchTheRepairedGrader(t *testing.T) {
	for _, p := range opposites() {
		if !lenient(p.Want, p.Got) {
			t.Errorf("lenient should be fooled by %v and %v; the post says so", p.Want, p.Got)
		}
		if repaired(p.Want, p.Got) {
			t.Errorf("repaired accepted opposites %v and %v", p.Want, p.Got)
		}
	}
}

// One new match is fair. Two say something the source does not.
func TestVerdictsOnFlips(t *testing.T) {
	cases := fixtures()
	var got []string
	for _, p := range flips(grade(cases, exactV1), grade(cases, lenientV2)) {
		got = append(got, verdict(p))
	}
	want := []string{"still a match", "REJECTED, lost: not", "REJECTED, lost: may"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// A swap loses no words, so a check for lost words alone would wave it through.
func TestSwappedPairIsNotCalledAMatch(t *testing.T) {
	p := opposites()[1]
	if len(lostWords(p)) != 0 {
		t.Fatal("a swap should lose no words")
	}
	if got := verdict(p); got != "REJECTED, read both" {
		t.Fatalf("got %q", got)
	}
}

// Every grader still rejects a fact with a missing detail.
func TestMissingDetailStaysUnmatched(t *testing.T) {
	want := Tuple{"Auditors", "review", "access", "every quarter"}
	got := Tuple{"Auditors", "review", "access"}
	for _, g := range []Grader{exactV1, lenientV2, repairedV3} {
		if g.Match(want, got) {
			t.Errorf("%s accepted a dropped detail", g.Version)
		}
	}
}

// One-to-one matching: repeating a correct fact must not raise the score.
func TestRepeatedExtractionEarnsNothing(t *testing.T) {
	c := fixtures()[0]
	c.Extracted = append(append([]Tuple{}, c.Extracted...), c.Extracted...)
	s := grade([]Case{c}, exactV1)
	if len(s.Matched) != 1 || s.Precision() != 0.5 {
		t.Fatalf("matched %d, precision %.2f; want 1, 0.50", len(s.Matched), s.Precision())
	}
}
