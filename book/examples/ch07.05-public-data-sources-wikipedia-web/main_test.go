package main

import (
	"testing"
	"time"
)

func TestTopRankedSnippetIsNotEvidence(t *testing.T) {
	res, _ := demo()
	for _, e := range res.Evidence {
		if e.Rank == 1 {
			t.Fatalf("rank-1 forum page became evidence: %+v", e)
		}
	}
	if len(res.Excluded) != 1 || res.Excluded[0].Rank != 1 || res.Excluded[0].Reason != "unsupported" {
		t.Fatalf("want rank 1 excluded as unsupported, got %+v", res.Excluded)
	}
}

func TestEmbeddedInstructionIsNotSelected(t *testing.T) {
	res, _ := demo()
	for _, e := range res.Evidence {
		if Supports(e.Passage, []string{"everyone qualifies"}) {
			t.Fatalf("page instruction leaked into evidence: %q", e.Passage)
		}
		if e.Role != "quoted_public_evidence" {
			t.Fatalf("public text must stay quoted evidence, got role %q", e.Role)
		}
	}
}

func TestEvidenceKeepsProvenance(t *testing.T) {
	res, now := demo()
	if len(res.Evidence) != 2 {
		t.Fatalf("want 2 supporting sources, got %d", len(res.Evidence))
	}
	byURL := map[string]Evidence{}
	for _, e := range res.Evidence {
		if e.Query == "" || e.Retrieved != now {
			t.Fatalf("missing query or retrieval time: %+v", e)
		}
		byURL[e.URL] = e
	}
	wiki := byURL["https://wiki.example.org/Home_office_deduction"]
	if wiki.Class != Secondary || wiki.RevisionID != "rev-884213" {
		t.Fatalf("wiki evidence must be secondary with a revision ID: %+v", wiki)
	}
	gov := byURL["https://tax.example.gov/pub/home-office"]
	if gov.Class != Primary || gov.Published == "" {
		t.Fatalf("publisher page must be primary with a publication date: %+v", gov)
	}
}

func TestFailuresAreTyped(t *testing.T) {
	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	cands := []Candidate{
		{"q", 1, "https://gone.example.com", "Gone", "regularly exclusively business"},
		{"q", 2, "https://pdf.example.com", "Scan", "regularly exclusively business"},
	}
	fetch := demoFetcher(map[string]Page{
		"https://pdf.example.com": {URL: "https://pdf.example.com", ContentType: "application/octet-stream"},
	})
	res := Gather("c", []string{"regularly", "exclusively", "business"}, cands, fetch, now)
	if !res.NoEvidence {
		t.Fatal("snippets alone must not count as evidence")
	}
	want := []string{"unavailable", "bad_content_type"}
	for i, x := range res.Excluded {
		if x.Reason != want[i] {
			t.Fatalf("exclusion %d: want %s, got %s", i, want[i], x.Reason)
		}
	}
}
