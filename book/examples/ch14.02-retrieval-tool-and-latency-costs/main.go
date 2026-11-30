// Command latencybudget assembles context for one request under an end-to-end
// deadline. Each retrieval dependency carries its own deadline and an outcome
// policy, so a slow source is either a hard failure, an omission with a recorded
// reason, or deferred work, never an unbounded wait. All data is invented.
package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Policy says what the request does when a dependency misses its deadline.
type Policy int

const (
	Required   Policy = iota // fail closed: no answer without it
	Optional                 // omit it and record why
	Deferrable               // run after the response; never on the critical path
)

// Request carries the caller's authorization inputs into the retrieval
// boundary, so sources only return candidates the caller may have considered.
type Request struct {
	Caller, Tenant, PolicyVersion, Query string
}

// CacheKey makes authorization part of the cache key: a cached result for one
// tenant or policy version is never served to another.
func (r Request) CacheKey(source string) string {
	return strings.Join([]string{source, r.Tenant, r.Caller, r.PolicyVersion, r.Query}, "|")
}

// Candidate is one piece of evidence a source returned.
type Candidate struct {
	Source, Text string
}

// Dependency is one retrieval or tool call the request may need.
type Dependency struct {
	Name     string
	Policy   Policy
	Deadline time.Duration
	Fetch    func(ctx context.Context, req Request) ([]Candidate, error)
}

// Omission records an optional source that was left out, and why, so the
// answer can say what it did not consider.
type Omission struct {
	Source, Reason string
}

// Assembly is the context handed to the model, plus its gaps.
type Assembly struct {
	Context  []Candidate
	Omitted  []Omission
	Deferred []string
}

// ErrRequiredUnavailable means the request must fail closed.
var ErrRequiredUnavailable = errors.New("required dependency unavailable")

// Assemble runs independent dependencies concurrently, each under its own
// deadline nested inside the request's deadline, then applies each policy.
func Assemble(ctx context.Context, req Request, deps []Dependency) (Assembly, error) {
	type outcome struct {
		cands []Candidate
		err   error
	}
	results := make([]outcome, len(deps))
	var wg sync.WaitGroup
	for i, d := range deps {
		if d.Policy == Deferrable {
			continue
		}
		wg.Add(1)
		go func(i int, d Dependency) {
			defer wg.Done()
			dctx, cancel := context.WithTimeout(ctx, d.Deadline)
			defer cancel()
			c, err := d.Fetch(dctx, req)
			results[i] = outcome{c, err}
		}(i, d)
	}
	wg.Wait()

	var a Assembly
	for i, d := range deps {
		r := results[i]
		switch {
		case d.Policy == Deferrable:
			a.Deferred = append(a.Deferred, d.Name) // scheduled after the response
		case r.err == nil:
			a.Context = append(a.Context, r.cands...)
		case d.Policy == Required:
			// No safe answer without it: fail closed, don't guess.
			return Assembly{}, fmt.Errorf("%w: %s: %v", ErrRequiredUnavailable, d.Name, r.err)
		default: // Optional: omit, but keep the reason as provenance
			a.Omitted = append(a.Omitted, Omission{d.Name, r.err.Error()})
		}
	}
	return a, nil
}

// Percentile returns the nearest-rank percentile (0 < p <= 100).
func Percentile(samples []time.Duration, p float64) time.Duration {
	if len(samples) == 0 {
		return 0
	}
	s := append([]time.Duration(nil), samples...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	rank := int(float64(len(s))*p/100+0.999999) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(s) {
		rank = len(s) - 1
	}
	return s[rank]
}

// Mean is the average the dashboard shows by default.
func Mean(samples []time.Duration) time.Duration {
	if len(samples) == 0 {
		return 0
	}
	var total time.Duration
	for _, d := range samples {
		total += d
	}
	return total / time.Duration(len(samples))
}

// ToolCost prices a tool call including its failure modes, in invented units.
type ToolCost struct {
	Execution              float64
	RetryProbability       float64
	RetryCost              float64
	FailureProbability     float64
	RecoveryCost           float64
	ExpectedSideEffectLoss float64
}

// Expected is execution plus the expected price of retry, recovery, and
// side effects.
func (t ToolCost) Expected() float64 {
	return t.Execution +
		t.RetryProbability*t.RetryCost +
		t.FailureProbability*t.RecoveryCost +
		t.ExpectedSideEffectLoss
}

// fakeSource answers after latency unless the deadline arrives first.
func fakeSource(name string, latency time.Duration, text string) func(context.Context, Request) ([]Candidate, error) {
	return func(ctx context.Context, req Request) ([]Candidate, error) {
		select {
		case <-time.After(latency):
			return []Candidate{{Source: name, Text: text + " (tenant " + req.Tenant + ")"}}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func main() {
	req := Request{Caller: "agent-7", Tenant: "acme", PolicyVersion: "p42", Query: "where is order 1001?"}
	deps := []Dependency{
		{"orders", Required, 150 * time.Millisecond, fakeSource("orders", 20*time.Millisecond, "order 1001 shipped")},
		{"help-center", Optional, 100 * time.Millisecond, fakeSource("help-center", 400*time.Millisecond, "shipping FAQ")},
		{"recommendations", Deferrable, 0, nil},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	start := time.Now()
	a, err := Assemble(ctx, req, deps)
	fmt.Printf("assembled in %v, err=%v\n", time.Since(start).Round(10*time.Millisecond), err)
	fmt.Printf("context=%v\nomitted=%v\ndeferred=%v\n", a.Context, a.Omitted, a.Deferred)

	// 97 fast requests and 3 slow ones: the mean looks healthy, the tail does not.
	var samples []time.Duration
	for i := 0; i < 97; i++ {
		samples = append(samples, 400*time.Millisecond)
	}
	samples = append(samples, 4*time.Second, 4*time.Second, 4*time.Second)
	fmt.Printf("mean=%v p50=%v p95=%v p99=%v\n", Mean(samples), Percentile(samples, 50), Percentile(samples, 95), Percentile(samples, 99))

	read := ToolCost{Execution: 1, RetryProbability: 0.05, RetryCost: 1}
	refund := ToolCost{Execution: 1, FailureProbability: 0.02, RecoveryCost: 200, ExpectedSideEffectLoss: 20}
	fmt.Printf("ten reads=%.1f one refund=%.1f\n", 10*read.Expected(), refund.Expected())
}
