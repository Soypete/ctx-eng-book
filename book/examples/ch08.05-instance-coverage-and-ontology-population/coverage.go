// Package main measures graph population against a competency question.
//
// The question is "what homework is due for this student?" It needs the path
// Student -enrolled_in-> CourseOffering -has_assignment-> Assignment -due_at-> Timestamp.
// Coverage is the share of eligible source students for whom that path exists,
// for a stated tenant and cutoff. Node counts are reported beside it, not instead of it.
package main

import "time"

// Scope is the denominator's contract: which tenant, as of when.
type Scope struct {
	Tenant string
	Cutoff time.Time
}

// Enrollment is an authoritative source record. The graph's enrolled_in edge
// is derived from these, so they define who is eligible.
type Enrollment struct {
	StudentID  string
	OfferingID string
	Tenant     string
	Start, End time.Time
}

// Graph is the populated projection under test.
type Graph struct {
	Students      map[string]bool
	EnrolledIn    map[string][]string  // student -> offerings
	HasAssignment map[string][]string  // offering -> assignments
	DueAt         map[string]time.Time // assignment -> due time
}

// Gap records where the required path stopped for one eligible student.
type Gap struct {
	StudentID string
	Missing   string // "enrolled_in", "has_assignment", or "due_at"
}

// Report keeps the denominator, the numerator, and the gaps together.
type Report struct {
	Scope         Scope
	Eligible      int // distinct students with an active enrollment in scope
	StudentNodes  int // eligible students that exist as nodes (an operational signal)
	PathsAnswered int // eligible students with a complete source-backed path
	Gaps          []Gap
}

// Ratio returns path coverage, or ok=false when there is no denominator to divide by.
func (r Report) Ratio() (float64, bool) {
	if r.Eligible == 0 {
		return 0, false
	}
	return float64(r.PathsAnswered) / float64(r.Eligible), true
}

func active(e Enrollment, s Scope) bool {
	return e.Tenant == s.Tenant && !s.Cutoff.Before(e.Start) && s.Cutoff.Before(e.End)
}

// PathCoverage measures the competency-question path for every eligible student.
func PathCoverage(src []Enrollment, g Graph, s Scope) Report {
	r := Report{Scope: s}
	offerings := map[string]map[string]bool{} // student -> offerings the source says are active
	var order []string
	for _, e := range src {
		if !active(e, s) {
			continue // outside the tenant or the term: not in the denominator
		}
		if offerings[e.StudentID] == nil {
			offerings[e.StudentID] = map[string]bool{}
			order = append(order, e.StudentID)
		}
		offerings[e.StudentID][e.OfferingID] = true
	}
	r.Eligible = len(order)
	for _, id := range order {
		if g.Students[id] {
			r.StudentNodes++
		}
		if missing := firstMissingHop(id, offerings[id], g); missing != "" {
			r.Gaps = append(r.Gaps, Gap{StudentID: id, Missing: missing})
			continue
		}
		r.PathsAnswered++
	}
	return r
}

// firstMissingHop walks the path and names the deepest hop no branch could reach.
func firstMissingHop(student string, valid map[string]bool, g Graph) string {
	missing := "enrolled_in"
	for _, off := range g.EnrolledIn[student] {
		if !valid[off] {
			continue // an edge to a stale or out-of-scope offering does not count
		}
		missing = "has_assignment"
		for _, a := range g.HasAssignment[off] {
			missing = "due_at"
			if _, ok := g.DueAt[a]; ok {
				return ""
			}
		}
	}
	return missing
}
