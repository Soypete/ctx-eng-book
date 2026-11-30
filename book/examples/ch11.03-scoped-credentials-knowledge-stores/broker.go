// Package main shows a credential broker that keeps secrets out of
// language-visible context. The model proposes an operation; the host asks the
// broker for a narrow, task-bound handle; a trusted executor redeems the handle
// and returns only the scoped result. All data is invented.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
)

// Errors the broker returns. Every one of them means "do not call the resource".
var (
	ErrDenied        = errors.New("policy denied")
	ErrUnknownHandle = errors.New("unknown handle")
	ErrWrongAudience = errors.New("wrong audience")
	ErrOutOfScope    = errors.New("action or resource outside grant")
	ErrExpired       = errors.New("grant expired")
	ErrRevoked       = errors.New("grant or parent revoked")
	ErrReplay        = errors.New("one-time handle already used")
	ErrWidening      = errors.New("child grant exceeds parent")
	ErrUnavailable   = errors.New("broker unavailable")
)

// Request is what the trusted host sends after it has validated the model's
// proposal. The actor and task come from the authenticated session, not from
// model output.
type Request struct {
	Actor    string
	Task     string
	Purpose  string
	Audience string // the resource server the credential is good for
	Action   string
	Resource string
	TTL      time.Duration
	OneTime  bool
}

// Handle is an opaque reference. It is not the secret, and it is given to the
// executor, not to the model.
type Handle string

type grant struct {
	Request
	expires time.Time
	parent  Handle
	used    bool
	revoked bool
}

// AuditRecord is safe to log: it carries a hash of the handle, never the
// handle or the secret.
type AuditRecord struct {
	HandleHash string
	Actor      string
	Task       string
	Audience   string
	Action     string
	Resource   string
	Expires    time.Time
	Outcome    string
}

// Policy decides one exact request. Deny is the default.
type Policy func(Request) bool

// Broker issues, attenuates, redeems, and revokes grants.
type Broker struct {
	mu      sync.Mutex
	policy  Policy
	secrets map[string]string // audience -> secret; never leaves the broker except to Redeem
	grants  map[Handle]*grant
	now     func() time.Time
	Down    bool // simulate an outage
	Log     []AuditRecord
}

// NewBroker returns a broker with the given policy and per-audience secrets.
func NewBroker(p Policy, secrets map[string]string, now func() time.Time) *Broker {
	return &Broker{policy: p, secrets: secrets, grants: map[Handle]*grant{}, now: now}
}

func newHandle() Handle {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return Handle("h_" + hex.EncodeToString(b))
}

func hashHandle(h Handle) string {
	if h == "" {
		return "none" // denied before issuance
	}
	sum := sha256.Sum256([]byte(h))
	return hex.EncodeToString(sum[:6])
}

func (b *Broker) audit(h Handle, r Request, exp time.Time, outcome string) {
	b.Log = append(b.Log, AuditRecord{hashHandle(h), r.Actor, r.Task, r.Audience, r.Action, r.Resource, exp, outcome})
}

// Issue evaluates policy for one exact request and returns a handle bound to
// audience, actor, task, action, resource, and expiry.
func (b *Broker) Issue(r Request) (Handle, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Down {
		return "", ErrUnavailable
	}
	if !b.policy(r) {
		b.audit("", r, time.Time{}, "deny")
		return "", ErrDenied
	}
	h := newHandle()
	g := &grant{Request: r, expires: b.now().Add(r.TTL)}
	b.grants[h] = g
	b.audit(h, r, g.expires, "issued")
	return h, nil
}

// Delegate derives a child grant. Attenuation is explicit: same actor and
// audience, same action, a resource inside the parent's, and an expiry no
// later than the parent's.
func (b *Broker) Delegate(parent Handle, r Request) (Handle, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Down {
		return "", ErrUnavailable
	}
	p, ok := b.grants[parent]
	if !ok {
		return "", ErrUnknownHandle
	}
	if err := b.liveLocked(parent); err != nil {
		return "", err
	}
	exp := b.now().Add(r.TTL)
	if r.Actor != p.Actor || r.Audience != p.Audience || r.Action != p.Action ||
		!strings.HasPrefix(r.Resource, p.Resource) || exp.After(p.expires) {
		b.audit("", r, exp, "deny: widening")
		return "", ErrWidening
	}
	h := newHandle()
	b.grants[h] = &grant{Request: r, expires: exp, parent: parent}
	b.audit(h, r, exp, "delegated")
	return h, nil
}

// liveLocked walks the delegation chain: a child dies with its parent.
func (b *Broker) liveLocked(h Handle) error {
	for cur := h; cur != ""; {
		g, ok := b.grants[cur]
		if !ok {
			return ErrUnknownHandle
		}
		if g.revoked {
			return ErrRevoked
		}
		if !b.now().Before(g.expires) {
			return ErrExpired
		}
		cur = g.parent
	}
	return nil
}

// Redeem is called only by the trusted executor, at the moment of the
// protected call. Checks and the single-use mark happen under one lock, so
// concurrent redemptions of a one-time handle cannot both succeed.
func (b *Broker) Redeem(h Handle, audience, action, resource string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Down {
		return "", ErrUnavailable
	}
	g, ok := b.grants[h]
	if !ok {
		return "", ErrUnknownHandle
	}
	fail := func(err error) (string, error) {
		b.audit(h, g.Request, g.expires, "reject: "+err.Error())
		return "", err
	}
	// Every check runs under one lock, so two racing redemptions
	// of a one-time handle cannot both succeed.
	if err := b.liveLocked(h); err != nil { // expired, revoked, or parent revoked
		return fail(err)
	}
	if audience != g.Audience {
		return fail(ErrWrongAudience)
	}
	if action != g.Action || !strings.HasPrefix(resource, g.Resource) {
		return fail(ErrOutOfScope)
	}
	if g.OneTime && g.used {
		return fail(ErrReplay)
	}
	g.used = true
	b.audit(h, g.Request, g.expires, "redeemed")
	return b.secrets[audience], nil
}

// Revoke kills a grant and, through liveLocked, every grant derived from it.
func (b *Broker) Revoke(h Handle) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if g, ok := b.grants[h]; ok {
		g.revoked = true
		b.audit(h, g.Request, g.expires, "revoked")
	}
}
