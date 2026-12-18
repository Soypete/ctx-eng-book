# Ontology-guided extraction contract

## Teaching goal and scope

A small invented ontology (`org-v3`) is compiled into a task contract for meeting notes (`meeting-notes/v1`) that keeps three of its four relations. Hard-coded candidates stand in for model output on one invented note. `Contract.Decide` routes each candidate:

- **quarantine**: no source span, a span that is not in the document, or a relation used in the wrong direction (domain/range);
- **review**: a predicate outside the contract (including one the ontology has but this task does not), or a positive fact whose span reads as a negation;
- **accept**: valid shape with a source span. Accept is not truth: entity resolution and source-entailment review still apply downstream.

The negation check is a cheap keyword cue that routes to a person; it does not prove what the source asserted. Repeated out-of-model proposals never add a relation type; the tests check this.

No model, no graph database, no entity resolution, no persistence. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch08.07-ontology-guided-information-extraction/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
