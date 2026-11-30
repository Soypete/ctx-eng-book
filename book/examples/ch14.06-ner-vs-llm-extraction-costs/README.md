# Cost per accepted assertion, not per call

## Teaching goal and scope

A small decision model, not an extractor. `cost.go` prices an extraction method over a
horizon (development, annotation, inference, review, error recovery, and change) and
divides by the assertions that were actually accepted. `Rank` refuses to compare
candidates evaluated against different assertion contracts.

The tests show four things:

- the candidate with the cheapest call is not the cheapest per accepted assertion;
- the winner flips between a short, changing pilot and a stable, high-volume horizon,
  so there is no universal break-even;
- a span-only NER tagger cannot be ranked against a relation extractor;
- a candidate that accepts nothing is ranked last (its unit cost is undefined), never as free.

Every number is invented. Replace them with measurements from your own versioned
evaluation set. No model, NER library, or network call is used.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion post](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch14.06-ner-vs-llm-extraction-costs/post.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
