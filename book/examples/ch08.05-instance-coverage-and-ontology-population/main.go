package main

import (
	"fmt"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

// sample returns invented enrollments and a graph where every student node exists
// but the derived classroom relationship was only partly built.
func sample() ([]Enrollment, Graph, Scope) {
	fall := func(student, offering, tenant string) Enrollment {
		return Enrollment{student, offering, tenant, day("2026-08-20"), day("2026-12-20")}
	}
	src := []Enrollment{
		fall("s1", "bio-101-fall", "district-a"),
		fall("s2", "bio-101-fall", "district-a"),
		fall("s3", "alg-201-fall", "district-a"),
		fall("s4", "alg-201-fall", "district-a"),
		fall("s9", "bio-101-fall", "district-b"), // other tenant: excluded
	}
	g := Graph{
		Students:      map[string]bool{"s1": true, "s2": true, "s3": true, "s4": true, "s9": true},
		EnrolledIn:    map[string][]string{"s1": {"bio-101-fall"}, "s3": {"alg-201-fall"}, "s4": {"alg-201-spring"}},
		HasAssignment: map[string][]string{"bio-101-fall": {"lab-3"}, "alg-201-fall": {"ps-7"}},
		DueAt:         map[string]time.Time{"lab-3": day("2026-11-02")}, // ps-7 has no due date
	}
	return src, g, Scope{Tenant: "district-a", Cutoff: day("2026-11-01")}
}

func main() {
	src, g, scope := sample()
	r := PathCoverage(src, g, scope)
	fmt.Printf("scope: tenant=%s cutoff=%s\n", scope.Tenant, scope.Cutoff.Format("2006-01-02"))
	fmt.Printf("student nodes: %d of %d eligible\n", r.StudentNodes, r.Eligible)
	if ratio, ok := r.Ratio(); ok {
		fmt.Printf("homework-due path: %d of %d eligible (%.0f%%)\n", r.PathsAnswered, r.Eligible, ratio*100)
	}
	for _, gap := range r.Gaps {
		fmt.Printf("  gap: %s missing %s\n", gap.StudentID, gap.Missing)
	}
}
