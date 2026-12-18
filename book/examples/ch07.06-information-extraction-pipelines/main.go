// Command extraction shows extracted records as proposals that must pass
// source, modality, attribution, and identity checks before promotion.
//
// All documents, names, and records are invented.
package main

import (
	"fmt"
	"strings"
)

// Record is one proposed extraction. It carries more than a triple because
// modality, attribution, conditions, and source spans change meaning.
type Record struct {
	Type         string
	Subject      Mention
	Object       Mention
	Modality     string // "asserted", "possible", "negated"
	Condition    string
	AttributedTo string // who made the claim; empty means the source itself
	SourceDoc    string
	Span         [2]int // byte offsets into the source document
	Evidence     string // the exact passage the extractor relied on
	Extractor    string
}

// Mention is a span of text plus a resolved identity, if any.
type Mention struct {
	Text     string
	EntityID string // empty means unresolved
}

// Decision is the result of validation: promote or quarantine, with reasons.
type Decision struct {
	Promote bool
	Reasons []string
}

// hedges are crude markers that the evidence is not a plain assertion.
// A real pipeline would use a modality classifier; this list is a toy.
var hedges = []string{" may ", " might ", " could ", " said ", " claims ", " after ", " if "}

// Validate decides whether a proposed record may become durable state.
// It never edits the record: it only promotes or quarantines it.
func Validate(r Record, docs map[string]string) Decision {
	var reasons []string
	src, ok := docs[r.SourceDoc]
	// The quoted evidence must sit at the recorded span in a retained source.
	if !ok {
		reasons = append(reasons, "source document not retained")
	} else if textAt(src, r.Span) != r.Evidence {
		reasons = append(reasons, "evidence not found at span: generated, not extracted")
	}
	if r.Modality == "asserted" && hedged(r.Evidence) { // "may", "said", "after"
		reasons = append(reasons, "asserted record from hedged evidence")
	}
	if r.AttributedTo != "" { // an attributed claim stays that person's statement
		reasons = append(reasons, "attributed claim: keep as "+r.AttributedTo+"'s statement")
	}
	if r.Subject.EntityID == "" || r.Object.EntityID == "" {
		reasons = append(reasons, "unresolved entity")
	}
	return Decision{Promote: len(reasons) == 0, Reasons: reasons}
}

// textAt returns the source text at span, or "" if the span is out of range.
func textAt(src string, span [2]int) string {
	if span[0] < 0 || span[1] > len(src) || span[0] >= span[1] {
		return ""
	}
	return src[span[0]:span[1]]
}

func hedged(evidence string) bool {
	padded := " " + strings.ToLower(evidence) + " "
	for _, h := range hedges {
		if strings.Contains(padded, h) {
			return true
		}
	}
	return false
}

// locate returns the byte span of passage in doc, or {-1, -1}.
func locate(doc, passage string) [2]int {
	i := strings.Index(doc, passage)
	if i < 0 {
		return [2]int{-1, -1}
	}
	return [2]int{i, i + len(passage)}
}

func main() {
	docs := map[string]string{
		"doc-481": "Board notes. Dana said Acme may acquire Beta after regulatory approval.",
		"doc-502": "Press release. Acme completed its acquisition of Gamma on 3 March.",
	}
	acme := Mention{Text: "Acme", EntityID: "org-acme"}
	hedgedEv := "Dana said Acme may acquire Beta after regulatory approval."
	plainEv := "Acme completed its acquisition of Gamma on 3 March."

	triple := Record{
		Type: "acquisition", Subject: acme, Object: Mention{Text: "Beta"},
		Modality: "asserted", SourceDoc: "doc-481", Span: locate(docs["doc-481"], hedgedEv),
		Evidence: hedgedEv, Extractor: "triples-v1",
	}
	rich := triple
	rich.Modality, rich.Condition, rich.AttributedTo, rich.Extractor =
		"possible", "regulatory approval", "Dana", "events-v3"
	invented := Record{
		Type: "acquisition", Subject: acme, Object: Mention{Text: "Beta", EntityID: "org-beta"},
		Modality: "asserted", SourceDoc: "doc-481", Span: locate(docs["doc-481"], hedgedEv),
		Evidence: "Acme acquired Beta.", Extractor: "llm-v2",
	}
	plain := Record{
		Type: "acquisition", Subject: acme, Object: Mention{Text: "Gamma", EntityID: "org-gamma"},
		Modality: "asserted", SourceDoc: "doc-502", Span: locate(docs["doc-502"], plainEv),
		Evidence: plainEv, Extractor: "events-v3",
	}

	for _, c := range []struct {
		name string
		r    Record
	}{{"triple", triple}, {"rich", rich}, {"invented", invented}, {"plain", plain}} {
		d := Validate(c.r, docs)
		fmt.Printf("%-8s promote=%v %v\n", c.name, d.Promote, d.Reasons)
	}
}
