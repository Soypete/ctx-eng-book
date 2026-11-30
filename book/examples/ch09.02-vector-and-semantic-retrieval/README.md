# Dense retrieval as candidate generation

## Teaching goal and scope

A tiny in-memory vector index shows that the nearest chunk is a candidate, not an answer:

- **Similarity only** ranks a superseded product version and another tenant's runbook above the chunk the user is allowed to rely on.
- **Scoped search** applies tenant and version metadata *before* ranking.
- **Hydration** resolves each candidate against the canonical document store and drops chunks whose source was deleted after indexing.
- **Versioned contract**: a query embedded with a different model than the index is rejected rather than silently compared.

The vectors are hand-written three-dimensional stand-ins for an embedding model so the example runs offline and deterministically. Vectors are L2-normalized, so a dot product is cosine similarity (`TestNormalizedDotIsCosine`). There is no approximate nearest-neighbor index, embedding API, authorization service, or prompt assembly here.

All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch09.02-vector-and-semantic-retrieval/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
