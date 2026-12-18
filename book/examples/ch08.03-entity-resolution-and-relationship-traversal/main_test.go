package main

import "testing"

func TestWeakSignalsNeverAcceptAMerge(t *testing.T) {
	cases := map[string]Evidence{
		"shared email":       {SharedEmail: true},
		"similar name":       {NameSimilarity: 0.97},
		"shared neighbors":   {SharedNeighbors: 4},
		"all weak together":  {SharedEmail: true, NameSimilarity: 0.99, SharedNeighbors: 9},
		"nothing in common":  {},
		"dissimilar strings": {NameSimilarity: 0.4},
	}
	for name, e := range cases {
		if got := Decide(e); got == Accept {
			t.Errorf("%s: got %s, want review or reject", name, got)
		}
	}
	if got := Decide(Evidence{VerifiedLink: true}); got != Accept {
		t.Errorf("verified link: got %s, want accept", got)
	}
}

func TestReviewedRecordDoesNotEnterContext(t *testing.T) {
	r, g := demo()
	starts := r.Records("customer:789")
	for _, s := range starts {
		if s == "support:requester-789" {
			t.Fatal("a shared-email candidate became a starting record")
		}
	}
	paths, _ := Traverse(g, starts, orderPlan())
	for _, p := range paths {
		if p[len(p)-1].To == "ticket:55" {
			t.Fatal("the unresolved requester's ticket reached context")
		}
	}
}

func TestRevokeIsReversibleAndAuditable(t *testing.T) {
	r, _ := demo()
	if !r.Revoke("customer:789", "billing:account-456") {
		t.Fatal("revoke found no accepted assertion")
	}
	for _, s := range r.Records("customer:789") {
		if s == "billing:account-456" {
			t.Fatal("revoked record still resolves to the entity")
		}
	}
	var kept bool
	for _, a := range r.Assertions {
		if a.Record == "billing:account-456" && a.Status == "revoked" &&
			a.PolicyVersion == "customer-resolution-v3" && len(a.Evidence) == 1 {
			kept = true
		}
	}
	if !kept {
		t.Fatal("revoked assertion lost its history")
	}
}

func TestTraversalAuthorizesDuringExpansion(t *testing.T) {
	r, g := demo()
	paths, excluded := Traverse(g, r.Records("customer:789"), orderPlan())
	for _, p := range paths {
		for _, e := range p {
			if g.Nodes[e.To].Tenant != "acme" {
				t.Fatalf("path reached another tenant's node %s", e.To)
			}
		}
	}
	if !hasExclusion(excluded, "carrier:partner-5", "unauthorized node") {
		t.Error("cross-tenant neighbor was not recorded as excluded")
	}
	if !hasExclusion(excluded, "billing:account-999", "type not allowed") {
		t.Error("similarity edge was not recorded as excluded")
	}
}

func TestTraversalTerminatesOnCyclesAndBudgets(t *testing.T) {
	r, g := demo()
	plan := orderPlan()
	paths, _ := Traverse(g, r.Records("customer:789"), plan)
	seen := map[string]bool{}
	for _, p := range paths {
		if len(p) > plan.MaxDepth {
			t.Fatalf("path depth %d exceeds %d", len(p), plan.MaxDepth)
		}
		end := p[len(p)-1].To
		if seen[end] {
			t.Fatalf("node %s returned twice: cycle not handled", end)
		}
		seen[end] = true
	}

	plan.MaxDepth = 1
	shallow, _ := Traverse(g, r.Records("customer:789"), plan)
	if len(shallow) != 1 || shallow[0][0].To != "order:1001" {
		t.Fatalf("depth 1 should return only the order, got %v", shallow)
	}

	plan.MaxDepth, plan.MaxNodes = 3, 3
	_, excluded := Traverse(g, r.Records("customer:789"), plan)
	var budget bool
	for _, x := range excluded {
		budget = budget || x.Reason == "node budget"
	}
	if !budget {
		t.Error("node budget was not enforced and recorded")
	}
}

func hasExclusion(xs []Exclusion, to, reason string) bool {
	for _, x := range xs {
		if x.Edge.To == to && x.Reason == reason {
			return true
		}
	}
	return false
}
