// Command ingestcontract syncs the same invented documents into two in-memory
// search indexes. One compares a hash of the text and writes what changed. The
// other compares text, processing versions, tenant, readers, and whether the
// document still exists. Both jobs finish. Only one tells you what is wrong.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// Pipeline is the code and models that turn a document into index rows. Change
// any of them and the rows must be rebuilt, even if the text is identical.
type Pipeline struct{ Parser, Schema, Embedder string }

var pipeline = Pipeline{"parser-1", "schema-1", "embedder-1"}

// Doc is one document as the source system describes it right now.
type Doc struct {
	ID, Tenant string
	Version    int
	Scope      string // the one group allowed to read it
	Body       string
}

// Listing is one read of the source. Complete is false when the read was cut
// short, so an absent document proves nothing.
type Listing struct {
	Docs     []Doc
	Complete bool
}

// Outcome says what ingestion did with one document's text.
type Outcome string

const (
	Indexed     Outcome = "indexed"
	Removed     Outcome = "removed"
	Quarantined Outcome = "quarantined"
	Unchanged   Outcome = "unchanged"
)

// Result reports the text and the readers separately, so one can't hide the other.
type Result struct {
	Text         Outcome
	ReadersMoved bool
}

func (r Result) String() string {
	switch {
	case !r.ReadersMoved:
		return string(r.Text)
	case r.Text == Unchanged:
		return "readers updated"
	default:
		return string(r.Text) + ", readers updated"
	}
}

// Row is one searchable thing made from a document. Search filters on the row's
// own Scope, so a permission change has to reach every row.
type Row struct{ Kind, Scope, Text string }

// Record holds a document's rows plus the facts needed to check them.
type Record struct {
	SourceID, Tenant string
	SourceVersion    int
	ObservedAt       int // minutes after midnight
	Digest           string
	Pipeline         Pipeline
	Scope            string
	Rows             []Row
	Gone             bool // a marker that we removed it; Rows is empty
}

// setReaders changes who can read the document and everything made from it.
func (r *Record) setReaders(tenant, scope string) {
	r.Tenant, r.Scope = tenant, scope
	for i := range r.Rows {
		r.Rows[i].Scope = scope
	}
}

// Index maps source IDs to rows.
type Index map[string]Record

// Report is what a job says about itself.
type Report struct {
	Status   string
	Outcomes map[string]Result
}

func digest(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

func newRecord(d Doc, now int) Record {
	return Record{SourceID: d.ID, Tenant: d.Tenant, SourceVersion: d.Version, ObservedAt: now,
		Digest: digest(d.Body), Pipeline: pipeline, Scope: d.Scope,
		Rows: []Row{{"chunk", d.Scope, d.Body}, {"summary", d.Scope, d.Body}}}
}

// syncByHash is the ordinary job: hash the text, write what changed, report OK.
func syncByHash(idx Index, l Listing, now int) Report {
	r := Report{Status: "OK", Outcomes: map[string]Result{}}
	for _, d := range l.Docs {
		if rec, ok := idx[d.ID]; ok && rec.Digest == digest(d.Body) {
			r.Outcomes[d.ID] = Result{Text: Unchanged}
			continue
		}
		idx[d.ID] = newRecord(d, now)
		r.Outcomes[d.ID] = Result{Text: Indexed}
	}
	return r
}

// check answers two questions separately, so a broken export can't hide a
// permission change.
func check(d Doc, rec Record, held bool) (text Outcome, readersMoved bool) {
	held = held && !rec.Gone
	readersMoved = held && (rec.Scope != d.Scope || rec.Tenant != d.Tenant)
	switch {
	case strings.TrimSpace(d.Body) == "":
		text = Quarantined // keep the last good text, if we have any
	case !held || rec.Digest != digest(d.Body) || rec.Pipeline != pipeline:
		text = Indexed
	default:
		text = Unchanged
	}
	return text, readersMoved
}

// syncByContract applies check, handles deletion, and reports what is still open.
func syncByContract(idx Index, l Listing, now int) Report {
	r := Report{Status: "OK", Outcomes: map[string]Result{}}
	listed := map[string]bool{}
	for _, d := range l.Docs {
		listed[d.ID] = true
		rec, held := idx[d.ID]
		text, moved := check(d, rec, held)
		r.Outcomes[d.ID] = Result{text, moved}
		if text == Quarantined {
			r.Status = "NEEDS ATTENTION"
		}
		switch {
		case text == Indexed:
			idx[d.ID] = newRecord(d, now)
		case moved: // applies to quarantined documents too
			rec.setReaders(d.Tenant, d.Scope)
			rec.ObservedAt = now
			idx[d.ID] = rec
		}
	}
	if !l.Complete {
		r.Status = "NEEDS ATTENTION" // a short read is not a mass deletion
		return r
	}
	for id, rec := range idx {
		if !listed[id] && !rec.Gone {
			idx[id] = Record{SourceID: id, Tenant: rec.Tenant, SourceVersion: rec.SourceVersion,
				ObservedAt: now, Gone: true}
			r.Outcomes[id] = Result{Text: Removed}
		}
	}
	return r
}

// drift compares the index with the source, row by row, and ignores what the
// job reported.
func drift(idx Index, docs []Doc) map[string]string {
	out := map[string]string{}
	listed := map[string]bool{}
	for _, d := range docs {
		listed[d.ID] = true
		if rec, ok := idx[d.ID]; !ok || rec.Gone {
			out[d.ID] = "missing from the index"
		} else if why := compare(d, rec); why != "" {
			out[d.ID] = why
		}
	}
	for id, rec := range idx {
		if !listed[id] && !rec.Gone {
			out[id] = "deleted at the source, still in the index"
		}
	}
	return out
}

// compare names the first disagreement, permissions before text.
func compare(d Doc, rec Record) string {
	if rec.Tenant != d.Tenant {
		return fmt.Sprintf("index says tenant %s, source says %s", rec.Tenant, d.Tenant)
	}
	for _, row := range rec.Rows {
		if row.Scope != d.Scope {
			return fmt.Sprintf("%s lets %s read it, source says %s", row.Kind, row.Scope, d.Scope)
		}
	}
	for _, row := range rec.Rows {
		if strings.TrimSpace(row.Text) == "" {
			return row.Kind + " is empty"
		}
	}
	if rec.Digest != digest(d.Body) {
		return fmt.Sprintf("index has version %d, source has %d", rec.SourceVersion, d.Version)
	}
	return ""
}

// visible lists the documents a group's search can return. A nil current trusts
// the readers copied into the index; otherwise every hit is also checked
// against the source's readers right now.
func visible(idx Index, group string, current []Doc) []string {
	now := map[string]string{}
	for _, d := range current {
		now[d.ID] = d.Scope
	}
	var ids []string
	for id, rec := range idx {
		hit := false
		for _, row := range rec.Rows {
			hit = hit || row.Scope == group
		}
		if hit && (current == nil || now[id] == group) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

// Change is one edit at the source between the two runs.
type Change struct {
	At       int
	ID, What string
}

const firstRun, secondRun = 9 * 60, 10 * 60

func fixtures() (before, after []Doc, changes []Change) {
	before = []Doc{
		{"escalation-notes", "acme", 1, "support", "How we handle escalated complaints."},
		{"price-sheet", "acme", 1, "support", "Pro plan: 40 credits."},
		{"promo-terms", "acme", 1, "support", "Spring promo: second month free."},
		{"returns-guide", "acme", 1, "support", "Returns accepted with a receipt."},
		{"warranty", "acme", 1, "support", "Warranty covers parts."},
	}
	after = []Doc{
		{"escalation-notes", "acme", 1, "hr", "How we handle escalated complaints."},
		{"price-sheet", "acme", 2, "support", "Pro plan: 45 credits."},
		{"returns-guide", "acme", 1, "support", "Returns accepted with a receipt."},
		{"warranty", "acme", 2, "support", ""}, // the export broke
	}
	changes = []Change{
		{9*60 + 10, "price-sheet", "price corrected"},
		{9*60 + 20, "promo-terms", "deleted"},
		{9*60 + 30, "escalation-notes", "readers: support -> hr"},
		{9*60 + 40, "warranty", "export broke, empty text"},
	}
	return before, after, changes
}

func clock(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

func main() {
	before, after, changes := fixtures()
	jobs := []struct {
		name string
		sync func(Index, Listing, int) Report
	}{{"hash of the text", syncByHash}, {"ingestion contract", syncByContract}}

	for _, j := range jobs {
		idx := Index{}
		j.sync(idx, Listing{before, true}, firstRun)
		r := j.sync(idx, Listing{after, true}, secondRun)
		open := drift(idx, after)

		fmt.Printf("== %s ==\n%s job status: %s\n", j.name, clock(secondRun), r.Status)
		for _, c := range changes {
			out := "(not noticed)"
			if res, ok := r.Outcomes[c.ID]; ok {
				out = res.String()
			}
			result := fmt.Sprintf("correct after %dm", secondRun-c.At)
			if why, bad := open[c.ID]; bad {
				result = "STILL WRONG: " + why
			}
			fmt.Printf("  %s %-17s %-25s %-16s %s\n", clock(c.At), c.ID, c.What, out, result)
		}
		fmt.Printf("  support can search: %s\n\n", strings.Join(visible(idx, "support", nil), ", "))
	}

	// 09:45: the permission has changed and no job has run since 09:00.
	idx := Index{}
	syncByContract(idx, Listing{before, true}, firstRun)
	fmt.Println("== 09:45, before the next run ==")
	fmt.Println("  index permissions only:", strings.Join(visible(idx, "support", nil), ", "))
	fmt.Println("  checked at search time:", strings.Join(visible(idx, "support", after), ", "))
}
