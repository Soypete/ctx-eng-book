# Replacement is a contract test, not a matching interface

## Teaching goal and scope

Three retrievers satisfy the same Go `Retriever` interface. One contract test runs
against all three and checks what the interface cannot: scores normalized to
[0,1] and sorted, provenance on every candidate, results limited to the request's
allowed sources, and a deadline miss reported as `ErrDeadline` rather than as an
empty, successful result.

- `lexical` passes.
- `vector-drop-in` wraps a toy embedding index the quick way and fails four checks,
  including the one the post opens with: it turns a timeout into "found nothing".
- `vector-contract` wraps the same index behind an adapter and passes.

The "embeddings" are bag-of-words vectors and latency is simulated with a budget
comparison, so the run is deterministic. Shadow traffic, recorded fixtures from
production, downstream task scoring, and rollback are outside this example. All
documents and sources are invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch12.01-small-composable-systems/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
