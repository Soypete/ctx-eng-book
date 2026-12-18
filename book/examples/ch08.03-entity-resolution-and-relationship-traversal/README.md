# Reversible identity, scoped traversal

## Teaching goal and scope

Two small pieces of a graph-context pipeline:

- `resolve.go` routes resolution candidates by evidence tier. Only a verified cross-system link is accepted automatically; a shared email, a similar name, or shared neighbors can only send a candidate to review. Accepted links are `Assertion` records with method, evidence, and policy version, so `Revoke` undoes a bad link without rewriting any source record.
- `traverse.go` walks a typed graph under a `Plan`: the tenant scope, the relationship types the task may follow, a depth limit, and a node budget. Authorization is checked before a node is expanded, cycles are skipped, and every edge the walk declines is returned as an `Exclusion` with a reason.

`main.go` builds an invented support scenario: CRM and billing records linked by a verified link, a support requester who shares an inbox and is held for review, an order graph with a replacement cycle, an embedding-similarity edge, and a partner tenant's carrier one hop from a shipment.

The tests prove that weak signals never accept a merge, that a reviewed record and its ticket stay out of context, that a revoked link keeps its audit history, that a cross-tenant neighbor is never returned, and that cycles, depth, and node budgets terminate the walk.

Everything is in memory. Real candidate generation, human review queues, source-data fetches, and per-edge authorization policies are outside this example. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion post](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch08.03-entity-resolution-and-relationship-traversal/post.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
