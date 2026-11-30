# Pipes, files, and explicit interfaces: pass envelopes, not prose

## Teaching goal and scope

A refund policy (`refund-v3`) was superseded yesterday. Two pipelines receive
the same retrieved item:

- `ProsePipeline` flattens the item to a sentence before the next stage. The
  expiry, upstream status, and authorization decision are gone, so the model
  is called and answers from the stale policy.
- `EnvelopePipeline` passes a typed `context-item/v2` envelope and runs
  `Validate` at the boundary. It rejects the item with `ErrExpired` and never
  calls the model.

The tests also cover the other boundary rejections: an old schema version, a
`partial` upstream status, a missing authorization decision, a decision made
for a different purpose, and expiry exactly at `now`.

This is a teaching model, not a pipeline framework. There is no real policy
service, authorization engine, deadline propagation, or LLM; the `Model` type
only counts calls. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch12.02-pipes-files-explicit-interfaces/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
