# Context policies on a constrained frontier

## Teaching goal and scope

Four invented context policies are measured on the same (imaginary) evaluation set: success rate, authorization violations, p95 latency, cost per run, input tokens, and human review minutes. The program shows that:

- a single weighted "efficiency" score picks `trimmed-prompt`, which breaks the authorization constraint;
- gating on hard constraints first, then removing dominated policies, leaves a frontier of `cached-summary` and `scoped-retrieval`, and `full-context` drops out because `scoped-retrieval` beats it on every dimension;
- raising the success floor from 0.90 to 0.93 changes the decision to `scoped-retrieval` from the same stored measurements, without rerunning anything.

There is no model, retriever, or real evaluation harness here. Confidence intervals and repeated runs are left out to keep the comparison readable. A real comparison should have them, because model outputs vary between runs. All numbers are invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch14.05-context-efficiency-metrics/draft.md). Links point to where the files will live in the repository. This prep step does not commit or publish anything.
