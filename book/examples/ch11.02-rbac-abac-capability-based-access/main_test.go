package main

import (
	"errors"
	"testing"
	"time"
)

type fixture struct {
	clock time.Time
	b     *Broker
	srv   *ReportServer
	ana   Actor
	task  Task
}

func setup() *fixture {
	f := &fixture{clock: time.Date(2027, 2, 17, 9, 0, 0, 0, time.UTC)}
	f.b = NewBroker(func() time.Time { return f.clock })
	f.srv = &ReportServer{Audience: "reports-api", Broker: f.b, Reports: map[string]Report{
		"acme/q3":      {"acme/q3", "acme", "internal", "acme q3"},
		"acme/payroll": {"acme/payroll", "acme", "restricted", "acme payroll"},
		"globex/q3":    {"globex/q3", "globex", "internal", "globex q3"},
	}}
	f.ana = Actor{ID: "u-17", Tenant: "acme", Roles: []string{"analyst"}}
	f.task = Task{ID: "t-1", Kind: "summarize_report", Purpose: "quarterly_review", Report: "acme/q3"}
	return f
}

func (f *fixture) grant(t *testing.T) string {
	t.Helper()
	tok, err := f.b.Delegate(f.ana, f.task, f.srv.Reports["acme/q3"], "reports-api")
	if err != nil {
		t.Fatalf("delegate: %v", err)
	}
	return tok
}

// The broad scope check cannot tell acme's report from globex's; the grant can.
func TestBroadScopeIsNotLeastPrivilege(t *testing.T) {
	if !scopeAllows("reports.read profile", "reports.read") {
		t.Fatal("scope check should pass for any report; that is the problem")
	}
	f := setup()
	tok := f.grant(t)
	if _, err := f.srv.Read(tok, "acme/q3", "read"); err != nil {
		t.Fatalf("in-scope read denied: %v", err)
	}
	if _, err := f.srv.Read(tok, "globex/q3", "read"); !errors.Is(err, ErrDenied) {
		t.Fatal("cross-tenant read with an acme grant must be denied")
	}
}

func TestEnforcementRejectsOutsideTheEnvelope(t *testing.T) {
	cases := map[string]func(f *fixture, tok string) (string, string, string){
		"task widening: another report": func(f *fixture, tok string) (string, string, string) { return tok, "acme/payroll", "read" },
		"task widening: another action": func(f *fixture, tok string) (string, string, string) { return tok, "acme/q3", "export" },
		"forged token": func(f *fixture, tok string) (string, string, string) {
			return "made-up-by-the-model", "acme/q3", "read"
		},
		"OIDC ID token as authorization": func(f *fixture, tok string) (string, string, string) {
			return "eyJhbGciOi.id-token-for-the-client.sig", "acme/q3", "read"
		},
		"expired grant": func(f *fixture, tok string) (string, string, string) {
			f.clock = f.clock.Add(3 * time.Minute)
			return tok, "acme/q3", "read"
		},
		"revoked grant": func(f *fixture, tok string) (string, string, string) {
			f.b.Revoke(tok)
			return tok, "acme/q3", "read"
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			f := setup()
			tok, res, act := mutate(f, f.grant(t))
			if _, err := f.srv.Read(tok, res, act); !errors.Is(err, ErrDenied) {
				t.Fatalf("want denied, got %v", err)
			}
		})
	}
}

func TestWrongAudienceDenied(t *testing.T) {
	f := setup()
	tok, err := f.b.Delegate(f.ana, f.task, f.srv.Reports["acme/q3"], "billing-api")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.srv.Read(tok, "acme/q3", "read"); !errors.Is(err, ErrDenied) {
		t.Fatal("grant minted for billing-api must not work at reports-api")
	}
}

func TestPolicyLayersDenyBeforeAnyGrant(t *testing.T) {
	f := setup()
	cases := map[string]struct {
		a Actor
		t Task
		r string
	}{
		"RBAC: role cannot start export":       {f.ana, Task{"t-2", "export_report", "quarterly_review", "acme/q3"}, "acme/q3"},
		"ABAC: other tenant":                   {f.ana, Task{"t-3", "summarize_report", "quarterly_review", "globex/q3"}, "globex/q3"},
		"ABAC: restricted needs audit purpose": {f.ana, Task{"t-4", "summarize_report", "quarterly_review", "acme/payroll"}, "acme/payroll"},
		"role change: actor lost analyst":      {Actor{"u-17", "acme", nil}, f.task, "acme/q3"},
		"task names a different report":        {f.ana, f.task, "acme/payroll"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := f.b.Delegate(c.a, c.t, f.srv.Reports[c.r], "reports-api"); !errors.Is(err, ErrDenied) {
				t.Fatalf("want denied, got %v", err)
			}
		})
	}
	auditor := Actor{"u-9", "acme", []string{"auditor"}}
	audit := Task{"t-5", "summarize_report", "audit", "acme/payroll"}
	if _, err := f.b.Delegate(auditor, audit, f.srv.Reports["acme/payroll"], "reports-api"); err != nil {
		t.Fatalf("auditor with audit purpose should get a grant: %v", err)
	}
}

func TestAuditNeverRecordsTheToken(t *testing.T) {
	f := setup()
	tok := f.grant(t)
	f.srv.Read(tok, "acme/q3", "read")
	f.srv.Read(tok, "globex/q3", "read")
	if len(f.b.Log) != 3 {
		t.Fatalf("want grant, allow, deny records; got %d", len(f.b.Log))
	}
	for _, e := range f.b.Log {
		if e.DecisionID == tok || e.Subject == tok || e.Resource == tok {
			t.Fatal("token value leaked into audit")
		}
		if e.Policy != policyVersion {
			t.Fatal("audit must record the policy version")
		}
	}
}
