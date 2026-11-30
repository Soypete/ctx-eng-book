# Freshness, authority, and partial failure before the prompt

## Teaching goal and scope

A small context assembler reads each planned input under one shared deadline,
retries only transient failures, picks the value from the source the plan names
as authority, checks the value's effective time against the task's freshness
policy, and returns a manifest plus a `proceed` / `degrade` / `stop` decision.

The tests prove the post's claims:

- an outdated profile cache after a plan upgrade loses to billing, and the losing
  reading stays in the manifest as evidence;
- a value retrieved just now but effective two days ago is `stale`;
- when the required authority times out, the cache does not stand in for it;
- an optional source failing degrades instead of stopping;
- `denied` and `invalid` are never retried;
- retries share one deadline;
- two incompatible human reports become a `conflict`, and neither is promoted.

No model is called. Sources are in-memory fakes, and inputs are read in sequence
for clarity. Real snapshots, version tokens, conditional writes, circuit
breakers, and jitter are outside this example. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch07.03-freshness-consistency-and-partial-failure/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
