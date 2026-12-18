package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T) (*Broker, *Workspace, Handle) {
	t.Helper()
	b := NewBroker(map[string]string{"ticket-api": fakeToken}, fakeTicketAPI)
	w, err := Create(t.TempDir(), "support-team", "support-policy/v7", []string{"summary.md"})
	if err != nil {
		t.Fatal(err)
	}
	h, err := w.AddTool(b, "list_tickets", "ticket-api")
	if err != nil {
		t.Fatal(err)
	}
	return b, w, h
}

func TestWorkspaceNeverContainsSecretMaterial(t *testing.T) {
	_, w, _ := setup(t)
	err := filepath.WalkDir(w.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && strings.Contains(strings.ToLower(d.Name()), "secret") {
			t.Errorf("model-readable secrets directory: %s", p)
		}
		if !d.IsDir() {
			data, _ := os.ReadFile(p)
			if strings.Contains(string(data), fakeToken) {
				t.Errorf("secret value found in %s", p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range w.Audit() {
		if strings.Contains(e, fakeToken) {
			t.Errorf("secret value in audit event %q", e)
		}
	}
}

func TestHandleWorksOnlyForItsTaskAndUntilCleanup(t *testing.T) {
	b, w, h := setup(t)
	if _, err := b.Invoke(w.TaskID, h, "list_tickets", "customer=c-104"); err != nil {
		t.Fatalf("handle should work during its task: %v", err)
	}
	if _, err := b.Invoke("task-other", h, "list_tickets", "customer=c-104"); !errors.Is(err, ErrWrongTask) {
		t.Fatalf("copied handle: err=%v, want ErrWrongTask", err)
	}
	if err := w.Cleanup(b); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Invoke(w.TaskID, h, "list_tickets", "customer=c-104"); !errors.Is(err, ErrRevoked) {
		t.Fatalf("after cleanup: err=%v, want ErrRevoked", err)
	}
	if _, err := os.Stat(w.Root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("workspace root still exists: %v", err)
	}
}

func TestRevocationDoesNotDependOnDeletingFiles(t *testing.T) {
	b, w, h := setup(t)
	b.Revoke(h) // e.g. policy revoked mid-task; the tool file is still on disk
	if _, err := os.Stat(filepath.Join(w.Root, "tools", "list_tickets.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Invoke(w.TaskID, h, "list_tickets", "x"); !errors.Is(err, ErrRevoked) {
		t.Fatalf("err=%v, want ErrRevoked", err)
	}
}

func TestCleanupDoesNotFollowSymlinksOutOfTheWorkspace(t *testing.T) {
	b, w, _ := setup(t)
	outside := filepath.Join(t.TempDir(), "precious.txt")
	if err := os.WriteFile(outside, []byte("not yours"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(w.Root, "scratch", "escape")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	if err := w.Cleanup(b); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("cleanup deleted a file outside the workspace: %v", err)
	}
}

func TestCleanupRefusesARootOutsideTheBase(t *testing.T) {
	b, w, _ := setup(t)
	w.Root = filepath.Dir(w.Base) // tampered or stale state
	if err := w.Cleanup(b); !errors.Is(err, ErrOutsideRoot) {
		t.Fatalf("err=%v, want ErrOutsideRoot", err)
	}
}

func TestPromoteOnlyDeclaredRegularFiles(t *testing.T) {
	_, w, _ := setup(t)
	out := filepath.Join(w.Root, "output")
	os.WriteFile(filepath.Join(out, "summary.md"), []byte("3 open tickets"), 0o600)
	os.WriteFile(filepath.Join(out, "debug-dump.txt"), []byte("raw context"), 0o600)
	dest := t.TempDir()
	got, err := w.Promote(dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "summary.md" {
		t.Fatalf("promoted %v, want [summary.md]", got)
	}
	if _, err := os.Stat(filepath.Join(dest, "debug-dump.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("undeclared output was promoted")
	}
}
