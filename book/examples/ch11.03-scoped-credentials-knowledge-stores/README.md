# A credential broker that keeps secrets out of model context

## Teaching goal and scope

The model proposes an operation (`read tickets/acme/42`). The trusted host asks a
broker for a handle bound to audience, actor, task, action, resource prefix, and
expiry. A trusted executor redeems the handle at the moment of the protected call
and returns only the scoped result. The model never sees the secret or the handle,
and the audit log records a hash of the handle, never the handle or the secret.

The tests cover the failure cases the post names: secret or handle appearing in
model-visible results or logs, wrong audience, out-of-scope action or resource,
expiry, concurrent redemption of a one-time handle, delegation that widens a parent
grant, a child grant surviving parent revocation, broker outage, and a model asking
for the credential.

Everything is in memory with invented data. Real token issuance, storage
encryption, rotation, workload attestation, and resource-server-side single-use
enforcement are outside this example. In production the resource server, not the
broker, has to enforce audience and single use for those checks to hold.

## Run and validate

From this directory:

```sh
go run .
go test -race .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch11.03-scoped-credentials-knowledge-stores/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
