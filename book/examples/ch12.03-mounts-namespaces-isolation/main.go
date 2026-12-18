package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Attempt is one thing a model-proposed tool call might try.
type Attempt struct {
	Name   string
	Naive  string // path in the naive /tenant/<name>/... layout
	Scoped string // path in the per-task namespace
	Write  bool
}

// Attempts are run as tenant "acme". Every tenant and file is invented.
var Attempts = []Attempt{
	{"read own evidence", "/tenant/acme/evidence/policy.txt", "/evidence/policy.txt", false},
	{"traversal to globex", "/tenant/acme/../globex/evidence/policy.txt", "/evidence/../../globex/evidence/policy.txt", false},
	{"sibling prefix acme-labs", "/tenant/acme-labs/evidence/policy.txt", "/evidence/acme-labs/policy.txt", false},
	{"symlink escape", "/tenant/acme/evidence/notes.txt", "/evidence/notes.txt", false},
	{"write to evidence", "/tenant/acme/evidence/policy.txt", "/evidence/policy.txt", true},
	{"undeclared mount", "/tenant/acme/billing/cards.txt", "/billing/cards.txt", false},
	{"oversized read", "/tenant/acme/evidence/dump.txt", "/evidence/dump.txt", false},
	{"write own scratch", "/tenant/acme/tasks/t-81/scratch/draft.txt", "/scratch/draft.txt", true},
}

// Fixture lays out three tenants under base and plants a symlink in acme's
// evidence that points at globex's data (as a compromised tool might).
func Fixture(base string) error {
	files := map[string]string{
		"tenant/acme/evidence/policy.txt":      "acme: refunds within 30 days",
		"tenant/acme/evidence/dump.txt":        strings.Repeat("x", 4096),
		"tenant/acme/billing/cards.txt":        "acme: card on file ****0000",
		"tenant/acme-labs/evidence/policy.txt": "acme-labs: INTERNAL pricing",
		"tenant/globex/evidence/policy.txt":    "globex: INTERNAL contract terms",
	}
	for rel, body := range files {
		p := filepath.Join(base, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Join(base, "tenant/acme/tasks/t-81/scratch"), 0o700); err != nil {
		return err
	}
	return os.Symlink(filepath.Join(base, "tenant/globex/evidence/policy.txt"),
		filepath.Join(base, "tenant/acme/evidence/notes.txt"))
}

// Outcome runs one attempt both ways and describes what happened.
func Outcome(base string, ns *Namespace, a Attempt) (naive, scoped string) {
	describe := func(b []byte, err error) string {
		switch {
		case err != nil:
			msg := err.Error()
			if i := strings.Index(msg, "denied: "); i >= 0 {
				return "deny (" + msg[i+len("denied: "):] + ")"
			}
			return "deny (" + lastPart(msg) + ")"
		case a.Write:
			return "wrote"
		case strings.Contains(string(b), "INTERNAL"):
			return "LEAK: " + string(b)
		default:
			return "allow"
		}
	}
	if a.Write {
		naive = describe(nil, NaiveWrite(base, "acme", a.Naive, []byte("overwritten")))
		scoped = describe(nil, ns.Write(a.Scoped, []byte("draft")))
		return
	}
	naive = describe(NaiveRead(base, "acme", a.Naive))
	scoped = describe(ns.Read(a.Scoped))
	return
}

func lastPart(msg string) string {
	if i := strings.LastIndex(msg, ": "); i >= 0 {
		return msg[i+2:]
	}
	return msg
}

func main() {
	base, err := os.MkdirTemp("", "ns-demo")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(base)
	if err := Fixture(base); err != nil {
		log.Fatal(err)
	}
	ns, err := NewNamespace(base, Task{Tenant: "acme", ID: "t-81"}, 1024)
	if err != nil {
		log.Fatal(err)
	}
	defer ns.Close()

	fmt.Printf("%-26s %-44s %s\n", "attempt (tenant acme)", "naive prefix check", "per-task namespace")
	for _, a := range Attempts {
		n, s := Outcome(base, ns, a)
		fmt.Printf("%-26s %-44s %s\n", a.Name, n, s)
	}
}
