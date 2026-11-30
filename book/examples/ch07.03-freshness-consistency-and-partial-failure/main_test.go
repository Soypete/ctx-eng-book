package main

import (
	"context"
	"testing"
	"time"
)

var (
	now = time.Date(2026, 12, 16, 10, 5, 0, 0, time.UTC)
	ok  = func(src, v string, eff time.Time) Fetch {
		return func(context.Context) (Reading, error) {
			return Reading{Source: src, Value: v, Effective: eff, Retrieved: now}, nil
		}
	}
	fail = func(err error, calls *int) Fetch {
		return func(context.Context) (Reading, error) {
			*calls++
			return Reading{}, err
		}
	}
)

func newAssembler(f map[string]Fetch) *Assembler {
	return &Assembler{Fetchers: f, Now: func() time.Time { return now }, MaxRetries: 2, Backoff: time.Millisecond}
}

func entitlement() Input {
	return Input{Name: "entitlement", Required: true, MaxAge: 24 * time.Hour, Sources: []string{"billing", "profile_cache"}}
}

// An outdated cache after a plan upgrade must lose to the billing authority,
// and the losing reading stays in the manifest as evidence.
func TestBillingWinsOverStaleCache(t *testing.T) {
	a := newAssembler(map[string]Fetch{
		"billing":       ok("billing", "Premium", now.Add(-2*time.Minute)),
		"profile_cache": ok("profile_cache", "Basic", now.Add(-time.Hour)),
	})
	res, d := a.Assemble(context.Background(), []Input{entitlement()})
	if d != Proceed || res[0].Value != "Premium" || res[0].Source != "billing" {
		t.Fatalf("got %+v, %s; want Premium from billing, proceed", res[0], d)
	}
	if len(res[0].Evidence) != 2 {
		t.Fatalf("want both readings kept as evidence, got %d", len(res[0].Evidence))
	}
}

// Arriving quickly is not fresh: an authority value older than the task's
// policy stops a required input even though retrieval just happened.
func TestOldEffectiveTimeIsStale(t *testing.T) {
	a := newAssembler(map[string]Fetch{
		"billing": ok("billing", "Premium", now.Add(-48*time.Hour)),
	})
	res, d := a.Assemble(context.Background(), []Input{entitlement()})
	if res[0].Outcome != Stale || d != Stop {
		t.Fatalf("got %s, %s; want stale, stop", res[0].Outcome, d)
	}
}

// When the authority times out, the cache cannot stand in for it.
func TestRequiredAuthorityTimeoutStops(t *testing.T) {
	calls := 0
	a := newAssembler(map[string]Fetch{
		"billing":       fail(ErrTransient, &calls),
		"profile_cache": ok("profile_cache", "Basic", now),
	})
	res, d := a.Assemble(context.Background(), []Input{entitlement()})
	if res[0].Outcome != Timeout || d != Stop || res[0].Value != "" {
		t.Fatalf("got %+v, %s; want timeout, stop, no value", res[0], d)
	}
	if calls != 3 {
		t.Fatalf("want 1 try + 2 retries, got %d calls", calls)
	}
}

// An optional source failing degrades instead of stopping.
func TestOptionalTimeoutDegrades(t *testing.T) {
	calls := 0
	a := newAssembler(map[string]Fetch{
		"billing":         ok("billing", "Premium", now),
		"support_history": fail(ErrTransient, &calls),
	})
	_, d := a.Assemble(context.Background(), []Input{
		entitlement(),
		{Name: "support_history", Sources: []string{"support_history"}},
	})
	if d != Degrade {
		t.Fatalf("got %s, want degrade", d)
	}
}

// Authorization denials and contract violations are never retried.
func TestDeniedAndInvalidAreNotRetried(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want Outcome
	}{{ErrDenied, Denied}, {ErrInvalid, Invalid}} {
		calls := 0
		a := newAssembler(map[string]Fetch{"billing": fail(tc.err, &calls)})
		res, _ := a.Assemble(context.Background(), []Input{entitlement()})
		if res[0].Outcome != tc.want || calls != 1 {
			t.Fatalf("%v: got %s after %d calls; want %s after 1", tc.err, res[0].Outcome, calls, tc.want)
		}
	}
}

// Retries share one assembly deadline rather than each getting a fresh budget.
func TestRetriesRespectOneDeadline(t *testing.T) {
	calls := 0
	a := newAssembler(map[string]Fetch{"billing": fail(ErrTransient, &calls)})
	a.MaxRetries, a.Backoff = 100, 20*time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	res, d := a.Assemble(ctx, []Input{entitlement()})
	if res[0].Outcome != Timeout || d != Stop || calls > 5 {
		t.Fatalf("got %s, %s after %d calls; want timeout, stop, few calls", res[0].Outcome, d, calls)
	}
}

// Two incompatible human accounts are preserved; neither becomes fact.
func TestCompetingClaimsAreNotPromoted(t *testing.T) {
	r := ResolveClaims([]Reading{
		{Source: "report_a", Value: "outage began 09:40"},
		{Source: "report_b", Value: "outage began 09:55"},
	})
	if r.Outcome != Conflict || r.Value != "" || len(r.Evidence) != 2 {
		t.Fatalf("got %+v; want conflict, no value, both kept", r)
	}
}
