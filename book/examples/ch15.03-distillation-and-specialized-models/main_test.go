package main

import "testing"

func byName(vs []Verdict, name string) Verdict {
	for _, v := range vs {
		if v.Candidate == name {
			return v
		}
	}
	return Verdict{}
}

func TestStudentBeatsTeacherOnAverageButFailsASlice(t *testing.T) {
	cands, k := Scenario()
	_, vs := Choose(cands, k, "fallback")
	student, teacher := byName(vs, "distilled-student"), byName(vs, "teacher-workflow")
	if student.Pooled <= teacher.Pooled {
		t.Fatalf("scenario should have the student ahead on pooled rate: %.3f vs %.3f", student.Pooled, teacher.Pooled)
	}
	if student.Pass {
		t.Fatal("student passed despite a Portuguese slice below the floor")
	}
}

func TestMissingSliceIsUnsupported(t *testing.T) {
	cands, k := Scenario()
	_, vs := Choose(cands, k, "fallback")
	v := byName(vs, "small-local-model")
	if v.Pass || len(v.Reasons) != 1 || v.Reasons[0] != "account-takeover: not evaluated" {
		t.Fatalf("missing slice should fail as not evaluated, got %+v", v)
	}
}

func TestCheapestPassingCandidateIsPromoted(t *testing.T) {
	cands, k := Scenario()
	chosen, _ := Choose(cands, k, "fallback")
	if chosen != "routing-classifier" {
		t.Fatalf("want routing-classifier, got %s", chosen)
	}
}

func TestTeacherWinsWhenItIsTheOnlyPass(t *testing.T) {
	cands, k := Scenario()
	chosen, _ := Choose(cands[:3], k, "fallback")
	if chosen != "teacher-workflow" {
		t.Fatalf("want teacher-workflow, got %s", chosen)
	}
}

func TestNothingPassesKeepsFallback(t *testing.T) {
	cands, k := Scenario()
	k.MinSliceSuccess = 0.99
	chosen, _ := Choose(cands, k, "retain teacher-workflow")
	if chosen != "retain teacher-workflow" {
		t.Fatalf("want fallback, got %s", chosen)
	}
}
