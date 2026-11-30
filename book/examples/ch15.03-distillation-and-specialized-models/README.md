# Promote the cheapest candidate that passes the same contract

## Teaching goal and scope

Four candidates for one ticket-routing task are measured as complete workflows on the
same held-out slices: the teacher workflow (large model plus prompt, retrieval, and
validation), a distilled student, a small local model, and a narrow routing classifier.
`Evaluate` checks each against one production contract (a per-slice success floor and a
p95 latency budget). `Choose` promotes the passing candidate with the lowest cost per
success, and keeps the teacher workflow when nothing passes.

The tests show that:

- the distilled student beats the teacher on the pooled rate and still fails, because one
  slice is below the floor;
- a slice that was never evaluated fails as unsupported instead of passing silently;
- the cheapest passing candidate (here, the classifier) is promoted;
- the teacher is promoted when it is the only candidate that passes, and the fallback is
  kept when nothing passes.

No model is trained or called. Shadow and canary rollout, drift monitoring, and release
records are outside this example. All data, costs, and latencies are invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch15.03-distillation-and-specialized-models/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
