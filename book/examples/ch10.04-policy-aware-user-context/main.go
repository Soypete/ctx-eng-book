// Command policyctx shows that read access is not permission for every use.
//
// The host binds who is asking, for which purpose, and which operation is
// requested before any personal state is retrieved. Each field carries the
// purposes and uses its policy permits. Store adapters report whether they
// enforced a restriction; "unsupported" is treated as a stop, not a pass.
// All data is invented.
package main

import (
	"fmt"
	"strings"
)

// Use is what the system will do with a field once it has it.
type Use string

const (
	UseInContext Use = "in_context" // shown to the model for this invocation
	UsePersist   Use = "persist"    // written to durable memory or a profile
	UseInfer     Use = "infer"      // used to derive new state (segments, scores)
)

// Binding is the trusted request contract. The host fills it from the
// authenticated session and the calling workflow, never from model output.
type Binding struct {
	Principal     string
	Tenant        string
	Purpose       string
	PolicyVersion string
}

// FieldPolicy says which purposes may use a field, and how.
type FieldPolicy struct {
	Purposes map[string][]Use
	Consent  bool // the policy basis is still in force
	Version  string
}

// Enforcement is what a store adapter reports about a requested restriction.
type Enforcement string

const (
	Enforced    Enforcement = "enforced"
	Unsupported Enforcement = "unsupported"
	Failed      Enforcement = "failed"
)

// Decision is the policy decision point's answer for one field and one use.
type Decision struct {
	Allow  bool
	Reason string
}

// Decide checks purpose, use, consent, and policy version for one field.
// The host builds b from the session; the model never fills these fields.
func Decide(b Binding, p FieldPolicy, use Use) Decision {
	if !p.Consent {
		return Decision{false, "policy basis revoked"}
	}
	if p.Version != b.PolicyVersion {
		return Decision{false, "stale policy version"}
	}
	for _, u := range p.Purposes[b.Purpose] { // purpose AND use, not just "can read"
		if u == use {
			return Decision{true, "permitted"}
		}
	}
	return Decision{false, string(use) + " not permitted for " + b.Purpose}
}

// Item is one candidate field for the model's context.
type Item struct {
	Field       string
	Value       string
	Enforcement Enforcement // reported by the store adapter that returned it
}

// Assemble builds the in-context set and fails closed on unenforced items.
// It returns the admitted items and the reasons anything was dropped or stopped.
func Assemble(b Binding, policies map[string]FieldPolicy, items []Item) ([]Item, []string, error) {
	var admitted []Item
	var dropped []string
	for _, it := range items {
		if it.Enforcement != Enforced {
			// The store could not uphold the restriction: stop, do not guess.
			return nil, dropped, fmt.Errorf("%s: restriction %s at store", it.Field, it.Enforcement)
		}
		p, ok := policies[it.Field]
		if !ok {
			dropped = append(dropped, it.Field+": no policy")
			continue
		}
		if d := Decide(b, p, UseInContext); !d.Allow {
			dropped = append(dropped, it.Field+": "+d.Reason)
			continue
		}
		admitted = append(admitted, it)
	}
	return admitted, dropped, nil
}

func main() {
	policies := map[string]FieldPolicy{
		"shipping_address": {
			Purposes: map[string][]Use{"shipment_support": {UseInContext}},
			Consent:  true, Version: "v7",
		},
		"marketing_opt_in": {
			Purposes: map[string][]Use{"marketing": {UseInContext, UseInfer}},
			Consent:  false, Version: "v7",
		},
	}
	items := []Item{
		{"shipping_address", "123 Example Ln", Enforced},
		{"marketing_opt_in", "false", Enforced},
	}

	support := Binding{"agent-17", "acme", "shipment_support", "v7"}
	got, dropped, err := Assemble(support, policies, items)
	fmt.Println("support context:", names(got), "dropped:", dropped, "err:", err)

	marketing := support
	marketing.Purpose = "marketing"
	got, dropped, err = Assemble(marketing, policies, items)
	fmt.Println("marketing context:", names(got), "dropped:", dropped, "err:", err)

	fmt.Println("persist address to memory:", Decide(support, policies["shipping_address"], UsePersist).Reason)
}

func names(items []Item) string {
	var s []string
	for _, it := range items {
		s = append(s, it.Field)
	}
	return "[" + strings.Join(s, " ") + "]"
}
