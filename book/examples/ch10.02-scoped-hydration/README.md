# Scoped hydration: authorize before you rank

## Teaching goal and scope

An in-memory search index holds invented support documents for two tenants. The example shows three things:

- **Post-filtering loses permitted context.** Ranking across every tenant and then dropping unauthorized results lets another tenant's documents take all the top-k slots. The permitted Acme document never surfaces, and the slot looks empty.
- **Adapters declare what they can enforce.** `Hydrate` refuses a store whose capability contract says it cannot apply tenant scope during candidate generation, and records the slot as `unsupported`.
- **Outcomes stay distinct.** A wrong purpose yields `denied`, a query with no permitted match yields `empty`, and a cache key carries tenant, user, purpose, store, query, and policy version.

Identity comes from a `Principal` the application builds from its session. Real authentication, row-level security, graph traversal, revocation propagation, and timing side channels are outside this example.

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

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch10.02-scoped-hydration/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
