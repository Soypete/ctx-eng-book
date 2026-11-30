// Package main shows two lineage records: why a retrieved candidate did or
// did not reach the model, and whether a proposed tool call had an effect.
// All data is invented and every service is fake.
package main

import (
	"sort"
	"time"
)

// Outcome says what happened to one retrieval candidate on its way to the
// model input. Each value implies a different fix.
type Outcome string

const (
	NotFound     Outcome = "not_found"           // retrieval never returned it
	Unauthorized Outcome = "found_unauthorized"  // returned, but this caller may not see it
	Stale        Outcome = "stale"               // returned, but older than the freshness limit
	BelowCutoff  Outcome = "ranked_below_cutoff" // authorized and fresh, but scored too low
	OverBudget   Outcome = "removed_by_budget"   // would have ranked in, but did not fit
	Admitted     Outcome = "admitted"            // the model saw it
)

// Candidate is one record returned by a retrieval route. It carries
// references and versions, not the document text.
type Candidate struct {
	DocID      string
	Version    string
	Score      float64
	Tokens     int
	Authorized bool
	UpdatedAt  time.Time
}

// Policy is the admission configuration for one request. Its version is
// recorded so a later replay knows which rules ran.
type Policy struct {
	Version   string
	MaxAge    time.Duration
	MinScore  float64
	MaxTokens int
}

// Entry is the lineage for one candidate.
type Entry struct {
	DocID   string
	Version string
	Score   float64
	Outcome Outcome
}

// RetrievalLineage keeps candidate generation separate from final admission.
type RetrievalLineage struct {
	PolicyVersion string
	Entries       map[string]Entry
	Manifest      []string // admitted DocIDs, in the order the model saw them
}

// Admit applies authorization, freshness, ranking, and the token budget, in
// that order, and records an outcome for every candidate, not only winners.
func Admit(cands []Candidate, p Policy, now time.Time) RetrievalLineage {
	l := RetrievalLineage{PolicyVersion: p.Version, Entries: map[string]Entry{}}
	sorted := append([]Candidate(nil), cands...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Score > sorted[j].Score })

	used := 0
	for _, c := range sorted {
		e := Entry{DocID: c.DocID, Version: c.Version, Score: c.Score}
		switch {
		case !c.Authorized:
			e.Outcome = Unauthorized
		case now.Sub(c.UpdatedAt) > p.MaxAge:
			e.Outcome = Stale
		case c.Score < p.MinScore:
			e.Outcome = BelowCutoff
		case used+c.Tokens > p.MaxTokens:
			e.Outcome = OverBudget
		default:
			e.Outcome = Admitted
			used += c.Tokens
			l.Manifest = append(l.Manifest, c.DocID)
		}
		l.Entries[c.DocID] = e
	}
	return l
}

// Explain answers "why didn't the model see this document?"
func (l RetrievalLineage) Explain(docID string) Outcome {
	if e, ok := l.Entries[docID]; ok {
		return e.Outcome
	}
	return NotFound
}

// Effect is the classified result of one intended tool operation.
type Effect string

const (
	Proposed   Effect = "proposed"   // the model asked; nothing was sent
	Denied     Effect = "denied"     // authorization refused it
	Dispatched Effect = "dispatched" // sent, no answer yet
	Ambiguous  Effect = "ambiguous"  // sent, timed out, outcome unknown
	Failed     Effect = "failed"     // the provider said no
	Succeeded  Effect = "succeeded"  // the provider returned a receipt
)

// Attempt is one try at an operation. Retries share the idempotency key,
// even when a different worker handles them.
type Attempt struct {
	IdempotencyKey string
	Worker         string
	Number         int
	Authorized     bool
	Sent           bool
	TimedOut       bool
	ProviderError  string
	Receipt        string // provider's confirmation ID; empty if none
}

// Classify follows every attempt for one key and reports the effect.
// Only a provider receipt counts as success; the model's request does not.
func Classify(attempts []Attempt) Effect {
	effect := Proposed
	for _, a := range attempts {
		switch {
		case a.Receipt != "":
			return Succeeded
		case !a.Authorized:
			if effect == Proposed {
				effect = Denied
			}
		case a.Sent && a.TimedOut:
			effect = Ambiguous
		case a.Sent && a.ProviderError != "":
			if effect != Ambiguous {
				effect = Failed
			}
		case a.Sent:
			if effect != Ambiguous {
				effect = Dispatched
			}
		}
	}
	return effect
}

// ByKey groups attempts from every worker by idempotency key, so lineage
// follows the operation rather than the process that first saw the prompt.
func ByKey(attempts []Attempt) map[string][]Attempt {
	out := map[string][]Attempt{}
	for _, a := range attempts {
		out[a.IdempotencyKey] = append(out[a.IdempotencyKey], a)
	}
	for k := range out {
		sort.SliceStable(out[k], func(i, j int) bool { return out[k][i].Number < out[k][j].Number })
	}
	return out
}
