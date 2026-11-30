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

// demoStore is invented data: three vendors, one predicate.
func demoStore() Store {
	return Store{
		Assertions: []Assertion{
			{"vendor:ridgeline", "has_signed_dpa", "dpa:2026-ridgeline", "contracts/ridgeline/dpa.pdf", day("2026-02-01"), time.Time{}},
			{"vendor:harbor", "has_signed_dpa", "dpa:2024-harbor", "contracts/harbor/dpa-2024.pdf", day("2024-01-01"), day("2026-01-01")},
		},
		Covered: map[string]map[string]bool{
			"vendor:ridgeline": {"has_signed_dpa": true},
			"vendor:harbor":    {"has_signed_dpa": true},
			// vendor:copperleaf's contract folder was never extracted.
		},
	}
}

func main() {
	s := demoStore()
	asOf := day("2026-12-01")
	for _, v := range []string{"vendor:ridgeline", "vendor:harbor", "vendor:copperleaf"} {
		a := s.Ask(v, "has_signed_dpa", asOf)
		fmt.Printf("%-18s %-8s %s\n", v, a.Status, a.Reason)
		for _, e := range a.Evidence {
			fmt.Printf("%-18s   evidence: %s (from %s)\n", "", e.Source, e.ValidFrom.Format("2006-01-02"))
		}
	}
}
