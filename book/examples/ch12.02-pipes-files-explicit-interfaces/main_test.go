package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC)

// The prose pipeline answers from an expired policy, and the text it passed
// along contains nothing a later stage could have used to notice.
func TestProseLosesExpiry(t *testing.T) {
	var m Model
	out, err := ProsePipeline(fixture(now), &m)
	if err != nil || m.Calls != 1 {
		t.Fatalf("want one model call and no error, got calls=%d err=%v", m.Calls, err)
	}
	if !strings.Contains(out, "60 days") {
		t.Fatalf("expected the stale policy text in the answer, got %q", out)
	}
	flat := Flatten(fixture(now)[0])
	for _, lost := range []string{"expire", "authz-81", "policy-lookup", "ok"} {
		if strings.Contains(flat, lost) {
			t.Fatalf("flattened text unexpectedly kept %q", lost)
		}
	}
}

// The envelope pipeline rejects the same item with a typed error before the model runs.
func TestEnvelopeRejectsBeforeModel(t *testing.T) {
	var m Model
	_, err := EnvelopePipeline(fixture(now), now, "policy-lookup", &m)
	if !errors.Is(err, ErrExpired) {
		t.Fatalf("want ErrExpired, got %v", err)
	}
	if m.Calls != 0 {
		t.Fatalf("model should not be called, got %d calls", m.Calls)
	}
}

func TestValidateBoundaryCases(t *testing.T) {
	fresh := func() Item {
		it := fixture(now)[0]
		it.ExpiresAt = now.Add(24 * time.Hour)
		return it
	}
	cases := []struct {
		name    string
		mutate  func(*Item)
		purpose string
		want    error
	}{
		{"valid", func(*Item) {}, "policy-lookup", nil},
		{"old schema", func(it *Item) { it.Schema = "context-item/v1" }, "policy-lookup", ErrSchema},
		{"partial upstream", func(it *Item) { it.Status = "partial" }, "policy-lookup", ErrNotOK},
		{"no decision", func(it *Item) { it.DecisionID = "" }, "policy-lookup", ErrUnauthorized},
		{"wrong purpose", func(*Item) {}, "marketing", ErrUnauthorized},
		{"expired at boundary", func(it *Item) { it.ExpiresAt = now }, "policy-lookup", ErrExpired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			it := fresh()
			c.mutate(&it)
			err := Validate(it, now, c.purpose)
			if c.want == nil && err != nil {
				t.Fatalf("want nil, got %v", err)
			}
			if c.want != nil && !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
}

// A valid envelope still reaches the model exactly once.
func TestEnvelopeAllowsValid(t *testing.T) {
	items := fixture(now)
	items[0].ExpiresAt = now.Add(time.Hour)
	var m Model
	out, err := EnvelopePipeline(items, now, "policy-lookup", &m)
	if err != nil || m.Calls != 1 || !strings.Contains(out, "refund-v3") {
		t.Fatalf("calls=%d err=%v out=%q", m.Calls, err, out)
	}
}
