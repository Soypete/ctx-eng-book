# Routing extraction by assertion type

## Teaching goal and scope

One invented contract document holds five assertion types. `Choose` routes each type to
the least expensive method whose evaluated quality meets its contract: a parser for a
structured field, rules for a stable pattern, a trained model for a repeated labeling
task, an LLM for ambiguous language, and human review when the consequence exceeds what
automation was evaluated for. Every automated route then goes through the same
`Validate` checks (non-empty value, allowed label, verbatim source span, recorded route
and versions) before promotion. `Reconcile` shows that disagreement between two methods
escalates instead of being averaged, and that agreement does not skip validation.

The parser, rules, model, and LLM extractors are fakes (`fakeExtract`). Nothing calls a
model or a network service. Real evaluation, review queues, ontology checks, temporal
rules, and entity resolution are outside this example.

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

Expected output: four automated routes, one review route, and the LLM's paraphrased
span escalated by shared validation.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch14.07-extraction-method-selection/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
