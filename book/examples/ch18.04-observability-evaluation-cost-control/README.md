# One feedback loop, with or without an agent

## Teaching goal and scope

Four invented runs report `succeeded`. Two use an agent loop; an invoice extractor and a nightly digest do not. The same `diagnose` function compares each run's manifest with trusted records and lists every boundary that failed, forbidden actions first. It looks up the source version in force when the run started, so last week's run is not blamed for reading what was then the current policy. A run nobody labeled is reported as "can't tell", not as a wrong subject.

The second half takes the stale-policy failure and compares versions on the same eight cases. Reading more results exposes a missing permission filter that today's version also lacks. With the filter in place, reading more passes the most cases but still reads the old policy, the failure being fixed, so it is rejected. Dropping replaced documents reads nothing old or forbidden and moves on to a canary.

The cases were written to show that tradeoff; the counts and costs are not evidence about real systems. The reader is a deterministic stand-in that always prefers a current document when it has one, and costs are a made-up price per search and per document. Labels for restricted and old documents are given. There is no telemetry backend, real canary, repeated trial, or uncertainty estimate here.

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

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch18.04-observability-evaluation-cost-control/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
