# Composing RBAC, ABAC, and a delegated grant around one call

## Teaching goal and scope

A broad scope string such as `reports.read` cannot tell one tenant's report from
another's. This example composes three layers around one protected read:

- **RBAC** (`hasTaskRole`): which task classes a role may start.
- **ABAC** (`attributesAllow`): tenant, purpose, and classification.
- **Delegated grant** (`Broker.Delegate`): a short-lived reference token for one
  resource, one action, one audience, and one task.

The `ReportServer` is the enforcement point. It rejects unknown or forged tokens,
an OpenID Connect ID token offered as authorization, the wrong audience, expiry,
revocation, and task widening (another report or another action). Audit records keep
the policy version, subject, resource, and outcome, never the token.

Tokens here are reference tokens (the server looks them up in the broker), so
revocation is immediate. Self-contained tokens trade that for fewer lookups.
There is no real OAuth server, no model call, and no persistence. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch11.02-rbac-abac-capability-based-access/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
