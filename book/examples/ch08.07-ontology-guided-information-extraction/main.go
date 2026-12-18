// Command extraction-contract compiles a task-specific extraction contract from
// a small ontology and decides what happens to model-proposed facts.
//
// The model is faked: candidates are hard-coded, as if a language model had
// read the meeting note below. All names and data are invented.
package main

import (
	"fmt"
	"strings"
)

// Relation is one ontology relationship with its direction: Subject type
// (domain) to Object type (range).
type Relation struct {
	Name   string
	Domain string
	Range  string
}

// Ontology is the design-time semantic source. It knows more than any one
// extraction task needs.
type Ontology struct {
	Version   string
	Relations map[string]Relation
}

// Contract is the subset of the ontology one document class is allowed to
// produce, plus the evidence rules every candidate must meet.
type Contract struct {
	OntologyVersion string
	Task            string
	Relations       map[string]Relation
}

// Candidate is a proposed fact. It is not graph state until Decide accepts it.
type Candidate struct {
	Subject, SubjectType string
	Predicate            string
	Object, ObjectType   string
	Negated              bool   // the source denies the relationship
	Span                 string // the exact source text the fact came from
}

// Outcome values. Accept means "passed the deterministic checks", not "true".
const (
	Accept     = "accept"
	Review     = "review"
	Quarantine = "quarantine"
)

// Decision is an outcome and the reason a reviewer will see.
type Decision struct {
	Outcome string
	Reason  string
}

// Compile copies only the named relations into a contract. Unknown names are
// a build error, so a contract cannot silently promise a relation the ontology
// does not define.
func Compile(o Ontology, task string, names ...string) (Contract, error) {
	c := Contract{OntologyVersion: o.Version, Task: task, Relations: map[string]Relation{}}
	for _, n := range names {
		r, ok := o.Relations[n]
		if !ok {
			return Contract{}, fmt.Errorf("relation %q is not in ontology %s", n, o.Version)
		}
		c.Relations[n] = r
	}
	return c, nil
}

// negationCues is a deliberately cheap check. It routes suspicious spans to a
// person; it does not prove what the source asserted.
var negationCues = []string{"no longer", "not ", "never ", "stopped "}

// Decide applies the contract to one candidate. It never edits the contract:
// novelty goes to review instead of becoming a new relation type.
func (c Contract) Decide(source string, x Candidate) Decision {
	// No span in the document means nothing to verify: reject it.
	if x.Span == "" || !strings.Contains(source, x.Span) {
		return Decision{Quarantine, "no source span found in the document"}
	}
	// Novelty goes to a person. Decide never adds a relationship type.
	r, ok := c.Relations[x.Predicate]
	if !ok {
		return Decision{Review, "outside contract " + c.Task}
	}
	// Domain and range catch direction errors, not false statements.
	if x.SubjectType != r.Domain || x.ObjectType != r.Range {
		return Decision{Quarantine, "wrong direction for " + r.Name}
	}
	if !x.Negated && hasNegationCue(x.Span) {
		return Decision{Review, "span reads as a negation but the fact is positive"}
	}
	return Decision{Accept, "valid shape with a source span; entailment review still applies"}
}

func hasNegationCue(span string) bool {
	s := strings.ToLower(span)
	for _, cue := range negationCues {
		if strings.Contains(s, cue) {
			return true
		}
	}
	return false
}

// Note is an invented meeting note the fake extractor read.
const Note = "Priya is no longer reporting to Sam; she moved to Lee's team in March. " +
	"Priya works on Atlas. She is also mentoring two interns this quarter."

// OrgOntology is a tiny invented ontology. hired_by exists in the ontology
// but is not part of the meeting-note contract.
var OrgOntology = Ontology{
	Version: "org-v3",
	Relations: map[string]Relation{
		"reports_to": {"reports_to", "Person", "Person"},
		"works_on":   {"works_on", "Person", "Project"},
		"member_of":  {"member_of", "Person", "Team"},
		"hired_by":   {"hired_by", "Person", "Company"},
	},
}

// Proposals stand in for model output on Note.
var Proposals = []Candidate{
	{"Priya", "Person", "reports_to", "Sam", "Person", false, "Priya is no longer reporting to Sam"},
	{"Priya", "Person", "member_of", "Lee's team", "Team", false, "she moved to Lee's team in March"},
	{"Priya", "Person", "works_on", "Atlas", "Project", false, "Priya works on Atlas"},
	{"Priya", "Person", "mentors", "interns", "Person", false, "She is also mentoring two interns"},
	{"Priya", "Person", "reports_to", "Atlas", "Project", false, "Priya works on Atlas"},
	{"Priya", "Person", "hired_by", "Initech", "Company", false, "Priya joined Initech in 2021"},
}

func main() {
	c, err := Compile(OrgOntology, "meeting-notes/v1", "reports_to", "works_on", "member_of")
	if err != nil {
		panic(err)
	}
	fmt.Printf("contract %s from ontology %s\n", c.Task, c.OntologyVersion)
	for _, x := range Proposals {
		d := c.Decide(Note, x)
		fmt.Printf("%-10s %s %s %s: %s\n", d.Outcome, x.Subject, x.Predicate, x.Object, d.Reason)
	}
}
