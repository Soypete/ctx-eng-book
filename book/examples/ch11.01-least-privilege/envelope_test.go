package main

import (
	"errors"
	"testing"
	"time"
)

var t0 = time.Date(2027, 2, 15, 9, 0, 0, 0, time.UTC)

func lead() Actor {
	return Actor{ID: "support-lead-7", Tenant: "acme",
		Actions: map[Action]bool{Read: true, Search: true, Approve: true}}
}

var policy = Policy{
	"summarize-policy": {Read: true, Search: true},
	"approve-refund":   {Read: true, Approve: true},
}

func readTask() Task {
	return Task{Purpose: "summarize-policy", Resources: []string{"policy/refunds-draft"},
		Actions: []Action{Read}, TTL: 5 * time.Minute, MaxCalls: 2}
}

func mustDerive(t *testing.T, task Task) *Envelope {
	t.Helper()
	env, err := Derive(lead(), policy, task, t0)
	if err != nil {
		t.Fatal(err)
	}
	return env
}

func TestReadGrantDoesNotAllowApproval(t *testing.T) {
	env := mustDerive(t, readTask())
	if err := env.Authorize(Request{"acme", "policy/refunds-draft", Read}, t0); err != nil {
		t.Fatalf("in-scope read denied: %v", err)
	}
	// The actor could approve refunds, but this task cannot.
	if err := env.Authorize(Request{"acme", "policy/refunds-draft", Approve}, t0); err == nil {
		t.Fatal("approve allowed under a read-only task")
	}
}

func TestPurposePolicyCapsActorAuthority(t *testing.T) {
	task := readTask()
	task.Actions = []Action{Read, Approve}
	if _, err := Derive(lead(), policy, task, t0); !errors.Is(err, ErrNotPermitted) {
		t.Fatalf("summarize task widened to approve: %v", err)
	}
}

func TestActorAuthorityCapsTask(t *testing.T) {
	agent := lead()
	agent.Actions = map[Action]bool{Read: true}
	task := Task{Purpose: "approve-refund", Resources: []string{"refund/order-1042"},
		Actions: []Action{Approve}, TTL: time.Minute, MaxCalls: 1}
	if _, err := Derive(agent, policy, task, t0); !errors.Is(err, ErrNotPermitted) {
		t.Fatalf("task granted more than the actor holds: %v", err)
	}
}

func TestOutOfScopeRequestsDenyAndAudit(t *testing.T) {
	cases := map[string]Request{
		"cross-tenant":   {"globex", "policy/refunds-draft", Read},
		"other resource": {"acme", "policy/payroll", Read},
		"other action":   {"acme", "policy/refunds-draft", Search},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			env := mustDerive(t, readTask())
			if err := env.Authorize(r, t0); err == nil {
				t.Fatal("out-of-scope request allowed")
			}
			if len(env.Audit) != 1 || env.Audit[0].Allowed {
				t.Fatalf("denial not audited: %+v", env.Audit)
			}
		})
	}
}

func TestExpiryAndBudget(t *testing.T) {
	ok := Request{"acme", "policy/refunds-draft", Read}

	env := mustDerive(t, readTask())
	if err := env.Authorize(ok, t0.Add(5*time.Minute)); err == nil {
		t.Fatal("expired grant allowed a read")
	}

	env = mustDerive(t, readTask())
	for i := 0; i < 2; i++ {
		if err := env.Authorize(ok, t0); err != nil {
			t.Fatalf("call %d denied: %v", i+1, err)
		}
	}
	if err := env.Authorize(ok, t0); err == nil {
		t.Fatal("call past the budget allowed")
	}
}

func TestDeriveRejectsOpenEndedTasks(t *testing.T) {
	for name, mod := range map[string]func(*Task){
		"no resources": func(t *Task) { t.Resources = nil },
		"no expiry":    func(t *Task) { t.TTL = 0 },
		"no budget":    func(t *Task) { t.MaxCalls = 0 },
	} {
		task := readTask()
		mod(&task)
		if _, err := Derive(lead(), policy, task, t0); !errors.Is(err, ErrBadTask) {
			t.Errorf("%s: got %v, want ErrBadTask", name, err)
		}
	}
}
