// Command authz composes a role check, an attribute check, and a short-lived
// delegated grant around one protected call. All data is invented.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

const policyVersion = "reports-policy-v1"

// Actor is the authenticated human or service the workflow acts for.
type Actor struct {
	ID     string
	Tenant string
	Roles  []string
}

// Task is the verified unit of work. The model may propose it; the host checks it.
type Task struct {
	ID      string
	Kind    string // e.g. "summarize_report"
	Purpose string // e.g. "quarterly_review"
	Report  string // e.g. "acme/q3"
}

// Report is the protected resource, with attributes the policy reads.
type Report struct {
	ID             string
	Tenant         string
	Classification string // "internal" or "restricted"
	Body           string
}

// Grant is one delegated authority: one resource, one action, one audience, one task.
type Grant struct {
	TaskID   string
	Subject  string
	Audience string
	Resource string
	Action   string
	Expires  time.Time
}

// Audit records a decision without the token value.
type Audit struct {
	DecisionID string
	Policy     string
	Subject    string
	Resource   string
	Outcome    string
}

// Broker is the trusted component that evaluates policy and issues reference tokens.
// The token is an unforgeable reference: it means nothing without the broker's table.
type Broker struct {
	Now    func() time.Time
	TTL    time.Duration
	grants map[string]Grant
	Log    []Audit
}

func NewBroker(now func() time.Time) *Broker {
	return &Broker{Now: now, TTL: 2 * time.Minute, grants: map[string]Grant{}}
}

// rolesMayInitiate is the RBAC layer: which task classes each role can start.
var rolesMayInitiate = map[string][]string{
	"analyst": {"summarize_report"},
	"auditor": {"summarize_report", "export_report"},
}

func hasTaskRole(a Actor, kind string) bool {
	for _, r := range a.Roles {
		for _, k := range rolesMayInitiate[r] {
			if k == kind {
				return true
			}
		}
	}
	return false
}

// attributesAllow is the ABAC layer: tenant, purpose, and classification.
func attributesAllow(a Actor, t Task, r Report) bool {
	if a.Tenant != r.Tenant {
		return false
	}
	if r.Classification == "restricted" && t.Purpose != "audit" {
		return false
	}
	return t.Purpose != ""
}

var ErrDenied = errors.New("denied")

// Delegate runs RBAC and ABAC, then mints a grant for exactly this task's report.
func (b *Broker) Delegate(a Actor, t Task, r Report, audience string) (string, error) {
	id := newID()
	if t.Report != r.ID || !hasTaskRole(a, t.Kind) || !attributesAllow(a, t, r) {
		b.Log = append(b.Log, Audit{id, policyVersion, a.ID, r.ID, "deny"})
		return "", ErrDenied
	}
	token := newID()
	b.grants[token] = Grant{TaskID: t.ID, Subject: a.ID, Audience: audience,
		Resource: r.ID, Action: "read", Expires: b.Now().Add(b.TTL)}
	b.Log = append(b.Log, Audit{id, policyVersion, a.ID, r.ID, "grant"})
	return token, nil
}

// Revoke takes effect on the next call because the resource server looks the token up.
func (b *Broker) Revoke(token string) { delete(b.grants, token) }

// ReportServer is the enforcement point that owns the reports.
type ReportServer struct {
	Audience string
	Broker   *Broker
	Reports  map[string]Report
}

// Read enforces the grant against the exact call, no matter who the caller is.
func (s *ReportServer) Read(token, reportID, action string) (string, error) {
	g, ok := s.Broker.grants[token] // unknown, forged, or revoked: no authority
	switch {
	case !ok:
	case g.Audience != s.Audience: // minted for another service
	case !s.Broker.Now().Before(g.Expires): // short-lived means expired, eventually
	case g.Resource != reportID || g.Action != action: // task widening
	default:
		s.Broker.Log = append(s.Broker.Log, Audit{newID(), policyVersion, g.Subject, reportID, "allow"})
		return s.Reports[reportID].Body, nil
	}
	s.Broker.Log = append(s.Broker.Log, Audit{newID(), policyVersion, g.Subject, reportID, "deny"})
	return "", ErrDenied
}

// scopeAllows is the check this example argues against: a broad OAuth-style
// scope string says nothing about tenant, record, purpose, or task.
func scopeAllows(scopes, required string) bool {
	for _, s := range strings.Fields(scopes) {
		if s == required {
			return true
		}
	}
	return false
}

func newID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func main() {
	b := NewBroker(time.Now)
	srv := &ReportServer{Audience: "reports-api", Broker: b, Reports: map[string]Report{
		"acme/q3":   {"acme/q3", "acme", "internal", "Acme Q3: revenue flat, churn down."},
		"globex/q3": {"globex/q3", "globex", "internal", "Globex Q3: confidential."},
	}}
	ana := Actor{ID: "u-17", Tenant: "acme", Roles: []string{"analyst"}}
	task := Task{ID: "t-1", Kind: "summarize_report", Purpose: "quarterly_review", Report: "acme/q3"}

	// A scope-only server would answer for any report the caller names.
	fmt.Println("scope-only check for globex/q3:", scopeAllows("reports.read", "reports.read"))

	token, err := b.Delegate(ana, task, srv.Reports["acme/q3"], "reports-api")
	if err != nil {
		panic(err)
	}
	body, err := srv.Read(token, "acme/q3", "read")
	fmt.Printf("acme/q3: %q err=%v\n", body, err)
	_, err = srv.Read(token, "globex/q3", "read")
	fmt.Println("globex/q3 with the same grant:", err)
	b.Revoke(token)
	_, err = srv.Read(token, "acme/q3", "read")
	fmt.Println("acme/q3 after revoke:", err)
	for _, e := range b.Log {
		fmt.Printf("audit %s %s %s %s\n", e.Policy, e.Subject, e.Resource, e.Outcome)
	}
}
