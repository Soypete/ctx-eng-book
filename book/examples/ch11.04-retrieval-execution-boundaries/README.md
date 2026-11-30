# Retrieval and execution boundaries

## Teaching goal and scope

Two separate grants. `Retrieve` applies a read grant before ranking, so a record
outside the grant is never scored. `Executor.Commit` is the only path to a fake
refund API; it never sees the read grant and re-checks current policy, an approval
bound to the exact effect, the resource version, the refundable balance, and the
task identity at commit.

Tests cover: unauthorized records never scored, read access not authorizing a refund,
a changed amount invalidating approval, a stale resource version, a policy change
between read and commit, and replay.

Out of scope: authentication, verifying who signed an approval, durable idempotency storage, real payment APIs, and
proving that no alternate route reaches the resource. The example only shows that
this one executor enforces the check; a bypass via another tool or credential is
not tested here. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch11.04-retrieval-execution-boundaries/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
