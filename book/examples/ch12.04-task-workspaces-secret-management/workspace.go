// Package main shows a per-task workspace that holds tool handles but never
// secret material. The broker keeps the secret and attaches it at the
// outbound boundary; cleanup revokes handles, not just directories.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Handle is an opaque reference to a credential lease. It is safe to write
// into the model-facing workspace because it is useless outside its task and
// after revocation.
type Handle string

var (
	ErrUnknownHandle = errors.New("unknown handle")
	ErrRevoked       = errors.New("handle revoked")
	ErrWrongTask     = errors.New("handle belongs to another task")
	ErrOutsideRoot   = errors.New("path outside workspace base")
)

// Upstream is the external service. Only the broker ever passes it a credential.
type Upstream func(credential, tool, args string) (string, error)

type lease struct {
	task    string
	secret  string // name of the secret, not its value
	revoked bool
}

// Broker is the trusted boundary that holds secret values.
type Broker struct {
	mu       sync.Mutex
	secrets  map[string]string // secret name -> value
	leases   map[Handle]*lease
	upstream Upstream
}

func NewBroker(secrets map[string]string, up Upstream) *Broker {
	return &Broker{secrets: secrets, leases: map[Handle]*lease{}, upstream: up}
}

// Lease issues a handle bound to one task and one named secret.
func (b *Broker) Lease(task, secret string) (Handle, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.secrets[secret]; !ok {
		return "", fmt.Errorf("no secret %q", secret)
	}
	h := Handle("h_" + randomID())
	b.leases[h] = &lease{task: task, secret: secret}
	return h, nil
}

// Revoke ends a lease. It is independent of deleting any files.
func (b *Broker) Revoke(h Handle) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if l, ok := b.leases[h]; ok {
		l.revoked = true
	}
}

// Invoke runs a tool call for a task. The credential is looked up and
// attached here; the caller only ever sees the handle and the result.
func (b *Broker) Invoke(task string, h Handle, tool, args string) (string, error) {
	b.mu.Lock()
	l, ok := b.leases[h]
	if !ok {
		b.mu.Unlock()
		return "", ErrUnknownHandle
	}
	if l.revoked {
		b.mu.Unlock()
		return "", ErrRevoked
	}
	if l.task != task { // a handle copied into another workspace is inert
		b.mu.Unlock()
		return "", ErrWrongTask
	}
	cred := b.secrets[l.secret]
	b.mu.Unlock()
	return b.upstream(cred, tool, args) // secret attached at the outbound edge
}

// Layout is the model-facing tree. There is deliberately no secrets/ entry.
var Layout = []string{"task", "evidence", "tools", "output", "scratch", "audit"}

// Workspace is a bounded, disposable view for one task execution.
type Workspace struct {
	Base, Root    string
	TaskID, Owner string
	PolicyVersion string
	Declared      []string // output file names allowed to be promoted
	handles       []Handle
	audit         []string
}

// Create builds an owned workspace with an unpredictable execution ID.
func Create(base, owner, policy string, declared []string) (*Workspace, error) {
	id := "task-" + randomID()
	root := filepath.Join(base, id)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	for _, d := range Layout {
		if err := os.Mkdir(filepath.Join(root, d), 0o700); err != nil {
			return nil, err
		}
	}
	w := &Workspace{Base: base, Root: root, TaskID: id, Owner: owner, PolicyVersion: policy, Declared: declared}
	w.log("created owner=%s policy=%s", owner, policy)
	return w, nil
}

// AddTool leases a handle and writes a tool description that carries only
// the handle.
func (w *Workspace) AddTool(b *Broker, name, secret string) (Handle, error) {
	h, err := b.Lease(w.TaskID, secret)
	if err != nil {
		return "", err
	}
	w.handles = append(w.handles, h)
	desc, _ := json.MarshalIndent(map[string]string{"tool": name, "handle": string(h)}, "", "  ")
	if err := os.WriteFile(filepath.Join(w.Root, "tools", name+".json"), desc, 0o600); err != nil {
		return "", err
	}
	w.log("tool %s handle=%s", name, h)
	return h, nil
}

// Promote copies only declared outputs out of the workspace. Anything else
// in output/ stays behind and expires with the workspace.
func (w *Workspace) Promote(dest string) ([]string, error) {
	var promoted []string
	for _, name := range w.Declared {
		src := filepath.Join(w.Root, "output", name)
		fi, err := os.Lstat(src)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return promoted, err
		}
		if !fi.Mode().IsRegular() { // refuse symlinks and devices
			w.log("refused to promote %s: not a regular file", name)
			continue
		}
		if err := copyFile(src, filepath.Join(dest, name)); err != nil {
			return promoted, err
		}
		promoted = append(promoted, name)
	}
	w.log("promoted %v", promoted)
	return promoted, nil
}

// Cleanup revokes every handle, then removes the tree without following
// symbolic links and only if the root is still inside the base.
func (w *Workspace) Cleanup(b *Broker) error {
	for _, h := range w.handles {
		b.Revoke(h)
	}
	w.log("revoked %d handles", len(w.handles))
	rel, err := filepath.Rel(w.Base, w.Root)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || strings.ContainsRune(rel, filepath.Separator) {
		return ErrOutsideRoot
	}
	fi, err := os.Lstat(w.Root)
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return ErrOutsideRoot
	}
	// os.RemoveAll removes symlinks themselves, never their targets.
	if err := os.RemoveAll(w.Root); err != nil {
		return err
	}
	w.log("removed workspace")
	return nil
}

// Audit returns event references recorded for this workspace. They name
// handles and policy versions, never secret values.
func (w *Workspace) Audit() []string { return append([]string(nil), w.audit...) }

func (w *Workspace) log(format string, args ...any) {
	w.audit = append(w.audit, w.TaskID+" "+fmt.Sprintf(format, args...))
}

func randomID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
