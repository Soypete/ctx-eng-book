package main

import "fmt"

// demo builds an invented support scenario: three source records that might
// be one customer, and an order graph with a cycle, a similarity edge, and a
// partner tenant's node one hop away.
func demo() (*Resolver, Graph) {
	r := &Resolver{Policy: "customer-resolution-v3"}
	r.Propose("customer:789", "crm:customer-123", "verified_account_link",
		Evidence{VerifiedLink: true}, "identity-link:event-980")
	r.Propose("customer:789", "billing:account-456", "verified_account_link",
		Evidence{VerifiedLink: true}, "identity-link:event-981")
	// Same inbox, similar name: a household member, or the same person?
	r.Propose("customer:789", "support:requester-789", "shared_email",
		Evidence{SharedEmail: true, NameSimilarity: 0.9})

	n := func(id, tenant string) Node { return Node{ID: id, Tenant: tenant} }
	g := Graph{
		Nodes: map[string]Node{
			"crm:customer-123":      n("crm:customer-123", "acme"),
			"billing:account-456":   n("billing:account-456", "acme"),
			"support:requester-789": n("support:requester-789", "acme"),
			"order:1001":            n("order:1001", "acme"),
			"order:1002":            n("order:1002", "acme"),
			"shipment:77":           n("shipment:77", "acme"),
			"billing:account-999":   n("billing:account-999", "acme"),
			"carrier:partner-5":     n("carrier:partner-5", "partner"),
			"ticket:55":             n("ticket:55", "acme"),
		},
		Out: map[string][]Edge{
			"billing:account-456": {
				{From: "billing:account-456", To: "order:1001", Type: "placed", Source: "billing"},
				{From: "billing:account-456", To: "billing:account-999", Type: "similar_to", Source: "embeddings"},
			},
			"order:1001": {
				{From: "order:1001", To: "shipment:77", Type: "shipped_as", Source: "fulfillment"},
				{From: "order:1001", To: "order:1002", Type: "replaced_by", Source: "billing"},
			},
			"order:1002": {
				{From: "order:1002", To: "order:1001", Type: "replaced_by", Source: "billing"}, // bad data: a cycle
			},
			"shipment:77": {
				{From: "shipment:77", To: "carrier:partner-5", Type: "handled_by", Source: "fulfillment"},
			},
			"support:requester-789": {
				{From: "support:requester-789", To: "ticket:55", Type: "opened", Source: "support"},
			},
		},
	}
	return r, g
}

func orderPlan() Plan {
	return Plan{
		Tenant:   "acme",
		Allowed:  map[string]bool{"placed": true, "shipped_as": true, "replaced_by": true, "handled_by": true},
		MaxDepth: 3,
		MaxNodes: 20,
	}
}

func main() {
	r, g := demo()
	starts := r.Records("customer:789")
	fmt.Println("accepted records:", starts)
	for _, a := range r.Assertions {
		if a.Status != "accepted" {
			fmt.Printf("held for %s: %s (%s)\n", a.Status, a.Record, a.Method)
		}
	}

	paths, excluded := Traverse(g, starts, orderPlan())
	for _, p := range paths {
		last := p[len(p)-1]
		fmt.Printf("path depth %d -> %s via %s (source: %s)\n", len(p), last.To, last.Type, last.Source)
	}
	for _, x := range excluded {
		fmt.Printf("excluded %s -%s-> %s: %s\n", x.Edge.From, x.Edge.Type, x.Edge.To, x.Reason)
	}

	r.Revoke("customer:789", "billing:account-456")
	fmt.Println("after revoking the billing link:", r.Records("customer:789"))
}
