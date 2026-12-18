package main

import (
	"fmt"
	"sort"
)

// invented service graph; "mentions" edges come from incident write-ups and
// must not be read as dependencies.
var services = Graph{Edges: []Edge{
	{From: "checkout", To: "payment-api", Rel: "depends_on", Provenance: "deploy-manifest"},
	{From: "payment-api", To: "payments-db", Rel: "depends_on", Provenance: "deploy-manifest"},
	{From: "refunds", To: "payments-db", Rel: "depends_on", Provenance: "deploy-manifest"},
	{From: "fraud-scorer", To: "payments-db", Rel: "depends_on", Provenance: "deploy-manifest"},
	{From: "invoice-mailer", To: "fraud-scorer", Rel: "depends_on", Provenance: "deploy-manifest"},
	{From: "postmortem-0412", To: "payments-db", Rel: "mentions", Provenance: "incident-wiki"},
}}

// denseHits stands in for a vector search on "payment database": similar
// documents, none of which is a dependency path.
var denseHits = []Candidate{{ID: "runbook-payments"}, {ID: "postmortem-0412"}, {ID: "billing-faq"}}

// lexicalHits stands in for BM25 on the same words.
var lexicalHits = []Candidate{{ID: "postmortem-0412"}, {ID: "payments-db-schema"}, {ID: "refunds"}}

func notRestricted(id string) bool { return id != "fraud-scorer" }

func main() {
	q := "Which services depend on payments-db?"
	fmt.Println("question:", q)
	fmt.Println("plan:", Plan(Relationship))

	graph := services.Dependents("payments-db", map[string]bool{"depends_on": true}, 2, notRestricted)
	fmt.Println("\ngraph candidates (depends_on only, depth 2, authorized):")
	for _, c := range graph {
		fmt.Printf("  %-12s %s\n", c.ID, PathString(c.Path))
	}

	fmt.Println("\nmixed plan, fused with RRF (k=60):")
	fused := Fuse([]Ranked{
		{Name: "dense", Items: denseHits},
		{Name: "lexical", Items: lexicalHits},
		{Name: "graph", Items: graph},
	}, 60)
	for _, c := range fused {
		names := make([]string, 0, len(c.FoundBy))
		for n, r := range c.FoundBy {
			names = append(names, fmt.Sprintf("%s#%d", n, r))
		}
		sort.Strings(names)
		fmt.Printf("  %.4f %-20s %v\n", c.Score, c.ID, names)
	}
}
