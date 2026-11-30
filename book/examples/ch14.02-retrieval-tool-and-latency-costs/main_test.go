package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

var req = Request{Caller: "agent-7", Tenant: "acme", PolicyVersion: "p42", Query: "q"}

func TestSlowOptionalSourceIsOmittedWithReason(t *testing.T) {
	deps := []Dependency{
		{"orders", Required, 200 * time.Millisecond, fakeSource("orders", 5*time.Millisecond, "ok")},
		{"help-center", Optional, 50 * time.Millisecond, fakeSource("help-center", 2*time.Second, "faq")},
	}
	start := time.Now()
	a, err := Assemble(context.Background(), req, deps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("waited %v for a source whose deadline was 50ms", elapsed)
	}
	if len(a.Context) != 1 || a.Context[0].Source != "orders" {
		t.Fatalf("context = %v, want only orders", a.Context)
	}
	if len(a.Omitted) != 1 || a.Omitted[0].Source != "help-center" || a.Omitted[0].Reason == "" {
		t.Fatalf("omitted = %v, want help-center with a reason", a.Omitted)
	}
}

func TestSlowRequiredSourceFailsClosed(t *testing.T) {
	deps := []Dependency{
		{"orders", Required, 50 * time.Millisecond, fakeSource("orders", 2*time.Second, "late")},
		{"help-center", Optional, 200 * time.Millisecond, fakeSource("help-center", 5*time.Millisecond, "faq")},
	}
	a, err := Assemble(context.Background(), req, deps)
	if !errors.Is(err, ErrRequiredUnavailable) {
		t.Fatalf("err = %v, want ErrRequiredUnavailable", err)
	}
	if len(a.Context) != 0 {
		t.Fatalf("returned partial context %v after a required failure", a.Context)
	}
}

func TestRequestDeadlineCapsDependencyDeadline(t *testing.T) {
	// The dependency allows 5s, but the request only has 50ms left.
	deps := []Dependency{{"orders", Required, 5 * time.Second, fakeSource("orders", 2*time.Second, "late")}}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := Assemble(ctx, req, deps); !errors.Is(err, ErrRequiredUnavailable) {
		t.Fatalf("err = %v, want ErrRequiredUnavailable", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("request deadline ignored: waited %v", elapsed)
	}
}

func TestIndependentRetrievalsRunConcurrently(t *testing.T) {
	deps := []Dependency{
		{"a", Required, time.Second, fakeSource("a", 150*time.Millisecond, "a")},
		{"b", Required, time.Second, fakeSource("b", 150*time.Millisecond, "b")},
		{"c", Required, time.Second, fakeSource("c", 150*time.Millisecond, "c")},
	}
	start := time.Now()
	if _, err := Assemble(context.Background(), req, deps); err != nil {
		t.Fatal(err)
	}
	// Serial would be 450ms; the critical path is one 150ms branch.
	if elapsed := time.Since(start); elapsed >= 400*time.Millisecond {
		t.Fatalf("took %v; independent branches should overlap", elapsed)
	}
}

func TestDeferrableNeverRunsOnTheCriticalPath(t *testing.T) {
	called := false
	deps := []Dependency{{"recommendations", Deferrable, time.Second, func(context.Context, Request) ([]Candidate, error) {
		called = true
		return nil, nil
	}}}
	a, err := Assemble(context.Background(), req, deps)
	if err != nil || called || len(a.Deferred) != 1 {
		t.Fatalf("err=%v called=%v deferred=%v", err, called, a.Deferred)
	}
}

func TestCacheKeyIncludesAuthorizationInputs(t *testing.T) {
	other := req
	other.Tenant = "globex"
	newPolicy := req
	newPolicy.PolicyVersion = "p43"
	if req.CacheKey("kb") == other.CacheKey("kb") {
		t.Fatal("two tenants share a cache entry")
	}
	if req.CacheKey("kb") == newPolicy.CacheKey("kb") {
		t.Fatal("a policy change does not invalidate the cache entry")
	}
}

func TestMeanHidesTheTail(t *testing.T) {
	var s []time.Duration
	for i := 0; i < 97; i++ {
		s = append(s, 400*time.Millisecond)
	}
	s = append(s, 4*time.Second, 4*time.Second, 4*time.Second)
	deadline := 2 * time.Second
	if Mean(s) >= deadline {
		t.Fatalf("mean %v should look healthy", Mean(s))
	}
	if Percentile(s, 50) != 400*time.Millisecond {
		t.Fatalf("p50 = %v", Percentile(s, 50))
	}
	if Percentile(s, 99) <= deadline {
		t.Fatalf("p99 %v should exceed the %v deadline", Percentile(s, 99), deadline)
	}
}

func TestOneRiskyCallCanOutweighTenReads(t *testing.T) {
	read := ToolCost{Execution: 1, RetryProbability: 0.05, RetryCost: 1}
	refund := ToolCost{Execution: 1, FailureProbability: 0.02, RecoveryCost: 200, ExpectedSideEffectLoss: 20}
	if 10*read.Expected() >= refund.Expected() {
		t.Fatalf("ten reads %.1f >= one refund %.1f", 10*read.Expected(), refund.Expected())
	}
	if refund.Execution > read.Execution {
		t.Fatal("the point is equal execution cost")
	}
}
