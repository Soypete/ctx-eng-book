# A model cascade you can observe

## Teaching goal and scope

A host-owned router sends an invoice-extraction task to a cheap local model first and escalates to a larger API model only when a typed acceptance test fails. It demonstrates four properties:

- **Eligibility before routing.** A task carrying protected context never reaches an endpoint that is not approved for it; with no eligible route, the router fails closed and calls nothing.
- **Acceptance, not self-confidence.** The local model's wrong answers arrive with high self-reported confidence; only the host's acceptance check decides.
- **Escalation with the original evidence.** The second route receives the original task, and the record keeps the first route's failure.
- **Cost per success depends on the mix.** The same cascade beats the API-only baseline on a mostly English batch and loses to it once the batch shifts toward the rare-language slice the local model fails on.

The models are fake functions and every cost is invented (abstract units standing for lifecycle cost per call, not a price). Nothing here calls a real model, measures quality, or models latency, cold starts, or hardware.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch14.04-local-models-and-model-routing/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
