package main

import "testing"

func contract(t *testing.T) Contract {
	t.Helper()
	c, err := Compile(OrgOntology, "meeting-notes/v1", "reports_to", "works_on", "member_of")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCompileKeepsOnlyTheTaskSubset(t *testing.T) {
	c := contract(t)
	if len(c.Relations) != 3 {
		t.Fatalf("contract has %d relations, want 3", len(c.Relations))
	}
	if _, ok := c.Relations["hired_by"]; ok {
		t.Fatal("hired_by is in the ontology but should not be in the meeting-note contract")
	}
	if c.OntologyVersion != "org-v3" {
		t.Fatalf("contract lost its ontology version: %q", c.OntologyVersion)
	}
}

func TestCompileRejectsUnknownRelation(t *testing.T) {
	if _, err := Compile(OrgOntology, "bad", "manages"); err == nil {
		t.Fatal("compiling a relation the ontology lacks should fail")
	}
}

func TestDecide(t *testing.T) {
	c := contract(t)
	cases := []struct {
		name string
		x    Candidate
		want string
	}{
		{"valid and spanned", Proposals[2], Accept},
		{"denied relationship emitted as positive", Proposals[0], Review},
		{"out-of-model concept", Proposals[3], Review},
		{"wrong range", Proposals[4], Quarantine},
		{"span not in the source", Proposals[5], Quarantine},
		{"in ontology but outside contract", Candidate{"Priya", "Person", "hired_by", "Initech", "Company", false, "Priya works on Atlas"}, Review},
		{"negation recorded as negation", Candidate{"Priya", "Person", "reports_to", "Sam", "Person", true, "Priya is no longer reporting to Sam"}, Accept},
		{"missing span", Candidate{"Priya", "Person", "works_on", "Atlas", "Project", false, ""}, Quarantine},
	}
	for _, tc := range cases {
		if got := c.Decide(Note, tc.x).Outcome; got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestNoveltyDoesNotExtendTheContract(t *testing.T) {
	c := contract(t)
	for i := 0; i < 5; i++ {
		c.Decide(Note, Proposals[3]) // the extractor keeps proposing "mentors"
	}
	if _, ok := c.Relations["mentors"]; ok || len(c.Relations) != 3 {
		t.Fatal("repeated novel proposals must not add a relation type")
	}
	if _, ok := OrgOntology.Relations["mentors"]; ok {
		t.Fatal("repeated novel proposals must not change the ontology")
	}
}
