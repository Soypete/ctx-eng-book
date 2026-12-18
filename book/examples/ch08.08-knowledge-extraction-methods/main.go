// Command extract routes each field of an incident ticket to the cheapest
// method that fits it, then sends every candidate through one shared
// validation contract. The "model" is a fake: no network, no LLM.
package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Method names the mechanism that proposed a candidate.
type Method string

const (
	Rule  Method = "rule"
	Model Method = "model"
)

// Candidate is a proposal, not a fact. It carries the exact source text that
// supports it and the method version that produced it, so it can be replayed.
type Candidate struct {
	Field         string
	Value         string
	Span          string // exact text from the source document
	Method        Method
	MethodVersion string
	Abstain       bool // the extractor declined to answer
}

// Decision is the promotion outcome for one candidate.
type Decision string

const (
	Accept Decision = "accept"
	Review Decision = "review"
	Reject Decision = "reject"
)

// FieldRule is the contract for one field: a value check and whether the
// field is consequential enough that model proposals always go to a human.
type FieldRule struct {
	Check       func(string) bool
	ReviewModel bool
}

// Contract is versioned and shared by every extraction method.
type Contract struct {
	Version string
	Fields  map[string]FieldRule
}

// Validate applies the same checks no matter which method proposed c.
func (k Contract) Validate(doc string, c Candidate) (Decision, string) {
	rule, ok := k.Fields[c.Field]
	// The same checks run whether a rule or a model proposed c.
	switch {
	case !ok:
		return Reject, "field not in contract " + k.Version
	case c.MethodVersion == "":
		return Reject, "no method version: cannot replay"
	case c.Abstain:
		return Review, "extractor abstained"
	case c.Span == "" || !strings.Contains(doc, c.Span):
		return Reject, "span not found in source"
	case !rule.Check(c.Value):
		return Reject, "value fails field check"
	case c.Method == Model && rule.ReviewModel:
		return Review, "consequential field from a model"
	}
	return Accept, "passed contract " + k.Version
}

var ticketRE = regexp.MustCompile(`\bINC-\d{4,}\b`)
var dateRE = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)

// ticketID is a deterministic parser: stable format, explicit behavior.
func ticketID(doc string) Candidate {
	m := ticketRE.FindString(doc)
	return Candidate{Field: "ticket_id", Value: m, Span: m, Method: Rule, MethodVersion: "ticket-re/1", Abstain: m == ""}
}

// openedOn parses an ISO date and normalizes nothing it cannot read.
func openedOn(doc string) Candidate {
	m := dateRE.FindString(doc)
	return Candidate{Field: "opened_on", Value: m, Span: m, Method: Rule, MethodVersion: "iso-date/1", Abstain: m == ""}
}

// Extractor proposes candidates for a field from one document.
type Extractor func(doc string) []Candidate

// Route assigns one extraction method to each field.
type Route map[string]Extractor

// Run extracts every routed field and validates every candidate.
func Run(doc string, k Contract, r Route, fields []string) []Result {
	var out []Result
	for _, f := range fields {
		for _, c := range r[f](doc) {
			d, why := k.Validate(doc, c)
			out = append(out, Result{c, d, why})
		}
	}
	return out
}

// Result pairs a candidate with its decision and reason.
type Result struct {
	Candidate Candidate
	Decision  Decision
	Reason    string
}

func isISODate(s string) bool { _, err := time.Parse("2006-01-02", s); return err == nil }

// DefaultContract is the shared contract for incident tickets.
func DefaultContract() Contract {
	return Contract{Version: "incident/3", Fields: map[string]FieldRule{
		"ticket_id": {Check: ticketRE.MatchString},
		"opened_on": {Check: isISODate},
		"cause":     {Check: func(s string) bool { return s != "" }, ReviewModel: true},
	}}
}

// fakeModel stands in for a language-model extractor. It returns one cause
// supported by the text and one it invented.
func fakeModel(doc string) []Candidate {
	return []Candidate{
		{Field: "cause", Value: "expired TLS certificate on the payments gateway", Span: "the payments gateway certificate had expired", Method: Model, MethodVersion: "fake-llm/2026-11"},
		{Field: "cause", Value: "database failover", Span: "the primary database failed over", Method: Model, MethodVersion: "fake-llm/2026-11"},
	}
}

// DefaultRoute: rules for stable formats, the model only for open language.
func DefaultRoute(model Extractor) Route {
	return Route{
		"ticket_id": func(d string) []Candidate { return []Candidate{ticketID(d)} },
		"opened_on": func(d string) []Candidate { return []Candidate{openedOn(d)} },
		"cause":     model,
	}
}

const sampleTicket = `INC-20431 opened 2026-11-02 by the on-call engineer.
Checkout returned 502s for about forty minutes. Responders found that
the payments gateway certificate had expired; rotation restored traffic.`

func main() {
	fields := []string{"ticket_id", "opened_on", "cause"}
	for _, r := range Run(sampleTicket, DefaultContract(), DefaultRoute(fakeModel), fields) {
		fmt.Printf("%-9s %-6s %-7s %q (%s)\n", r.Candidate.Field, r.Candidate.Method, r.Decision, r.Candidate.Value, r.Reason)
	}
}
