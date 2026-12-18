# Cost per accepted assertion, under constraints

## Teaching goal and scope

Four invented extraction configurations are scored on one evaluation set. Each
records cost for every ledger stage (ingest, extract, resolve, validate, store,
serve, maintain), the number of accepted assertions, and recall on two required
slices (`dates`, `relations`).

The tests prove three claims from the post:

- the configuration with the cheapest extract stage has the *highest* lifecycle
  cost per accepted assertion once resolution, review, and rebuilds count;
- the configuration with the lowest cost per accepted assertion is still
  rejected when it misses a required slice, and every rejection carries a reason;
- when no configuration meets every constraint, `Decide` reports the Pareto
  frontier instead of a blended winner.

A fourth test checks that the extraction cache key changes when the source,
extractor, schema, or policy version changes.

All configurations, costs, and recall values are invented. No model is called.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch14.08-cost-aware-extraction-pipeline-design/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
