// Command tracing walks a recorded context-assembly trace boundary by
// boundary to find where a required source dropped out. It does not explain
// the model; it narrows which part of the pipeline to test next.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
)

// Span is one operation in a run. Attributes hold references (id@version),
// never document bodies.
type Span struct {
	ID     string
	Parent string
	Name   string
	Status string
	Attrs  map[string][]string
}

// Trace is one run. Sampled records whether the run was kept at all, so a
// missing span is not mistaken for an event that never happened.
type Trace struct {
	RunID   string
	Sampled bool
	Spans   []Span
}

// Doc is a source record. Body is production data and stays out of the trace.
type Doc struct {
	ID      string
	Version string
	Body    string
}

// Ref is what a span records about a document: identity, version, and a
// content hash so an investigator can confirm which bytes were used.
func Ref(d Doc) string {
	sum := sha256.Sum256([]byte(d.Body))
	return d.ID + "@" + d.Version + "#" + hex.EncodeToString(sum[:4])
}

func (t Trace) has(span, attr, ref string) bool {
	for _, s := range t.Spans {
		if s.Name == span && slices.Contains(s.Attrs[attr], ref) {
			return true
		}
	}
	return false
}

// checks are the boundaries, in pipeline order, that a source must cross.
var checks = []struct{ span, attr, boundary string }{
	{"authorize", "eligible", "authorization: source not eligible for this actor and purpose"},
	{"retrieve", "candidates", "retrieval: source (or this version) not returned"},
	{"transform", "outputs", "transformation: source lost while normalizing or summarizing"},
	{"assemble", "admitted", "assembly: retrieved but not admitted to the model input"},
	{"validate", "checked_against", "validation: output never checked against the source"},
}

// Diagnose returns the first boundary the required source failed to cross.
func Diagnose(t Trace, ref string) string {
	// An unsampled run has no spans; that is missing evidence, not a clean run.
	if !t.Sampled {
		return "unknown: run not sampled; no trace is not evidence of no event"
	}
	// checks lists authorize, retrieve, transform, assemble, validate in order.
	for _, c := range checks {
		if !t.has(c.span, c.attr, ref) {
			return c.boundary
		}
	}
	// Every boundary carried the source; only now is the model the suspect.
	return "all boundaries carried the source; replay with a fixture to test the model"
}

// refundRun is an invented run: the current refund policy is retrieved, then
// dropped by the token budget during assembly.
func refundRun(policy, faq Doc) Trace {
	p, f := Ref(policy), Ref(faq)
	return Trace{RunID: "run-42", Sampled: true, Spans: []Span{
		{ID: "1", Name: "run", Status: "ok"},
		{ID: "2", Parent: "1", Name: "authorize", Status: "ok", Attrs: map[string][]string{"eligible": {p, f}}},
		{ID: "3", Parent: "1", Name: "retrieve", Status: "ok", Attrs: map[string][]string{"candidates": {f, p}}},
		{ID: "4", Parent: "1", Name: "transform", Status: "ok", Attrs: map[string][]string{"outputs": {f, p}, "schema": {"policy-v3"}}},
		{ID: "5", Parent: "1", Name: "assemble", Status: "ok", Attrs: map[string][]string{"admitted": {f}, "excluded": {p + ":budget"}}},
		{ID: "6", Parent: "1", Name: "model", Status: "ok", Attrs: map[string][]string{"requested": {"model-a"}, "served": {"model-a-0731"}}},
		{ID: "7", Parent: "1", Name: "validate", Status: "ok", Attrs: map[string][]string{"checked_against": {f}}},
	}}
}

func main() {
	policy := Doc{ID: "refund-policy", Version: "v7", Body: "Refunds within 30 days for annual plans."}
	faq := Doc{ID: "billing-faq", Version: "v2", Body: "Invoices are emailed monthly."}
	t := refundRun(policy, faq)
	fmt.Println(t.RunID, "->", Diagnose(t, Ref(policy)))
}
