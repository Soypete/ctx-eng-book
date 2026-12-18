# Mounts and namespaces: a path is not a boundary

## Teaching goal and scope

A task for tenant `acme` gets file access two ways:

- **Naive prefix check.** The model sees paths like `/tenant/acme/evidence/policy.txt`
  and the host allows anything that starts with `/tenant/acme`. Traversal
  (`/tenant/acme/../globex/...`), a sibling tenant (`/tenant/acme-labs/...`), and a
  planted symlink all read another tenant's data; "read-only" evidence is
  overwritten; an undeclared directory and an oversized file are read.
- **Per-task namespace.** The host builds a mount table from the authenticated task
  (`/evidence` read-only, `/scratch` read-write, both pointing at that tenant's
  directories). The tenant never appears in a model-visible path. Paths must be clean
  and absolute, must name a declared mount, writes need a read-write mount, opens go
  through Go's `os.Root` (which refuses `..` and symlinks that leave the mount), and
  reads stop at a byte limit.

`go run .` prints both outcomes for each attempt. The tests assert that the naive check
leaks, that the namespace denies every escape with a specific error while the
legitimate read and scratch write still work, and that the same path resolves to
different data for different tenants because the tenant comes from the task.

This is path resolution only. There is no process sandbox, OS namespace, network
policy, CPU/memory limit, or backend authorization here, and the post says those are
still needed. All tenants and data are invented.

## Run and validate

From this directory (Go 1.25 or later, for `os.Root.WriteFile`):

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch12.03-mounts-namespaces-isolation/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
