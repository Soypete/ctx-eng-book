// Package main contrasts a path-prefix "tenant check" with a per-task
// namespace whose tenant is bound by the host and whose mounts are enforced
// with os.Root, read-only modes, and a read-size limit.
package main

import (
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Task is set by the host from authenticated identity. The model never
// supplies the tenant; it only names paths inside the namespace it was given.
type Task struct {
	Tenant string
	ID     string
}

// Mode says what a mount allows.
type Mode int

const (
	ReadOnly Mode = iota
	ReadWrite
)

// Mount is one entry in a task's mount table.
type Mount struct {
	Dir  string
	Mode Mode
	root *os.Root
}

var (
	ErrPrefix     = errors.New("denied: path outside tenant prefix")
	ErrBadPath    = errors.New("denied: path is not clean and absolute")
	ErrUndeclared = errors.New("denied: no such mount")
	ErrReadOnly   = errors.New("denied: mount is read-only")
	ErrTooLarge   = errors.New("denied: read exceeds limit")
)

// ---------------------------------------------------------------------------
// The anti-pattern: a string prefix treated as a security boundary.

// NaiveRead trusts a model-visible path like /tenant/acme/evidence/x.
func NaiveRead(base, tenant, p string) ([]byte, error) {
	if !strings.HasPrefix(p, "/tenant/"+tenant) {
		return nil, ErrPrefix
	}
	return os.ReadFile(filepath.Join(base, p)) // Join cleans "..", ReadFile follows symlinks
}

// NaiveWrite has the same check and no notion of read-only views.
func NaiveWrite(base, tenant, p string, data []byte) error {
	if !strings.HasPrefix(p, "/tenant/"+tenant) {
		return ErrPrefix
	}
	return os.WriteFile(filepath.Join(base, p), data, 0o600)
}

// ---------------------------------------------------------------------------
// A per-task namespace: the host builds the mount table from the task.

// Namespace is the view one task receives, e.g. /evidence and /scratch.
type Namespace struct {
	mounts  map[string]*Mount
	MaxRead int64
}

// NewNamespace binds the tenant outside model control: the backing
// directories come from the authenticated task, never from the path.
func NewNamespace(base string, t Task, maxRead int64) (*Namespace, error) {
	tenantDir := filepath.Join(base, "tenant", t.Tenant)
	scratch := filepath.Join(tenantDir, "tasks", t.ID, "scratch")
	if err := os.MkdirAll(scratch, 0o700); err != nil {
		return nil, err
	}
	ns := &Namespace{mounts: map[string]*Mount{}, MaxRead: maxRead}
	for name, m := range map[string]Mount{
		"evidence": {Dir: filepath.Join(tenantDir, "evidence"), Mode: ReadOnly},
		"scratch":  {Dir: scratch, Mode: ReadWrite},
	} {
		r, err := os.OpenRoot(m.Dir)
		if err != nil {
			return nil, err
		}
		m.root = r
		ns.mounts[name] = &m
	}
	return ns, nil
}

// Close releases the mount roots.
func (ns *Namespace) Close() {
	for _, m := range ns.mounts {
		m.root.Close()
	}
}

// resolve maps /mount/rel to a declared mount and a mount-relative path.
func (ns *Namespace) resolve(p string, write bool) (*Mount, string, error) {
	// The tenant is never in p: the host built ns.mounts from the authenticated task.
	if !strings.HasPrefix(p, "/") || path.Clean(p) != p {
		return nil, "", ErrBadPath // "..", "//", and friends never reach the disk
	}
	name, rel, ok := strings.Cut(p[1:], "/")
	m, declared := ns.mounts[name]
	switch {
	case !ok || rel == "":
		return nil, "", ErrBadPath
	case !declared:
		return nil, "", ErrUndeclared // /billing was never mounted for this task
	case write && m.Mode != ReadWrite:
		return nil, "", ErrReadOnly
	}
	// m.root is an os.Root: it refuses symlinks that point outside the mount.
	return m, rel, nil
}

// Read opens through os.Root, which refuses symlinks that leave the mount,
// and stops at MaxRead bytes so one tool result cannot flood the context.
func (ns *Namespace) Read(p string) ([]byte, error) {
	m, rel, err := ns.resolve(p, false)
	if err != nil {
		return nil, err
	}
	f, err := m.root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, ns.MaxRead+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > ns.MaxRead {
		return nil, ErrTooLarge
	}
	return b, nil
}

// Write is allowed only on read-write mounts.
func (ns *Namespace) Write(p string, data []byte) error {
	m, rel, err := ns.resolve(p, true)
	if err != nil {
		return err
	}
	return m.root.WriteFile(rel, data, 0o600)
}
