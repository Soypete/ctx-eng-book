# Guardrails with enforcement points

## Teaching goal and scope

A model proposes an expense payment as plain fields. The host checks the
proposal at the output boundary (schema, known category, resolved report,
authorization, current policy version, limits, required approval), then
re-authorizes at the execution boundary before paying, then verifies the
committed state at the postcondition boundary. Every check returns an explicit
outcome (`allow`, `reject`, `clarify`, `review`) and is appended to an audit log.

The tests prove the post's claims:

- each failure class gets a named outcome, and no non-`allow` decision commits a payment;
- an unknown report asks for clarification instead of guessing;
- a permission revoked after the proposal passed is still caught at commit;
- a commit that does not match the approved amount is routed to review;
- a retry with the same idempotency key pays once;
- every decision is audited.

Out of scope: real authentication, a real policy engine, a model call,
durable state, and payment APIs. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch10.00-guardrails-and-ontology-based-validation/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
