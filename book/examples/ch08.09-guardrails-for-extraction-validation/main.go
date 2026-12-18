// Command guardrails runs extracted graph proposals through named validation
// gates and records why each one was accepted, sent to review, or rejected.
//
// All data is invented. No model is called: the proposals stand in for what
// any extractor (rule, tagger, OpenIE, or language model) might emit.
package main

import (
	"fmt"
	"strings"
)

// Decision is the promotion outcome for one proposal.
type Decision string

const (
	Accept Decision = "accept"
	Review Decision = "review"
	Reject Decision = "reject"
)

// Source is a document the extractor read.
type Source struct {
	ID     string
	Tenant string
	Class  string // e.g. "crm_record", "support_ticket", "access_admin_log"
	Text   string
}

// Proposal is one candidate graph statement from an extractor.
type Proposal struct {
	Subject, Predicate, Object string
	Tenant                     string
	SourceID                   string
	Span                       string  // exact passage the extractor cited
	Confidence                 float64 // extractor's own score; recorded, never used to accept
	ExtractorVersion           string
}

// Entity is a resolved node in the graph.
type Entity struct {
	ID, Type, Tenant string
}

// Rule describes one predicate the application allows.
type Rule struct {
	SubjectType, ObjectType string
	AllowedSources          []string // source classes permitted to support it
	HighConsequence         bool     // false acceptance is expensive: needs review
}

// Catalog is the application's contract for what the graph may hold.
type Catalog struct {
	Rules    map[string]Rule
	Entities map[string][]Entity // surface name -> candidate entities
	Sources  map[string]Source
}

// GateResult is one named check and its outcome.
type GateResult struct {
	Gate     string
	Decision Decision
	Reason   string
}

// Record is the decision record retained for every proposal.
type Record struct {
	Proposal Proposal
	Gates    []GateResult
	Final    Decision
}

type gate struct {
	name  string
	check func(Catalog, Proposal) (Decision, string)
}

var gates = []gate{
	{"structural", structural},
	{"semantic", semantic},
	{"source", sourceSupport},
	{"identity", identity},
	{"authority", authority},
	{"promotion", promotion},
}

// Validate runs every gate in order. A reject stops the chain; a review is
// remembered but later gates still run so the record shows every problem.
func Validate(c Catalog, p Proposal) Record {
	rec := Record{Proposal: p, Final: Accept}
	for _, g := range gates {
		d, why := g.check(c, p)
		rec.Gates = append(rec.Gates, GateResult{g.name, d, why})
		if d == Reject { // stop: later gates can't rescue it
			rec.Final = Reject
			return rec
		}
		if d == Review { // remember, but keep checking
			rec.Final = Review
		}
	}
	return rec
}

func structural(c Catalog, p Proposal) (Decision, string) {
	if p.Subject == "" || p.Predicate == "" || p.Object == "" || p.SourceID == "" || p.Span == "" {
		return Reject, "missing required field"
	}
	if _, ok := c.Rules[p.Predicate]; !ok {
		return Reject, "predicate not in contract: " + p.Predicate
	}
	return Accept, "well-formed"
}

func semantic(c Catalog, p Proposal) (Decision, string) {
	r := c.Rules[p.Predicate]
	s, o := c.Entities[p.Subject], c.Entities[p.Object]
	if len(s) == 0 || len(o) == 0 {
		return Review, "endpoint not yet known to the graph"
	}
	if !anyType(s, r.SubjectType) || !anyType(o, r.ObjectType) {
		return Reject, fmt.Sprintf("%s expects %s -> %s", p.Predicate, r.SubjectType, r.ObjectType)
	}
	return Accept, "types fit predicate"
}

var negationCues = []string{" not ", "n't ", " no longer ", " never ", " declined ", " cancelled "}

func sourceSupport(c Catalog, p Proposal) (Decision, string) {
	src, ok := c.Sources[p.SourceID]
	if !ok || !strings.Contains(src.Text, p.Span) {
		return Reject, "cited span not found in source"
	}
	span := " " + strings.ToLower(p.Span) + " "
	if !strings.Contains(span, strings.ToLower(p.Subject)) || !strings.Contains(span, strings.ToLower(p.Object)) {
		return Reject, "span does not mention both endpoints"
	}
	for _, cue := range negationCues {
		if strings.Contains(span, cue) {
			return Reject, "span negates the relation (" + strings.TrimSpace(cue) + ")"
		}
	}
	return Accept, "span present and affirmative"
}

func identity(c Catalog, p Proposal) (Decision, string) {
	for _, name := range []string{p.Subject, p.Object} {
		var inTenant []Entity
		for _, e := range c.Entities[name] {
			if e.Tenant == p.Tenant {
				inTenant = append(inTenant, e)
			}
		}
		switch {
		case len(c.Entities[name]) > 0 && len(inTenant) == 0:
			return Reject, name + " resolves only outside tenant " + p.Tenant
		case len(inTenant) > 1:
			return Review, name + " is ambiguous in tenant " + p.Tenant
		}
	}
	if src := c.Sources[p.SourceID]; src.Tenant != p.Tenant {
		return Reject, "source belongs to another tenant"
	}
	return Accept, "endpoints resolve in tenant"
}

func authority(c Catalog, p Proposal) (Decision, string) {
	class := c.Sources[p.SourceID].Class
	for _, allowed := range c.Rules[p.Predicate].AllowedSources {
		if class == allowed {
			return Accept, class + " may support " + p.Predicate
		}
	}
	return Reject, class + " may not support " + p.Predicate
}

// promotion decides by consequence, not by the extractor's confidence.
func promotion(c Catalog, p Proposal) (Decision, string) {
	if c.Rules[p.Predicate].HighConsequence {
		return Review, fmt.Sprintf("high-consequence predicate; confidence %.2f does not auto-accept", p.Confidence)
	}
	return Accept, "low-consequence predicate under policy"
}

func anyType(es []Entity, t string) bool {
	for _, e := range es {
		if e.Type == t {
			return true
		}
	}
	return false
}

// Demo is the invented catalog used by main and the tests.
func Demo() Catalog {
	return Catalog{
		Rules: map[string]Rule{
			"renews_with": {SubjectType: "company", ObjectType: "company",
				AllowedSources: []string{"crm_record", "support_ticket"}},
			"has_admin_access": {SubjectType: "person", ObjectType: "system",
				AllowedSources: []string{"access_admin_log"}, HighConsequence: true},
		},
		Entities: map[string][]Entity{
			"Acme":    {{"org:acme", "company", "t1"}},
			"Globex":  {{"org:globex", "company", "t1"}},
			"Initech": {{"org:initech", "company", "t2"}},
			"Dana":    {{"person:dana-1", "person", "t1"}},
			"Billing": {{"sys:billing", "system", "t1"}},
		},
		Sources: map[string]Source{
			"tkt-1": {"tkt-1", "t1", "support_ticket", "Acme renews with Globex for another year."},
			"tkt-2": {"tkt-2", "t1", "support_ticket", "Acme is not renewing with Globex this cycle."},
			"tkt-3": {"tkt-3", "t1", "support_ticket", "Dana asked for admin access to Billing."},
			"log-1": {"log-1", "t1", "access_admin_log", "Granted: Dana admin access to Billing."},
		},
	}
}

func main() {
	c := Demo()
	proposals := []Proposal{
		{"Acme", "renews_with", "Globex", "t1", "tkt-1", "Acme renews with Globex", 0.81, "llm-v3"},
		{"Acme", "renews_with", "Globex", "t1", "tkt-2", "Acme is not renewing with Globex", 0.97, "llm-v3"},
		{"Dana", "has_admin_access", "Billing", "t1", "tkt-3", "Dana asked for admin access to Billing", 0.99, "llm-v3"},
		{"Dana", "has_admin_access", "Billing", "t1", "log-1", "Dana admin access to Billing", 0.62, "rule-v1"},
	}
	for _, p := range proposals {
		rec := Validate(c, p)
		last := rec.Gates[len(rec.Gates)-1]
		fmt.Printf("%-6s %s %s %s (%s, conf %.2f) at %s gate: %s\n",
			rec.Final, p.Subject, p.Predicate, p.Object, p.SourceID, p.Confidence, last.Gate, last.Reason)
	}
}
