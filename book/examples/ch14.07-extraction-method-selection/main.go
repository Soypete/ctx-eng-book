// Command extraction-routing routes each assertion type in a document to the
// least expensive extraction method that meets its contract, then sends every
// route through the same validation before anything is promoted.
//
// All data is invented. The "model" and "LLM" extractors are fakes: nothing
// here calls a network service.
package main

import (
	"fmt"
	"slices"
	"strings"
)

// Consequence is what happens downstream if an assertion is wrong.
type Consequence int

const (
	Display   Consequence = iota // shown to a person, easy to correct
	Automated                    // feeds an automated decision
	Payment                      // moves money or creates an obligation
)

// Route is the extraction method chosen for one assertion type.
type Route string

const (
	Parser Route = "parser"
	Rules  Route = "rules"
	Model  Route = "model"
	LLM    Route = "llm"
	Human  Route = "human"
)

// Contract is the assertion contract: what a valid assertion of this type
// looks like and what a mistake costs. Evaluated routes are recorded from
// offline evaluation on production-like data, not assumed.
type Contract struct {
	Type          string
	Labels        []string // allowed values; empty means free text
	Consequence   Consequence
	Structured    bool        // the source carries this field in a real format
	StablePattern bool        // a locally testable pattern covers it
	ModelMeets    bool        // a trained model met this contract in evaluation
	LLMMeets      bool        // an LLM met this contract in evaluation
	AutoCeiling   Consequence // highest consequence automation was evaluated for
}

// Decision is the route plus the reason, so the choice can be audited.
type Decision struct {
	Route  Route
	Reason string
}

// Choose picks the least expensive route that meets the contract.
func Choose(c Contract) Decision {
	switch {
	case c.Consequence > c.AutoCeiling: // stakes beat cheapness
		return Decision{Human, "consequence exceeds automated confidence"}
	case c.Structured:
		return Decision{Parser, "field exists in a structured format"}
	case c.StablePattern:
		return Decision{Rules, "stable, locally testable pattern"}
	case c.ModelMeets: // set by evaluation, not by optimism
		return Decision{Model, "trained model met the contract in evaluation"}
	case c.LLMMeets:
		return Decision{LLM, "LLM met the contract in evaluation"}
	default: // nothing earned it: a person decides
		return Decision{Human, "no automated route met the contract"}
	}
}

// Assertion is one extracted claim with the evidence needed to trust it.
type Assertion struct {
	Type             string
	Value            string
	Span             string // exact source text the value came from
	Route            Route
	Reason           string
	ExtractorVersion string
	PolicyVersion    string
}

// Outcome is what shared validation decided.
type Outcome struct {
	Promoted bool
	Problems []string
}

// Validate applies the same checks regardless of which route produced the
// assertion. Each check is reported separately so failures are diagnosable.
func Validate(source string, c Contract, a Assertion) Outcome {
	var problems []string
	if strings.TrimSpace(a.Value) == "" {
		problems = append(problems, "empty value")
	}
	if len(c.Labels) > 0 && !slices.Contains(c.Labels, a.Value) {
		problems = append(problems, fmt.Sprintf("label %q not allowed", a.Value))
	}
	if a.Span == "" || !strings.Contains(source, a.Span) {
		problems = append(problems, "span not found in source")
	}
	if a.Route == "" || a.ExtractorVersion == "" || a.PolicyVersion == "" {
		problems = append(problems, "route or versions not recorded")
	}
	return Outcome{Promoted: len(problems) == 0, Problems: problems}
}

// Reconcile compares two methods' outputs for the same assertion. Agreement
// is evidence, not proof, so the result still goes through Validate.
// Disagreement escalates; it is never averaged or majority-voted.
func Reconcile(a, b Assertion) (Assertion, bool) {
	if a.Value != b.Value {
		esc := a
		esc.Route = Human
		esc.Reason = fmt.Sprintf("disagreement: %s=%q vs %s=%q", a.Route, a.Value, b.Route, b.Value)
		return esc, false
	}
	return a, true
}

const policyVersion = "routing-policy-2027-03"

var contracts = []Contract{
	{Type: "invoice_number", Consequence: Automated, Structured: true, AutoCeiling: Payment},
	{Type: "due_date", Consequence: Payment, StablePattern: true, AutoCeiling: Payment},
	{Type: "party_role", Labels: []string{"supplier", "customer"}, Consequence: Automated, ModelMeets: true, AutoCeiling: Automated},
	{Type: "renewal_terms", Consequence: Display, LLMMeets: true, AutoCeiling: Automated},
	{Type: "penalty_obligation", Consequence: Payment, LLMMeets: true, AutoCeiling: Automated},
}

const source = `<InvoiceNumber>INV-0042</InvoiceNumber>
Payment due 2027-04-15. Acme Widgets (supplier) bills Example Corp.
The agreement renews for one year unless either party gives 60 days notice.
Late delivery may incur a fee as described in Schedule B.`

// fakeExtract stands in for the real extractors.
func fakeExtract(c Contract, d Decision) Assertion {
	values := map[string][2]string{
		"invoice_number": {"INV-0042", "<InvoiceNumber>INV-0042</InvoiceNumber>"},
		"due_date":       {"2027-04-15", "Payment due 2027-04-15"},
		"party_role":     {"supplier", "Acme Widgets (supplier)"},
		// The LLM paraphrases; its span is not verbatim source text.
		"renewal_terms": {"auto-renews yearly, 60-day opt out", "renews annually unless notice is given"},
	}
	v := values[c.Type]
	return Assertion{
		Type: c.Type, Value: v[0], Span: v[1],
		Route: d.Route, Reason: d.Reason,
		ExtractorVersion: string(d.Route) + "-v1", PolicyVersion: policyVersion,
	}
}

func main() {
	for _, c := range contracts {
		d := Choose(c)
		if d.Route == Human {
			fmt.Printf("%-18s -> %-6s (%s): queued for review\n", c.Type, d.Route, d.Reason)
			continue
		}
		a := fakeExtract(c, d)
		out := Validate(source, c, a)
		status := "promoted"
		if !out.Promoted {
			status = "escalated: " + strings.Join(out.Problems, "; ")
		}
		fmt.Printf("%-18s -> %-6s (%s): %s\n", c.Type, d.Route, d.Reason, status)
	}
}
