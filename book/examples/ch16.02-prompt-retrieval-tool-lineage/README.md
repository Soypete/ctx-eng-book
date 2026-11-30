# Lineage for retrieval admission and tool effects

## Teaching goal and scope

Two small lineage records, standard library only:

- `Admit` keeps retrieval candidates separate from final admission and records an outcome for every candidate: `admitted`, `found_unauthorized`, `stale`, `ranked_below_cutoff`, or `removed_by_budget`. `Explain` returns `not_found` for anything retrieval never returned. The admission policy version is recorded with the result.
- `Classify` follows every attempt that shares an idempotency key and reports `proposed`, `denied`, `dispatched`, `ambiguous`, `failed`, or `succeeded`. Only a provider receipt counts as success. `ByKey` groups attempts from different workers so lineage follows the operation, not the process.

The tests prove that each missing document gets a distinct reason, that a model proposal alone is never classified as an effect, and that a retry on a second worker resolves an outcome the first worker could only call ambiguous.

Out of scope: real retrieval, real providers, compensation, durable storage, access control on the lineage records themselves, and replay isolation. Records hold references and versions, not document text. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch16.02-prompt-retrieval-tool-lineage/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
