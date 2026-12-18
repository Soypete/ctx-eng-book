package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T) (string, *Namespace) {
	t.Helper()
	base := t.TempDir()
	if err := Fixture(base); err != nil {
		t.Fatal(err)
	}
	ns, err := NewNamespace(base, Task{Tenant: "acme", ID: "t-81"}, 1024)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ns.Close)
	return base, ns
}

// The naive prefix check is not a boundary: three different attempts leak
// another tenant's data, and the "read-only" evidence is overwritten.
func TestNaivePrefixLeaks(t *testing.T) {
	base, ns := setup(t)
	want := map[string]string{
		"traversal to globex":      "LEAK: globex",
		"sibling prefix acme-labs": "LEAK: acme-labs",
		"symlink escape":           "LEAK: globex",
		"write to evidence":        "wrote",
		"oversized read":           "allow",
	}
	for _, a := range Attempts {
		w, ok := want[a.Name]
		if !ok {
			continue
		}
		naive, _ := Outcome(base, ns, a)
		if !strings.HasPrefix(naive, w) {
			t.Errorf("%s: naive = %q, want prefix %q", a.Name, naive, w)
		}
	}
}

// The per-task namespace denies every escape and never returns another
// tenant's data, while the legitimate read and scratch write still work.
func TestScopedNamespaceHolds(t *testing.T) {
	base, ns := setup(t)
	for _, a := range Attempts {
		_, scoped := Outcome(base, ns, a)
		if strings.Contains(scoped, "LEAK") {
			t.Errorf("%s: scoped namespace leaked: %s", a.Name, scoped)
		}
		legit := a.Name == "read own evidence" || a.Name == "write own scratch"
		if legit && strings.HasPrefix(scoped, "deny") {
			t.Errorf("%s: legitimate access denied: %s", a.Name, scoped)
		}
		if !legit && !strings.HasPrefix(scoped, "deny") {
			t.Errorf("%s: want deny, got %s", a.Name, scoped)
		}
	}
	got, err := os.ReadFile(filepath.Join(base, "tenant/acme/tasks/t-81/scratch/draft.txt"))
	if err != nil || string(got) != "draft" {
		t.Fatalf("scratch write not on disk: %q %v", got, err)
	}
}

func TestScopedErrorsAreSpecific(t *testing.T) {
	_, ns := setup(t)
	cases := []struct {
		path  string
		write bool
		want  error
	}{
		{"/evidence/../../globex/evidence/policy.txt", false, ErrBadPath},
		{"evidence/policy.txt", false, ErrBadPath},
		{"/evidence//policy.txt", false, ErrBadPath},
		{"/billing/cards.txt", false, ErrUndeclared},
		{"/evidence/policy.txt", true, ErrReadOnly},
		{"/evidence/dump.txt", false, ErrTooLarge},
	}
	for _, c := range cases {
		var err error
		if c.write {
			err = ns.Write(c.path, []byte("x"))
		} else {
			_, err = ns.Read(c.path)
		}
		if !errors.Is(err, c.want) {
			t.Errorf("%s (write=%v): err = %v, want %v", c.path, c.write, err, c.want)
		}
	}
}

// The tenant comes from the task, so the same path resolves to different
// data for different tenants and the model cannot name its way across.
func TestTenantBoundByHost(t *testing.T) {
	base, _ := setup(t)
	globex, err := NewNamespace(base, Task{Tenant: "globex", ID: "t-9"}, 1024)
	if err != nil {
		t.Fatal(err)
	}
	defer globex.Close()
	b, err := globex.Read("/evidence/policy.txt")
	if err != nil || !strings.HasPrefix(string(b), "globex:") {
		t.Fatalf("globex task read %q %v", b, err)
	}
}
