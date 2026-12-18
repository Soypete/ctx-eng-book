// Package main shows entity resolution as a reversible, evidence-bearing
// assertion and graph traversal as a scoped, authorized query plan.
//
// All records, tenants, and identifiers are invented.
package main

// Decision is the routing outcome of one resolution candidate.
type Decision string

const (
	Accept Decision = "accept" // reversible link under policy
	Review Decision = "review" // ambiguous: a person decides, or it stays unresolved
	Reject Decision = "reject" // keep the records separate
)

// Evidence is what a candidate pair has in common. The fields are ordered
// from strongest to weakest signal.
type Evidence struct {
	VerifiedLink    bool    // a source-owned, verified cross-system link
	SharedEmail     bool    // can be a household inbox, recycled, or mistyped
	NameSimilarity  float64 // fuzzy string score in [0, 1]
	SharedNeighbors int     // common employer, address, or service
}

// Decide routes a candidate by evidence tier. Only a verified link is strong
// enough to accept automatically; weaker signals can generate a review, never
// a merge.
func Decide(e Evidence) Decision {
	switch {
	case e.VerifiedLink:
		return Accept
	case e.SharedEmail || e.NameSimilarity >= 0.85 || e.SharedNeighbors > 0:
		return Review
	default:
		return Reject
	}
}

// Assertion links a preserved source record to a domain entity. It is data,
// not a destructive merge, so it can be revoked and replayed.
type Assertion struct {
	Entity        string
	Record        string
	Method        string
	Evidence      []string
	PolicyVersion string
	Status        string // accepted, review, revoked
}

// Resolver holds resolution assertions. Source records are never rewritten.
type Resolver struct {
	Policy     string
	Assertions []Assertion
}

// Propose records a candidate link with the status its evidence earns.
// Rejected candidates leave no assertion: the records stay separate.
func (r *Resolver) Propose(entity, record, method string, e Evidence, refs ...string) Decision {
	d := Decide(e)
	if d == Reject {
		return d
	}
	status := "review"
	if d == Accept {
		status = "accepted"
	}
	r.Assertions = append(r.Assertions, Assertion{
		Entity: entity, Record: record, Method: method,
		Evidence: refs, PolicyVersion: r.Policy, Status: status,
	})
	return d
}

// Records returns the source records accepted for an entity. Records under
// review are not part of the entity's context.
func (r *Resolver) Records(entity string) []string {
	var out []string
	for _, a := range r.Assertions {
		if a.Entity == entity && a.Status == "accepted" {
			out = append(out, a.Record)
		}
	}
	return out
}

// Revoke undoes a mistaken link. The assertion stays in history with its
// evidence so the decision can still be audited.
func (r *Resolver) Revoke(entity, record string) bool {
	for i, a := range r.Assertions {
		if a.Entity == entity && a.Record == record && a.Status == "accepted" {
			r.Assertions[i].Status = "revoked"
			return true
		}
	}
	return false
}
