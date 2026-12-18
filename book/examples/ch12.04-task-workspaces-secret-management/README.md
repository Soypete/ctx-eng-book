# Task workspaces: handles, not secrets

## Teaching goal and scope

A per-task workspace is the bounded, disposable directory a model-driven task
works in. This example builds one with an unpredictable task ID, an owner, a
policy version, and a fixed layout (`task/ evidence/ tools/ output/ scratch/
audit/`). There is deliberately no `secrets/` directory.

Tools get an opaque **handle**, written into `tools/<name>.json`. The secret
value stays inside a trusted **broker**, which looks it up and attaches it only
at the outbound call (`Broker.Invoke`). The tests prove that:

- no file in the workspace, and no audit event, contains the secret value;
- a handle works only for the task it was leased to, so copying it into
  another task's workspace does nothing;
- revocation is independent of file deletion, and cleanup revokes every
  handle before it removes the tree;
- cleanup does not follow a symlink out of the workspace, and refuses a root
  that is no longer inside the workspace base;
- only declared outputs that are regular files get promoted out of `output/`.

There is no real network call, secret manager, sandbox, or model. The broker
runs in-process here; in production it would be a separate proxy, sidecar, or
platform identity so a compromised executor process cannot read its memory.
The token and data are invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch12.04-task-workspaces-secret-management/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
