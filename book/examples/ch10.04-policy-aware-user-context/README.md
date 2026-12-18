# Read access is not permission for every use

## Teaching goal and scope

A tiny policy decision point for personal context. The host binds principal, tenant, purpose, and policy version before retrieval; each field's policy lists which purposes may use it and how (`in_context`, `persist`, `infer`). The assembler admits only fields permitted for this purpose, records why anything was dropped, and stops when a store adapter reports a restriction as `unsupported` or `failed`.

The tests show that:

- the same shipping address is usable for shipment support and denied for marketing;
- permission to place a field in context is not permission to persist it or derive new state from it;
- revoked consent and a stale policy version deny;
- an unsupported store restriction fails closed instead of passing through.

Authentication, a real policy engine, store-side enforcement, deletion propagation, and audit logging are outside this example. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch10.04-policy-aware-user-context/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
