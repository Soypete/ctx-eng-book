# Score retrieval and assembly as separate boundaries

## Teaching goal and scope

One invented refund-policy task, two judged relevant clauses, and five ranked
candidates (one a duplicate). The program scores precision and recall twice:
on what the retriever returned and on what the context assembler included
under a token budget. The retriever finds both required clauses; deduplication
and truncation drop the exception clause, so only the included-evidence score
shows the failure.

`Score` keeps the numerator and denominator. `Recall` refuses to report a
number when there is no judged relevant set, because recall without a bounded
denominator is not measurable.

Not covered: graded relevance, nDCG/MRR, reviewer agreement, model answers, or
claim-to-source support. All data is invented; no model or index is called.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch09.05-context-precision-and-context-recall/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
