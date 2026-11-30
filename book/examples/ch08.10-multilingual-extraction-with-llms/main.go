package main

import "fmt"

// ExamplePolicy holds illustrative thresholds, not recommendations. Set yours
// from what a wrong extraction costs in your domain.
var ExamplePolicy = map[bool]Policy{
	true:  {MinRate: 0.95, MinCases: 20}, // high consequence
	false: {MinRate: 0.85, MinCases: 10}, // low consequence
}

// cases builds n reviewed cases for one slice, the first `correct` of them right.
func cases(lang, field string, high bool, n, correct int) []Case {
	out := make([]Case, n)
	for i := range out {
		out[i] = Case{Lang: lang, Field: field, High: high, Correct: i < correct}
	}
	return out
}

// SampleCases is an invented review set: mostly English contracts, some German,
// a few code-switched English/Spanish support tickets, and a handful of Japanese dates.
func SampleCases() []Case {
	var all []Case
	all = append(all, cases("en", "party", true, 100, 98)...)
	all = append(all, cases("de", "party", true, 30, 29)...)
	all = append(all, cases("en+es", "amount", true, 24, 14)...)
	all = append(all, cases("ja", "date", false, 6, 6)...)
	return all
}

func main() {
	cs := SampleCases()
	fmt.Printf("global score: %.2f across %d reviewed cases\n\n", Aggregate(cs), len(cs))
	for _, d := range Gate(cs, ExamplePolicy) {
		fmt.Printf("%-14s %3d/%-3d %s\n", d.Slice, d.Passed, d.Total, d.Reason)
	}
}
