# A reversible knowledge-graph pilot

## Teaching goal and scope

The program scores two answers to the same competency question ("which services are affected if this one changes?") on a fixed eval set:

- the **existing interface**: a two-hop join against the authoritative dependency table;
- the **graph pilot**: the smallest projection (a reverse adjacency list) copied from that table and traversed to any depth.

It then deletes one dependency in the source, shows that the unrebuilt projection keeps returning plausible paths the source no longer supports, rebuilds it, and applies an adoption rule: adopt only if the pilot beats the baseline by a margin fixed in advance *and* a rebuild restores fresh, exact answers.

The tests cover both outcomes: on variable-depth questions the graph wins; on shallow questions the baseline ties and the decision is to keep it.

Out of scope: a graph database, authorization on nodes and paths, entity resolution, temporal modeling, and operator-effort measurement. Those belong in a real pilot's ledger. All services and dependencies are invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch08.04-knowledge-graph-tradeoffs/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
