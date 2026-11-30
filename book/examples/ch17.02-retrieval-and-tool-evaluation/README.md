# Staged retrieval and operation evaluation

## Teaching goal and scope

A toy support assistant answers "can order 1042 be refunded?" and proposes an `issue_refund` operation. The evaluator scores each boundary separately — candidate retrieval, final context admission, model interpretation, operation selection, arguments, authorization, idempotency, and postcondition — and reports the first stage that failed for each case.

The fixtures are built so that adding a vector route raises candidate recall from 0.75 to 1.00 while admission recall (0.75) and end-to-end outcome (0.50) do not move: one case is fixed at candidate retrieval and another breaks at final admission, because a refunds blog post outranks the current policy inside a two-passage budget. An oracle-evidence ablation scores 1.00, which locates the failures in retrieval and admission rather than in the reader.

The "model" is a deterministic stand-in that answers correctly only when all required evidence was admitted. The order provider is fake and in memory, with one injected failure (it acknowledges a refund without changing state). No model, network, or real payment system is called. Real relevance judgments, stochastic repeats, and guarded production measurement are outside this example.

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

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch17.02-retrieval-and-tool-evaluation/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
