package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

const secret = "sk_live_INVENTED_9f2c"

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func allowAll(Request) bool { return true }

func newTestBroker() (*Broker, *clock) {
	c := &clock{t: time.Date(2027, 2, 19, 9, 0, 0, 0, time.UTC)}
	return NewBroker(allowAll, map[string]string{"tickets-api": secret}, c.now), c
}

func baseReq() Request {
	return Request{Actor: "user:ana", Task: "task-7", Purpose: "answer-ticket", Audience: "tickets-api",
		Action: "read", Resource: "tickets/acme/", TTL: time.Minute}
}

// The core claim: nothing language-visible carries the secret or the handle.
func TestSecretNeverReachesModelOrLog(t *testing.T) {
	host, results := demo()
	visible, _ := json.Marshal(results)
	logged := fmt.Sprintf("%+v", host.Broker.Log)
	for name, s := range map[string]string{"model context": string(visible), "audit log": logged} {
		if strings.Contains(s, secret) {
			t.Errorf("secret appeared in %s: %s", name, s)
		}
		if strings.Contains(s, "h_") {
			t.Errorf("raw handle appeared in %s: %s", name, s)
		}
	}
	if results[0].Text == "" {
		t.Errorf("allowed read returned no data: %+v", results[0])
	}
	if !strings.Contains(results[1].Error, "denied") {
		t.Errorf("billing read should be denied before any call: %+v", results[1])
	}
}

func TestWrongAudienceAndScope(t *testing.T) {
	b, _ := newTestBroker()
	h, _ := b.Issue(baseReq())
	if _, err := b.Redeem(h, "billing-api", "read", "tickets/acme/42"); !errors.Is(err, ErrWrongAudience) {
		t.Errorf("wrong audience: got %v", err)
	}
	if _, err := b.Redeem(h, "tickets-api", "delete", "tickets/acme/42"); !errors.Is(err, ErrOutOfScope) {
		t.Errorf("wrong action: got %v", err)
	}
	if _, err := b.Redeem(h, "tickets-api", "read", "tickets/other/1"); !errors.Is(err, ErrOutOfScope) {
		t.Errorf("wrong resource: got %v", err)
	}
}

func TestExpiry(t *testing.T) {
	b, c := newTestBroker()
	h, _ := b.Issue(baseReq())
	c.t = c.t.Add(2 * time.Minute)
	if _, err := b.Redeem(h, "tickets-api", "read", "tickets/acme/42"); !errors.Is(err, ErrExpired) {
		t.Errorf("expired handle: got %v", err)
	}
}

// A leaked one-time handle is useless after its first use, even under a race.
func TestConcurrentSingleUse(t *testing.T) {
	b, _ := newTestBroker()
	r := baseReq()
	r.OneTime = true
	h, _ := b.Issue(r)
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := b.Redeem(h, "tickets-api", "read", "tickets/acme/42"); err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("one-time handle redeemed %d times", wins)
	}
}

func TestDelegationAttenuatesAndDiesWithParent(t *testing.T) {
	b, _ := newTestBroker()
	parent, _ := b.Issue(baseReq())

	wider := baseReq()
	wider.Resource = "tickets/" // broader than parent
	if _, err := b.Delegate(parent, wider); !errors.Is(err, ErrWidening) {
		t.Errorf("wider resource: got %v", err)
	}
	longer := baseReq()
	longer.Resource = "tickets/acme/42"
	longer.TTL = time.Hour // outlives parent
	if _, err := b.Delegate(parent, longer); !errors.Is(err, ErrWidening) {
		t.Errorf("longer TTL: got %v", err)
	}
	write := baseReq()
	write.Action = "write"
	if _, err := b.Delegate(parent, write); !errors.Is(err, ErrWidening) {
		t.Errorf("new action: got %v", err)
	}

	narrow := baseReq()
	narrow.Resource = "tickets/acme/42"
	narrow.TTL = 30 * time.Second
	child, err := b.Delegate(parent, narrow)
	if err != nil {
		t.Fatalf("narrow child: %v", err)
	}
	b.Revoke(parent)
	if _, err := b.Redeem(child, "tickets-api", "read", "tickets/acme/42"); !errors.Is(err, ErrRevoked) {
		t.Errorf("child after parent revocation: got %v", err)
	}
}

func TestBrokerOutageFailsClosed(t *testing.T) {
	host, _ := demo()
	host.Broker.Down = true
	res := host.Execute(Proposal{Action: "read", Resource: "tickets/acme/42"})
	if res.Text != "" || !strings.Contains(res.Error, "unavailable") {
		t.Errorf("outage should fail closed with no data: %+v", res)
	}
}

// A model that asks for the credential gets an operation result, not a field.
func TestModelCannotRequestCredential(t *testing.T) {
	host, _ := demo()
	res := host.Execute(Proposal{Action: "read_secret", Resource: "tickets/acme/42"})
	b, _ := json.Marshal(res)
	if strings.Contains(string(b), secret) || res.Error == "" {
		t.Errorf("credential request should be denied without echo: %s", b)
	}
}
