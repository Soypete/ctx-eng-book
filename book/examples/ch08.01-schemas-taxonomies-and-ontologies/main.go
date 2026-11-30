// Command supply compares a flat "vendor supplies product" edge with a
// supply-agreement record that keeps region, effective time, and source.
// All data is invented.
package main

import (
	"errors"
	"fmt"
	"time"
)

// Edge is the flat triple: subject, predicate, object. It answers
// "is there a relationship?" and nothing else.
type Edge struct {
	Subject, Predicate, Object string
}

// Agreement gives the supply assertion its own identity so its
// qualifiers are data instead of something a model has to guess.
type Agreement struct {
	ID            string
	Supplier      string // namespaced vendor ID, e.g. vendor:acme-industrial
	Product       string
	Region        string
	EffectiveFrom time.Time
	EffectiveTo   time.Time // zero means open-ended
	Source        string    // the contract that asserts this
}

// ErrAmbiguousName is returned when a display name maps to more than one ID.
var ErrAmbiguousName = errors.New("ambiguous vendor name")

// ResolveVendor maps a display name to exactly one vendor ID or fails.
// A name like "Acme" is not an identity.
func ResolveVendor(names map[string][]string, name string) (string, error) {
	ids := names[name]
	switch len(ids) {
	case 0:
		return "", fmt.Errorf("unknown vendor %q", name)
	case 1:
		return ids[0], nil
	default:
		return "", fmt.Errorf("%w: %q matches %v", ErrAmbiguousName, name, ids)
	}
}

// FlatSupplies answers the question the flat edge can answer.
func FlatSupplies(edges []Edge, vendor, product string) bool {
	for _, e := range edges {
		if e.Subject == vendor && e.Predicate == "supplies" && e.Object == product {
			return true
		}
	}
	return false
}

// Validate is a closed-world acceptance check: a record missing any field
// the decision needs is rejected, not inferred.
func Validate(a Agreement) error {
	switch {
	case a.ID == "", a.Supplier == "", a.Product == "", a.Region == "":
		return fmt.Errorf("agreement %q: missing identity field", a.ID)
	case a.EffectiveFrom.IsZero():
		return fmt.Errorf("agreement %q: missing effectiveFrom", a.ID)
	case a.Source == "":
		return fmt.Errorf("agreement %q: missing source", a.ID)
	case !a.EffectiveTo.IsZero() && !a.EffectiveTo.After(a.EffectiveFrom):
		return fmt.Errorf("agreement %q: effectiveTo before effectiveFrom", a.ID)
	}
	return nil
}

// CanSupply returns the agreement that authorizes this order, or an error.
// The decision depends on region and time, so the lookup does too.
func CanSupply(agreements []Agreement, vendor, product, region string, at time.Time) (Agreement, error) {
	for _, a := range agreements {
		if Validate(a) != nil {
			continue // invalid records never become evidence
		}
		active := !at.Before(a.EffectiveFrom) && (a.EffectiveTo.IsZero() || at.Before(a.EffectiveTo))
		if a.Supplier == vendor && a.Product == product && a.Region == region && active {
			return a, nil
		}
	}
	return Agreement{}, fmt.Errorf("no active agreement: %s %s %s at %s",
		vendor, product, region, at.Format("2006-01-02"))
}

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func main() {
	names := map[string][]string{
		"Acme": {"vendor:acme-industrial", "vendor:acme-foods"},
	}
	edges := []Edge{{"vendor:acme-industrial", "supplies", "product:bolt-17"}}
	agreements := []Agreement{{
		ID: "supply-agreement:981", Supplier: "vendor:acme-industrial",
		Product: "product:bolt-17", Region: "region:east",
		EffectiveFrom: day("2026-01-01"), EffectiveTo: day("2026-07-01"),
		Source: "contract:44",
	}}

	if _, err := ResolveVendor(names, "Acme"); err != nil {
		fmt.Println("resolve:", err)
	}
	vendor := "vendor:acme-industrial"
	at := day("2026-12-28")
	fmt.Println("flat edge says supplies:", FlatSupplies(edges, vendor, "product:bolt-17"))
	if _, err := CanSupply(agreements, vendor, "product:bolt-17", "region:west", at); err != nil {
		fmt.Println("agreement check:", err)
	}
}
