// Command envelope compares two ways of passing retrieved context between
// pipeline stages: flattening it to prose early, and passing a typed envelope
// that the next stage can check before it spends a model call.
package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Item is a context-item/v2 envelope: boundary metadata travels beside the payload.
type Item struct {
	Schema      string
	Status      string // "ok", "partial", or "error"
	Source      string
	EffectiveAt time.Time
	ExpiresAt   time.Time
	DecisionID  string // authorization decision that admitted this item
	Purpose     string // purpose the decision was made for
	Payload     map[string]string
}

// Typed rejections, so callers and audit logs can tell failures apart.
var (
	ErrSchema       = errors.New("unsupported schema")
	ErrNotOK        = errors.New("upstream stage did not succeed")
	ErrUnauthorized = errors.New("no authorization decision for this purpose")
	ErrExpired      = errors.New("item expired before use")
)

// Validate is the boundary check a stage runs before doing any work.
func Validate(it Item, now time.Time, purpose string) error {
	switch {
	case it.Schema != "context-item/v2":
		return fmt.Errorf("%w: %q", ErrSchema, it.Schema)
	case it.Status != "ok":
		return fmt.Errorf("%w: status %q from %s", ErrNotOK, it.Status, it.Source)
	case it.DecisionID == "" || it.Purpose != purpose:
		return fmt.Errorf("%w: %q", ErrUnauthorized, purpose)
	case !it.ExpiresAt.IsZero() && !now.Before(it.ExpiresAt):
		return fmt.Errorf("%w: %s expired", ErrExpired, it.Payload["policy_id"])
	}
	return nil
}

// Flatten is what an "everything is text" pipeline does between stages.
// The payload survives; status, expiry, and authorization do not.
func Flatten(it Item) string {
	return fmt.Sprintf("Policy %s: %s", it.Payload["policy_id"], it.Payload["text"])
}

// Model counts calls so the tests can show where capacity was spent.
type Model struct{ Calls int }

func (m *Model) Answer(context string) string {
	m.Calls++
	return "Based on: " + context
}

// ProsePipeline has nothing left to check by the time the text arrives.
func ProsePipeline(items []Item, m *Model) (string, error) {
	var parts []string
	for _, it := range items {
		parts = append(parts, Flatten(it))
	}
	return m.Answer(strings.Join(parts, "\n")), nil
}

// EnvelopePipeline validates each envelope before assembly and before the model call.
func EnvelopePipeline(items []Item, now time.Time, purpose string, m *Model) (string, error) {
	var parts []string
	for _, it := range items {
		if err := Validate(it, now, purpose); err != nil {
			return "", err // fail closed with a typed error; no model call
		}
		parts = append(parts, Flatten(it))
	}
	return m.Answer(strings.Join(parts, "\n")), nil
}

// Fixture: a refund policy that was superseded yesterday. All data is invented.
func fixture(now time.Time) []Item {
	return []Item{{
		Schema:      "context-item/v2",
		Status:      "ok",
		Source:      "policy-service",
		EffectiveAt: now.Add(-90 * 24 * time.Hour),
		ExpiresAt:   now.Add(-24 * time.Hour),
		DecisionID:  "authz-81",
		Purpose:     "policy-lookup",
		Payload:     map[string]string{"policy_id": "refund-v3", "text": "refunds allowed within 60 days"},
	}}
}

func main() {
	now := time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC)
	items := fixture(now)

	var m1 Model
	out, _ := ProsePipeline(items, &m1)
	fmt.Printf("prose:    model calls=%d answer=%q\n", m1.Calls, out)

	var m2 Model
	_, err := EnvelopePipeline(items, now, "policy-lookup", &m2)
	fmt.Printf("envelope: model calls=%d err=%v\n", m2.Calls, err)
}
