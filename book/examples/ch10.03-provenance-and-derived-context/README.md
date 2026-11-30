# Derived context that keeps its parents' restrictions

## Teaching goal and scope

Every context item records its parents and the transform version that produced
it. A derived item (a summary, an extracted fact) inherits the strictest
restrictions of its parents: same tenant, only the purposes every parent allows,
the shortest retention. Deleting a source walks the lineage index and tombstones
every descendant, including a fact extracted from a summary. An audit view
returns lineage metadata without content.

Storage is in memory. Real authorization decisions, durable lineage stores,
index purges, hashing of protected evidence, and replay are outside this example.
Lineage here is bookkeeping, not proof that a summary is correct.

All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only (Go 1.22+ for the built-in `min`); the folder has its
own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch10.03-provenance-and-derived-context/draft.md).
Links target the eventual repository location; this preparation does not commit
or publish artifacts.
