# Inference is not validation

## Teaching goal and scope

A toy triple graph in Go that keeps three jobs apart:

- `Entail` applies RDFS-style `domain` and `range` rules. It only adds `rdf:type`
  statements and never rejects anything (the open-world assumption).
- `Validate` applies a SHACL-like shape at an ingestion boundary and returns a
  report of violations (a closed-world check).
- `VendorsInCategory` is a bounded, ordered graph-pattern query, the shape of a
  SPARQL `SELECT ... ORDER BY ... LIMIT`.

The ingestion proposal in `main.go` points `ex:vendor-42` at `ex:prodcut-17`, a
typo. Validating the asserted graph rejects it. Validating after `rdfs:range`
entailment accepts it, because the reasoner has already concluded that the typo
is a Product. Which graph you validate is part of what "valid" means.

This is not an RDF library: no IRI parsing, no Turtle, no OWL, no SPARQL engine.
For real work use a standards implementation (for example `rdflib` and `pySHACL`
in Python) and test the same cases against it. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

Standards: [RDF 1.1 Concepts](https://www.w3.org/TR/rdf11-concepts/),
[RDF Schema 1.1](https://www.w3.org/TR/rdf-schema/),
[SHACL](https://www.w3.org/TR/shacl/),
[SPARQL 1.1 Query](https://www.w3.org/TR/sparql11-query/).

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch08.02-rdf-owl-and-sparql/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
