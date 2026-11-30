// Command evalboundary scores one invented retrieval task at two boundaries:
// what the retriever returned, and what the context assembler finally
// included under a token budget. All data is invented.
package main

import (
	"errors"
	"fmt"
)

// Unit is one judged evidence unit: a passage, field, or graph path.
type Unit struct {
	ID     string
	Tokens int
}

// Score keeps the numerator and denominator so a ratio is never reported alone.
type Score struct {
	Hits, Total int
}

func (s Score) Ratio() float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.Hits) / float64(s.Total)
}

func (s Score) String() string {
	return fmt.Sprintf("%d/%d = %.2f", s.Hits, s.Total, s.Ratio())
}

// ErrNoJudgments means there is no bounded set of relevant units, so recall
// has no denominator and must not be reported.
var ErrNoJudgments = errors.New("recall undefined: no judged relevant units")

// Precision is the share of units at this boundary that reviewers judged useful.
func Precision(units []Unit, judged map[string]bool) Score {
	s := Score{Total: len(units)}
	for _, u := range units {
		if judged[u.ID] {
			s.Hits++
		}
	}
	return s
}

// Recall is the share of judged relevant units that reached this boundary.
// No judged set means no denominator: refuse to report recall.
func Recall(units []Unit, judged map[string]bool) (Score, error) {
	if len(judged) == 0 {
		return Score{}, ErrNoJudgments
	}
	seen := map[string]bool{} // duplicates don't count twice
	s := Score{Total: len(judged)}
	for _, u := range units {
		if judged[u.ID] && !seen[u.ID] {
			seen[u.ID] = true
			s.Hits++
		}
	}
	return s, nil
}

// Assemble deduplicates ranked candidates and keeps them in order until the
// token budget is spent. This is the step retrieval metrics never see.
func Assemble(ranked []Unit, budget int) []Unit {
	var out []Unit
	seen := map[string]bool{}
	used := 0
	for _, u := range ranked {
		if seen[u.ID] {
			continue
		}
		if used+u.Tokens > budget {
			break
		}
		seen[u.ID] = true
		used += u.Tokens
		out = append(out, u)
	}
	return out
}

// Task: "Can a customer get a refund 45 days after purchase?"
// Reviewers judged two clauses as required to answer it.
var judged = map[string]bool{
	"refund-30-day-window":    true,
	"refund-annual-exception": true,
}

var ranked = []Unit{
	{"refund-30-day-window", 300},
	{"refund-30-day-window", 300}, // duplicate chunk from a second retriever
	{"refund-faq-intro", 400},
	{"shipping-policy", 500},
	{"refund-annual-exception", 350},
}

func main() {
	included := Assemble(ranked, 1200)
	for _, b := range []struct {
		name  string
		units []Unit
	}{{"retrieved", ranked}, {"included", included}} {
		r, _ := Recall(b.units, judged)
		fmt.Printf("%-9s precision %s  recall %s\n", b.name, Precision(b.units, judged), r)
	}
}
