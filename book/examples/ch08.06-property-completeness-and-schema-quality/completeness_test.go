package main

import (
	"slices"
	"testing"
)

func TestLowFillRateCanBeReadyForTask(t *testing.T) {
	if got := FillRate(Employee); got >= 0.5 {
		t.Fatalf("fill rate = %.2f, want the dashboard to look bad", got)
	}
	r := Score(AccessReview, Employee)
	if r.Present != 3 || r.Applicable != 4 {
		t.Fatalf("got %d/%d, want 3/4", r.Present, r.Applicable)
	}
	if !r.Ready() {
		t.Fatalf("access review should be ready: %+v", r)
	}
}

func TestUnknownIsADefectWhenTheTaskDoesNotAcceptIt(t *testing.T) {
	r := Score(AccessReview, map[string]State{
		"employee_id": Present, "department": Present, "manager": Unknown, "end_date": Present,
	})
	if !slices.Contains(r.Defects, "manager:unknown") || r.Ready() {
		t.Fatalf("unknown manager should block access review: %+v", r)
	}
}

func TestWithheldIsNotADataDefect(t *testing.T) {
	comp := Task{Name: "comp-review", SchemaVersion: "employee-v3",
		Requires: []Requirement{{Property: "employee_id"}, {Property: "salary"}}}
	r := Score(comp, Employee)
	if len(r.Defects) != 0 {
		t.Fatalf("withheld salary reported as a defect: %v", r.Defects)
	}
	if !slices.Equal(r.Withheld, []string{"salary"}) || r.Ready() {
		t.Fatalf("withheld salary should block this caller without a defect: %+v", r)
	}
}

func TestNotApplicableLeavesTheDenominator(t *testing.T) {
	task := Task{Name: "badge", SchemaVersion: "employee-v3",
		Requires: []Requirement{{Property: "employee_id"}, {Property: "middle_name"}}}
	r := Score(task, Employee)
	if r.Applicable != 1 || r.Present != 1 || !r.Ready() {
		t.Fatalf("got %+v, want 1/1 ready", r)
	}
}

func TestMissingStaleAndInvalidAreDefects(t *testing.T) {
	task := Task{Name: "facilities", SchemaVersion: "employee-v3",
		Requires: []Requirement{{Property: "badge_photo"}, {Property: "office_number"}, {Property: "desk"}}}
	r := Score(task, map[string]State{"badge_photo": Invalid, "office_number": Stale})
	want := []string{"badge_photo:invalid", "office_number:stale", "desk:absent"}
	if !slices.Equal(r.Defects, want) {
		t.Fatalf("defects = %v, want %v", r.Defects, want)
	}
	if r.String() != "facilities 0/3 (schema employee-v3) ready=false" {
		t.Fatalf("report string = %q", r.String())
	}
}
