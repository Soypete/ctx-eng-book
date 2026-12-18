// Package main shows a per-slice release gate for multilingual extraction.
//
// A global accuracy score averages every language together. This gate scores
// each language/field slice separately and refuses to promote a slice that
// misses its consequence-specific threshold or has too few reviewed cases.
package main

import (
	"fmt"
	"sort"
)

// Case is one reviewed extraction result: did the extractor get this field
// right for a document in this language slice?
type Case struct {
	Lang    string // language tag(s), e.g. "en", "de", "en+es" for code-switched text
	Field   string // extracted field, e.g. "party", "amount"
	High    bool   // high consequence: the field drives a policy or money decision
	Correct bool   // reviewer agreed with the extraction
}

// Policy is the release threshold for one consequence level.
type Policy struct {
	MinRate  float64 // minimum fraction of reviewed cases that must be correct
	MinCases int     // minimum reviewed cases before any claim is made
}

// Decision is the gate's verdict for one slice.
type Decision struct {
	Slice   string
	Passed  int
	Total   int
	Promote bool   // true: extracted facts may be promoted automatically
	Reason  string // why the slice was promoted or sent to fallback
}

// Aggregate returns the single global score this example argues against.
func Aggregate(cases []Case) float64 {
	passed := 0
	for _, c := range cases {
		if c.Correct {
			passed++
		}
	}
	return float64(passed) / float64(len(cases))
}

type slice struct {
	key           string
	high          bool
	passed, total int
}

func group(cases []Case) []slice {
	byKey := map[string]*slice{}
	for _, c := range cases {
		k := c.Lang + "/" + c.Field
		s, ok := byKey[k]
		if !ok {
			s = &slice{key: k}
			byKey[k] = s
		}
		s.high = s.high || c.High
		s.total++
		if c.Correct {
			s.passed++
		}
	}
	out := make([]slice, 0, len(byKey))
	for _, s := range byKey {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	return out
}

// Gate decides promotion per slice. A slice with too little evidence is not
// "probably fine"; it goes to fallback like a failing slice does.
func Gate(cases []Case, policy map[bool]Policy) []Decision {
	var out []Decision
	for _, s := range group(cases) {
		p := policy[s.high] // high-consequence slices get the stricter policy
		rate := float64(s.passed) / float64(s.total)
		d := Decision{Slice: s.key, Passed: s.passed, Total: s.total}
		switch {
		case s.total < p.MinCases:
			d.Reason = fmt.Sprintf("fallback: %d reviewed cases, need %d", s.total, p.MinCases)
		case rate < p.MinRate:
			d.Reason = fmt.Sprintf("fallback: %.2f below %.2f", rate, p.MinRate)
		default:
			d.Promote, d.Reason = true, fmt.Sprintf("promote: %.2f meets %.2f", rate, p.MinRate)
		}
		out = append(out, d)
	}
	return out
}
