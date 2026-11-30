package main

import (
	"fmt"
	"strings"
)

// The corpus is invented. The 2023 refund policy matches the query's words
// best, so both retrievers rank it first; it is also superseded.
var (
	oldPolicy = Candidate{ID: "refund-2023", Slot: "refund_policy", Source: "policy_db", Authoritative: true,
		SupersededBy: "refund-2025", Text: "Refunds for annual plans are available within 30 days."}
	newPolicy = Candidate{ID: "refund-2025", Slot: "refund_policy", Source: "policy_db", Authoritative: true,
		Text: "Annual plans may be refunded within 14 days of purchase."}
	wikiPost = Candidate{ID: "wiki-refunds", Slot: "refund_policy", Source: "wiki",
		Text: "Team notes: annual plan refunds, 30 day window, ask billing."}
	faq = Candidate{ID: "faq-annual", Slot: "background", Source: "help_center", Authoritative: true,
		Text: "How annual plans are billed."}
)

func demoPlan() Plan {
	return Plan{
		Required: []string{"refund_policy"},
		Sources:  map[string]bool{"policy_db": true, "help_center": true, "wiki": true},
		RRFK:     60,
		MaxItems: 2,
	}
}

func demoLists() map[string][]Candidate {
	return map[string][]Candidate{
		"lexical": {oldPolicy, wikiPost, newPolicy, faq},
		"dense":   {oldPolicy, newPolicy, faq, wikiPost},
	}
}

// overlap is a stand-in reranker: it rewards word overlap with the query,
// which is exactly why it would also love the obsolete policy.
func overlap(query string, c Candidate) (float64, error) {
	words := strings.Fields(strings.ToLower(query))
	text := strings.ToLower(c.Text)
	n := 0.0
	for _, w := range words {
		if strings.Contains(text, w) {
			n++
		}
	}
	return n, nil
}

// naiveTop reranks every candidate with no plan: the most similar text wins.
func naiveTop(query string, lists map[string][]Candidate) (Candidate, float64) {
	var best Candidate
	bestScore := -1.0
	for _, list := range lists {
		for _, c := range list {
			if s, _ := overlap(query, c); s > bestScore {
				best, bestScore = c, s
			}
		}
	}
	return best, bestScore
}

func main() {
	top, score := naiveTop("annual plan refunds 30 days", demoLists())
	fmt.Printf("no plan:      top=%s score=%.0f superseded_by=%q\n", top.ID, score, top.SupersededBy)

	res := Run(demoPlan(), "annual plan refunds 30 days", demoLists(), overlap)
	fmt.Println("with plan:    status=" + res.Status)
	fmt.Println("pre-rerank:  ", res.PreRerank)
	fmt.Println("post-rerank: ", res.PostRerank)
	for _, r := range res.Selected {
		fmt.Printf("selected:     %s (slot %s, ranks %v)\n", r.ID, r.Slot, r.Ranks)
	}
}
