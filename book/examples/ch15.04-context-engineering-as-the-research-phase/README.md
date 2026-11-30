# A reversible decision gate before model modification

## Teaching goal and scope

`Decide` reads an evidence packet (one record per controlled experiment: what changed, what it was expected to move, the held-out failure rate before and after, what remains uncertain) and returns the next step. It refuses a model conclusion until the evaluator is verified and every required boundary (lexicon, semantics, pragmatics, orchestration) has been tested. If any experiment moves the failure, the cause stays in the system. `Placement` keeps changing, governed facts (prices, permissions, customer records, policy versions) out of training data.

No model, training framework, or real evaluation runs here. All data and failure rates are invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch15.04-context-engineering-as-the-research-phase/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
