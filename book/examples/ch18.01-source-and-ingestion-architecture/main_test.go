package main

import (
	"reflect"
	"testing"
)

type syncFunc func(Index, Listing, int) Report

func runTwice(sync syncFunc) (Index, Report, []Doc) {
	before, after, _ := fixtures()
	idx := Index{}
	sync(idx, Listing{before, true}, firstRun)
	r := sync(idx, Listing{after, true}, secondRun)
	return idx, r, after
}

// The post's claim: the job reports OK while the index disagrees with the source.
func TestHashJobReportsOKWithAWrongIndex(t *testing.T) {
	idx, r, after := runTwice(syncByHash)
	if r.Status != "OK" {
		t.Fatalf("status = %q, want OK", r.Status)
	}
	if r.Outcomes["escalation-notes"].Text != Unchanged {
		t.Errorf("permission change: got %q, want unchanged", r.Outcomes["escalation-notes"])
	}
	open := drift(idx, after)
	for _, id := range []string{"escalation-notes", "promo-terms", "warranty"} {
		if open[id] == "" {
			t.Errorf("%s: want drift", id)
		}
	}
	if open["price-sheet"] != "" {
		t.Error("the text correction should have arrived")
	}
}

func TestContractCarriesEveryKindOfChange(t *testing.T) {
	idx, r, after := runTwice(syncByContract)
	want := map[string]Result{
		"price-sheet": {Indexed, false}, "escalation-notes": {Unchanged, true}, "promo-terms": {Removed, false},
		"warranty": {Quarantined, false}, "returns-guide": {Unchanged, false},
	}
	if !reflect.DeepEqual(r.Outcomes, want) {
		t.Errorf("outcomes = %v, want %v", r.Outcomes, want)
	}
	if got := visible(idx, "support", nil); !reflect.DeepEqual(got, []string{"price-sheet", "returns-guide", "warranty"}) {
		t.Errorf("support sees %v", got)
	}
	open := drift(idx, after)
	if len(open) != 1 || open["warranty"] == "" {
		t.Errorf("drift = %v, want only the quarantined warranty", open)
	}
}

// A quarantined document is a known problem, so the job must not report OK.
func TestQuarantineKeepsGoodTextAndStaysLoud(t *testing.T) {
	idx, r, _ := runTwice(syncByContract)
	if idx["warranty"].Rows[0].Text != "Warranty covers parts." || idx["warranty"].SourceVersion != 1 {
		t.Errorf("last good text lost: %+v", idx["warranty"])
	}
	if r.Status == "OK" {
		t.Error("status = OK with a quarantined document")
	}
}

// One run moves a document to HR and breaks its export. Both must be reported,
// and the last good text must not stay open to support.
func TestBrokenExportCannotHideNewReaders(t *testing.T) {
	idx := Index{}
	syncByContract(idx, Listing{[]Doc{{"a", "acme", 1, "support", "text"}}, true}, firstRun)
	r := syncByContract(idx, Listing{[]Doc{{"a", "acme", 2, "hr", ""}}, true}, secondRun)
	if want := (Result{Quarantined, true}); r.Outcomes["a"] != want {
		t.Errorf("outcome = %+v, want %+v", r.Outcomes["a"], want)
	}
	if got := visible(idx, "support", nil); len(got) != 0 {
		t.Errorf("support still sees %v", got)
	}
	if got := visible(idx, "hr", nil); len(got) != 1 || idx["a"].Rows[0].Text != "text" {
		t.Errorf("hr should keep the last good text: %+v", idx["a"])
	}
}

func TestGoodExportClearsQuarantine(t *testing.T) {
	idx, _, after := runTwice(syncByContract)
	after[3].Version, after[3].Body = 3, "Warranty covers parts and labor."
	r := syncByContract(idx, Listing{after, true}, secondRun+60)
	if r.Status != "OK" || len(drift(idx, after)) != 0 {
		t.Errorf("status %s, drift %v", r.Status, drift(idx, after))
	}
}

// Moving the document but not its summary is still a leak, and drift must say so.
func TestReadersReachEveryRow(t *testing.T) {
	idx, _, after := runTwice(syncByContract)
	for _, row := range idx["escalation-notes"].Rows {
		if row.Scope != "hr" {
			t.Errorf("%s still readable by %s", row.Kind, row.Scope)
		}
	}
	idx["escalation-notes"].Rows[1].Scope = "support"
	if drift(idx, after)["escalation-notes"] == "" {
		t.Error("drift missed a summary with the old readers")
	}
}

func TestSearchTimeCheckClosesTheGap(t *testing.T) {
	before, after, _ := fixtures()
	idx := Index{}
	syncByContract(idx, Listing{before, true}, firstRun)
	has := func(ids []string) bool {
		for _, id := range ids {
			if id == "escalation-notes" {
				return true
			}
		}
		return false
	}
	if !has(visible(idx, "support", nil)) {
		t.Error("the copied permission should still be open before the run")
	}
	if has(visible(idx, "support", after)) {
		t.Error("the search-time check should block it")
	}
}

func TestShortListingDeletesNothing(t *testing.T) {
	before, _, _ := fixtures()
	idx := Index{}
	syncByContract(idx, Listing{before, true}, firstRun)
	r := syncByContract(idx, Listing{before[:1], false}, secondRun)
	if got := len(visible(idx, "support", nil)); got != len(before) {
		t.Errorf("support sees %d documents, want %d", got, len(before))
	}
	if r.Status == "OK" {
		t.Error("a short listing should not report OK")
	}
}

func TestRerunWritesNothing(t *testing.T) {
	before, _, _ := fixtures()
	idx := Index{}
	syncByContract(idx, Listing{before, true}, firstRun)
	r := syncByContract(idx, Listing{before, true}, secondRun)
	for id, out := range r.Outcomes {
		if out != (Result{Text: Unchanged}) {
			t.Errorf("%s: %s on an identical rerun", id, out)
		}
		if idx[id].ObservedAt != firstRun {
			t.Errorf("%s was rewritten", id)
		}
	}
}

func TestNewPipelineVersionReindexes(t *testing.T) {
	d := Doc{"a", "acme", 1, "support", "text"}
	for _, old := range []Pipeline{
		{"parser-0", "schema-1", "embedder-1"}, {"parser-1", "schema-0", "embedder-1"}, {"parser-1", "schema-1", "embedder-0"},
	} {
		rec := newRecord(d, firstRun)
		rec.Pipeline = old
		if got, _ := check(d, rec, true); got != Indexed {
			t.Errorf("%v: got %s, want indexed", old, got)
		}
	}
}
