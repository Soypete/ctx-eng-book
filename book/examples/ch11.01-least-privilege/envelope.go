// Package main shows least privilege as a task-scoped authority envelope.
//
// The host derives the envelope from the authenticated actor and system
// policy. The model can only propose requests; it never constructs or widens
// the envelope. Every request goes through Authorize, which checks the four
// scopes (principal, resource, action, temporal/quantitative) and records the
// decision.
package main

import (
	"errors"
	"fmt"
	"time"
)

// Action is what an operation does to a resource.
type Action string

const (
	Read    Action = "read"
	Search  Action = "search"
	Approve Action = "approve"
)

// Actor is the authenticated user or service the task runs for.
type Actor struct {
	ID      string
	Tenant  string
	Actions map[Action]bool // what this actor may ever do
}

// Policy maps a task purpose to the actions that purpose may use.
type Policy map[string]map[Action]bool

// Task is the operation the host is about to run, chosen by application code.
type Task struct {
	Purpose   string
	Resources []string
	Actions   []Action
	TTL       time.Duration
	MaxCalls  int
}

// Request is what the model proposes. It carries no authority of its own.
type Request struct {
	Tenant   string
	Resource string
	Action   Action
}

// Decision is one audit record.
type Decision struct {
	Principal string
	Request   Request
	Allowed   bool
	Reason    string
}

// Envelope is task-scoped authority. Its fields are unexported so only
// Derive can build one; nothing the model writes can mint or widen it.
type Envelope struct {
	principal string
	tenant    string
	resources map[string]bool
	actions   map[Action]bool
	expires   time.Time
	maxCalls  int
	calls     int
	Audit     []Decision
}

var (
	ErrNotPermitted = errors.New("action not permitted for actor or purpose")
	ErrBadTask      = errors.New("task must name resources, a TTL, and a call budget")
)

// Derive grants the intersection of what the actor may do and what the
// policy allows for this purpose, narrowed to the task's resources.
func Derive(a Actor, p Policy, t Task, now time.Time) (*Envelope, error) {
	if len(t.Resources) == 0 || t.TTL <= 0 || t.MaxCalls <= 0 {
		return nil, ErrBadTask
	}
	allowed := p[t.Purpose]
	acts := map[Action]bool{}
	for _, act := range t.Actions {
		if !a.Actions[act] || !allowed[act] {
			return nil, fmt.Errorf("%w: %s for %q", ErrNotPermitted, act, t.Purpose)
		}
		acts[act] = true
	}
	res := map[string]bool{}
	for _, r := range t.Resources {
		res[r] = true
	}
	return &Envelope{
		principal: a.ID, tenant: a.Tenant, resources: res, actions: acts,
		expires: now.Add(t.TTL), maxCalls: t.MaxCalls,
	}, nil
}

// Authorize is the enforcement point. It runs in the tool host, not the prompt.
func (e *Envelope) Authorize(r Request, now time.Time) error {
	reason := ""
	switch {
	case !now.Before(e.expires):
		reason = "grant expired"
	case e.calls >= e.maxCalls:
		reason = "call budget spent"
	case r.Tenant != e.tenant:
		reason = "other tenant"
	case !e.resources[r.Resource]:
		reason = "resource not in task"
	case !e.actions[r.Action]:
		reason = "action not in task"
	}
	e.Audit = append(e.Audit, Decision{e.principal, r, reason == "", reason})
	if reason != "" {
		return fmt.Errorf("deny %s %s: %s", r.Action, r.Resource, reason)
	}
	e.calls++
	return nil
}
