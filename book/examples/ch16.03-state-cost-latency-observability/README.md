# Metrics find the slice; traces explain the case

## Teaching goal and scope

Aggregates invented workflow runs into cohorts labeled only by task class and
model-input version. It shows three things:

- **Cost per run can fall while cost per success rises.** The v2 refund cohort
  is cheaper per attempt because it fails fast, and more expensive per
  outcome that worked.
- **A tail regression can hide inside one slice.** v2's overall mean latency
  improves while refund p95 jumps.
- **Labels stay low-cardinality; run IDs travel as exemplars.** Two hundred
  runs collapse to four series. Each cohort keeps at most two run IDs, chosen
  from its slowest unsuccessful runs, to link the number back to a trace.

All data is invented. There is no metrics backend, tracing SDK, sampling,
alerting, or controlled rollout here; the point is which numbers to compute and
which identifiers belong where. Telemetry like this forms a hypothesis; it does
not prove that v2 caused the regression.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch16.03-state-cost-latency-observability/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
