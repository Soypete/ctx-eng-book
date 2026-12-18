// Command freshness demonstrates a context assembler that decides whether
// inference may proceed when sources disagree, go stale, or fail.
//
// All data is invented. No model is called: the point is the decision the
// application makes before anything is serialized into a prompt.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Outcome is the typed result of reading one source.
type Outcome string

const (
	OK       Outcome = "ok"
	Empty    Outcome = "empty"
	Denied   Outcome = "denied"
	Stale    Outcome = "stale"
	Timeout  Outcome = "timeout"
	Invalid  Outcome = "invalid"
	Conflict Outcome = "conflict"
)

// Decision is what the assembler tells the caller to do.
type Decision string

const (
	Proceed Decision = "proceed"
	Degrade Decision = "degrade"
	Stop    Decision = "stop"
)

// Reading is one source's answer for a field, with the temporal metadata the
// source can defend. Retrieved is when we got it; Effective is when the value
// became true in its domain.
type Reading struct {
	Source    string
	Value     string
	Effective time.Time
	Retrieved time.Time
}

// ErrTransient marks failures worth retrying; ErrDenied and ErrInvalid are not.
var (
	ErrTransient = errors.New("transient")
	ErrDenied    = errors.New("denied")
	ErrInvalid   = errors.New("invalid")
	ErrNotFound  = errors.New("not found")
)

// Fetch reads one source. Implementations must honor ctx.
type Fetch func(ctx context.Context) (Reading, error)

// Input is one slot in the retrieval plan, with its freshness policy.
type Input struct {
	Name     string
	Required bool
	// MaxAge is how old the effective value may be for this task. Zero means
	// the task does not bound age.
	MaxAge time.Duration
	// Sources are read in order; the first listed is the authority for the field.
	Sources []string
}

// Result is the manifest entry for one input: the outcome operators see.
type Result struct {
	Input    string
	Outcome  Outcome
	Value    string
	Source   string
	Evidence []Reading // includes losing readings, kept for diagnosis
	Attempts int
}

// Assembler reads inputs under one deadline and applies the policy.
type Assembler struct {
	Fetchers   map[string]Fetch
	Now        func() time.Time
	MaxRetries int
	Backoff    time.Duration
}

// Assemble reads every input under the deadline carried by ctx and returns the
// manifest plus a decision. It never asks a model to resolve a conflict.
func (a *Assembler) Assemble(ctx context.Context, plan []Input) ([]Result, Decision) {
	decision := Proceed
	var results []Result
	for _, in := range plan {
		r := a.resolve(ctx, in)
		results = append(results, r)
		if r.Outcome == OK {
			continue
		}
		if r.Outcome == Empty && !in.Required {
			continue // a valid absence of optional evidence
		}
		if in.Required {
			decision = Stop
		} else if decision == Proceed {
			decision = Degrade
		}
	}
	return results, decision
}

func (a *Assembler) resolve(ctx context.Context, in Input) Result {
	res := Result{Input: in.Name}
	var authority *Reading
	for i, src := range in.Sources {
		rd, attempts, err := a.read(ctx, src)
		res.Attempts += attempts
		if err != nil {
			if i == 0 {
				// The authority failed; a secondary source cannot stand in for it.
				res.Outcome = classify(err)
				res.Source = src
				return res
			}
			continue
		}
		res.Evidence = append(res.Evidence, rd)
		if i == 0 {
			authority = &rd
		}
	}
	if authority == nil {
		res.Outcome = Empty
		return res
	}
	res.Source, res.Value = authority.Source, authority.Value
	// Freshness is judged on when the value became true, not when we fetched it.
	if in.MaxAge > 0 && a.Now().Sub(authority.Effective) > in.MaxAge {
		res.Outcome = Stale
		return res
	}
	// The cache's disagreeing answer stays in res.Evidence for operators;
	// the authority rule, not prose in the prompt, decides the value.
	res.Outcome = OK
	return res
}

// read retries only transient failures, and only while the shared deadline allows.
func (a *Assembler) read(ctx context.Context, src string) (Reading, int, error) {
	f, ok := a.Fetchers[src]
	if !ok {
		return Reading{}, 0, ErrInvalid
	}
	var err error
	for attempt := 1; attempt <= a.MaxRetries+1; attempt++ {
		var rd Reading
		rd, err = f(ctx)
		if err == nil {
			return rd, attempt, nil
		}
		if !errors.Is(err, ErrTransient) || attempt > a.MaxRetries {
			return Reading{}, attempt, err
		}
		select {
		case <-ctx.Done():
			return Reading{}, attempt, ctx.Err()
		case <-time.After(a.Backoff * time.Duration(attempt)):
		}
	}
	return Reading{}, a.MaxRetries + 1, err
}

func classify(err error) Outcome {
	switch {
	case errors.Is(err, ErrDenied):
		return Denied
	case errors.Is(err, ErrNotFound):
		return Empty
	case errors.Is(err, ErrInvalid):
		return Invalid
	default: // transient after retries, or the deadline expired
		return Timeout
	}
}

// ResolveClaims handles disagreement no authority governs, such as two
// human-written reports. Neither is promoted to fact.
func ResolveClaims(claims []Reading) Result {
	res := Result{Input: "incident_account", Evidence: claims}
	if len(claims) == 0 {
		res.Outcome = Empty
		return res
	}
	for _, c := range claims[1:] {
		if c.Value != claims[0].Value {
			res.Outcome = Conflict
			return res
		}
	}
	res.Outcome, res.Value, res.Source = OK, claims[0].Value, claims[0].Source
	return res
}

func main() {
	now := time.Date(2026, 12, 16, 10, 5, 0, 0, time.UTC)
	at := func(h, m int) time.Time { return time.Date(2026, 12, 16, h, m, 0, 0, time.UTC) }

	a := &Assembler{
		Now:        func() time.Time { return now },
		MaxRetries: 2,
		Backoff:    5 * time.Millisecond,
		Fetchers: map[string]Fetch{
			"billing": func(context.Context) (Reading, error) {
				return Reading{Source: "billing", Value: "Premium", Effective: at(10, 3), Retrieved: now}, nil
			},
			"profile_cache": func(context.Context) (Reading, error) {
				return Reading{Source: "profile_cache", Value: "Basic", Effective: at(9, 0), Retrieved: now}, nil
			},
			"support_history": func(context.Context) (Reading, error) {
				return Reading{}, ErrTransient
			},
		},
	}
	plan := []Input{
		{Name: "entitlement", Required: true, MaxAge: 24 * time.Hour, Sources: []string{"billing", "profile_cache"}},
		{Name: "support_history", Required: false, Sources: []string{"support_history"}},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	results, decision := a.Assemble(ctx, plan)
	for _, r := range results {
		fmt.Printf("%-16s %-8s value=%q source=%s attempts=%d evidence=%d\n",
			r.Input, r.Outcome, r.Value, r.Source, r.Attempts, len(r.Evidence))
	}
	fmt.Println("decision:", decision)
}
