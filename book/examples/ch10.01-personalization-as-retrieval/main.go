// Command personalization shows personalization as governed retrieval: the
// host builds a request envelope from the authenticated session and task
// policy, and the retrieval adapter enforces it before any user state becomes
// model context. All data is invented.
package main

import (
	"fmt"
	"slices"
	"time"
)

// PolicyVersion is recorded with every retrieval decision.
const PolicyVersion = "personalization-policy-v3"

// Session is what authentication established. The model never writes it.
type Session struct {
	Principal string
	Tenant    string
}

// Task is the declared job the host is running, chosen by application code.
type Task struct {
	Actor   string
	Purpose string
}

// Envelope binds one retrieval to who is asking, for whom, and why.
type Envelope struct {
	Principal     string
	Actor         string
	Tenant        string
	Purpose       string
	Action        string
	ResourceType  string
	RequestID     string
	PolicyVersion string
}

// ToolArgs is what the model proposed. Identity fields in it are ignored.
type ToolArgs struct {
	UserID       string `json:"user_id"`
	ResourceType string `json:"resource_type"`
}

// NewEnvelope derives the envelope from trusted state. Only the resource
// type comes from the model's proposal; the user_id it supplied is dropped.
func NewEnvelope(s Session, t Task, args ToolArgs, requestID string) Envelope {
	return Envelope{
		Principal:     s.Principal,
		Actor:         t.Actor,
		Tenant:        s.Tenant,
		Purpose:       t.Purpose,
		Action:        "read",
		ResourceType:  args.ResourceType,
		RequestID:     requestID,
		PolicyVersion: PolicyVersion,
	}
}

// Fact is one piece of user- or account-specific state.
type Fact struct {
	ID           string
	Tenant       string
	Subject      string
	ResourceType string
	Value        string
	Explicit     bool     // stated by the user, not inferred
	Purposes     []string // uses this fact may serve
	SupersededBy string   // a newer fact replaced this one
	ExpiresAt    time.Time
}

// Decision records whose data was used, for which purpose, under which policy.
type Decision struct {
	RequestID     string
	Principal     string
	Actor         string
	Purpose       string
	PolicyVersion string
	Returned      []string
	Denied        map[string]string // fact ID -> reason
}

// Store is a retrieval adapter that enforces the envelope before returning.
type Store struct {
	Facts   []Fact
	Revoked map[string]bool // subject+"/"+purpose -> consent withdrawn
}

// Retrieve returns only facts the envelope permits, and a decision record.
func (s *Store) Retrieve(env Envelope, now time.Time) ([]Fact, Decision) {
	d := Decision{RequestID: env.RequestID, Principal: env.Principal, Actor: env.Actor,
		Purpose: env.Purpose, PolicyVersion: env.PolicyVersion, Denied: map[string]string{}}
	var out []Fact
	for _, f := range s.Facts {
		if f.ResourceType != env.ResourceType {
			continue // not requested; not a denial
		}
		if reason := s.deny(env, f, now); reason != "" {
			d.Denied[f.ID] = reason
			continue
		}
		out = append(out, f)
		d.Returned = append(d.Returned, f.ID)
	}
	return out, d
}

// deny names the first rule a fact fails, or "" when it may become context.
func (s *Store) deny(env Envelope, f Fact, now time.Time) string {
	switch {
	case f.Tenant != env.Tenant:
		return "other tenant"
	case f.Subject != env.Principal:
		return "other subject"
	case !slices.Contains(f.Purposes, env.Purpose):
		return "purpose not permitted"
	case s.Revoked[f.Subject+"/"+env.Purpose]:
		return "consent withdrawn"
	case f.SupersededBy != "":
		return "superseded by " + f.SupersededBy
	case !f.ExpiresAt.IsZero() && !now.Before(f.ExpiresAt):
		return "expired"
	}
	return ""
}

func demoStore() *Store {
	support := []string{"resolve_support_case"}
	return &Store{Facts: []Fact{
		{ID: "f1", Tenant: "acme", Subject: "user:184", ResourceType: "shipping_address",
			Value: "12 Old Rd", Explicit: true, Purposes: support, SupersededBy: "f2"},
		{ID: "f2", Tenant: "acme", Subject: "user:184", ResourceType: "shipping_address",
			Value: "48 New Ave", Explicit: true, Purposes: support},
		{ID: "f3", Tenant: "acme", Subject: "user:207", ResourceType: "shipping_address",
			Value: "9 Neighbor Ln", Explicit: true, Purposes: support},
		{ID: "f4", Tenant: "globex", Subject: "user:184", ResourceType: "shipping_address",
			Value: "1 Other Tenant Way", Explicit: true, Purposes: support},
		{ID: "f5", Tenant: "acme", Subject: "user:184", ResourceType: "shipping_address",
			Value: "inferred: same household as user:207", Explicit: false, Purposes: []string{"marketing"}},
	}, Revoked: map[string]bool{}}
}

func main() {
	store := demoStore()
	session := Session{Principal: "user:184", Tenant: "acme"}
	task := Task{Actor: "agent:support", Purpose: "resolve_support_case"}
	// The model asked for someone else's address. The host ignores user_id.
	args := ToolArgs{UserID: "user:207", ResourceType: "shipping_address"}

	env := NewEnvelope(session, task, args, "req-91")
	facts, d := store.Retrieve(env, time.Date(2027, 2, 3, 12, 0, 0, 0, time.UTC))
	for _, f := range facts {
		fmt.Printf("context: %s = %q\n", f.ID, f.Value)
	}
	fmt.Printf("decision %s: principal=%s actor=%s purpose=%s policy=%s returned=%v\n",
		d.RequestID, d.Principal, d.Actor, d.Purpose, d.PolicyVersion, d.Returned)
	for _, id := range []string{"f1", "f3", "f4", "f5"} {
		fmt.Printf("denied %s: %s\n", id, d.Denied[id])
	}
}
