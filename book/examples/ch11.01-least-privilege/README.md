# Least privilege as a task-scoped authority envelope

## Teaching goal and scope

The host derives a task-scoped authority envelope from an authenticated actor and a purpose policy, then checks every model-proposed request against four scopes: principal, resource (tenant + resource IDs), action, and temporal/quantitative (expiry and call budget). The envelope's fields are unexported, so only `Derive` can construct one; nothing the model writes can mint or widen it. Every decision, allowed or denied, is appended to an audit log.

`main.go` replays the refund scenario: a support lead who could approve refunds runs a "summarize-policy" task; an injected `approve` request and a cross-tenant read are denied.

The tests cover: a read-only task cannot approve; purpose policy caps actor authority; actor authority caps the task; cross-tenant, other-resource, and other-action requests are denied and audited; expired grants and spent call budgets are denied; tasks without resources, expiry, or budget are rejected.

All data is invented. Authentication, durable audit storage, revocation, and replay protection are outside this example; it is an in-memory illustration, not an authorization server.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch11.01-least-privilege/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
