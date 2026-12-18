# Diagnosing a model problem with controlled ablations

## Teaching goal and scope

A reproduced failure is run through one-variable interventions in a fixed order:
system boundaries first (here, retrieval and assembly via "supply the authoritative
passage directly"), then a model comparison under identical context. Each run is one
line of a run manifest: the boundary tested, what changed, and the resulting pass rate.

The tests prove three things the post claims:

- A buried passage can make a larger model look like the fix. The diagnosis still
  blames retrieval, because that boundary was tested first and fixed the failure alone.
- When oracle context does not help and only a model swap does, the residual failure
  is a *candidate* model problem — a signal, not a proof.
- When nothing passes, the evaluator or task definition is suspected before training.

The models, documents, and questions are invented fakes. Nothing calls a real model.
Other interventions from the post (typed schema and validator, known-good tool fixture,
deterministic workflow, oracle demonstration) plug in as more `Intervention` values.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch15.01-diagnosing-model-problems/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
