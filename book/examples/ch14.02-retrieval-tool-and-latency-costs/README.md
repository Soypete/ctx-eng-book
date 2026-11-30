# Deadline-aware context assembly

## Teaching goal and scope

One request assembles context from several sources under an end-to-end deadline. Each
source has its own deadline (nested inside the request's) and an outcome policy:

- **Required** sources fail the request closed when they miss their deadline.
- **Optional** sources are omitted, and the omission and its reason are recorded so the
  answer can say what it did not consider.
- **Deferrable** work never runs on the critical path; the example only lists it. A real
  system would hand it to a queue after the response.

Independent sources run concurrently, so wall time follows the slowest branch rather than
the sum. The request carries caller, tenant, and policy version into the retrieval
boundary, and the cache key includes them. The example also shows that a mean latency can
look healthy while p99 misses the deadline, and that one risky tool call can outweigh ten
cheap reads once retry, recovery, and side-effect loss are priced in.

Sources are fakes that sleep. All data, latencies, and costs are invented. Authorization
logic itself, real caches, and async workers are outside this example.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch14.02-retrieval-tool-and-latency-costs/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
