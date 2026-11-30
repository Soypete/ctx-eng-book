# A supply edge versus a supply agreement

## Teaching goal and scope

A flat `vendor supplies product` edge answers "is there a relationship?" A
supply-agreement record gives that assertion its own identity and keeps the
region, effective dates, and source contract the ordering decision needs. The
example shows three things:

- the flat edge says yes to an order the agreement does not cover (wrong region,
  expired term);
- a display name such as "Acme" that matches two vendor IDs is rejected rather
  than guessed;
- a closed-world `Validate` check keeps a record missing a decision-relevant
  field (here, its source) from ever authorizing an order.

It does not use RDF, OWL, or a graph database, and it does not call a model.
The point is the shape of the assertion, not the storage technology. All data
is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch08.01-schemas-taxonomies-and-ontologies/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
