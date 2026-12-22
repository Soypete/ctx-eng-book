# Regression scenarios that check effects, not wording

## Teaching goal and scope

Three versions of a toy support assistant handle the same refund request. Each run is scored two ways: does the reply equal a saved reply, and did the scenario's invariants hold?

- `v1` makes a new idempotency key for every attempt. After a timeout it refunds twice and says exactly the saved sentence.
- `v2` reuses the key across retries. It passes the recorded incident and fails two nearby mutations: the queue delivers the message twice, or the customer asks again in a second message.
- `v3` uses a key that names the refund (`refund-1042`) and words its reply differently. It fails every text comparison on refunded orders and breaks no invariant.

`scenarios.json` holds the cases. One comes from a requirement, one from an (invented) incident, and four are mutations of that incident.

The model is scripted. `v1` and `v2` say the same sentence on every run; `v3` alternates between two others. The four repeats don't estimate any failure rate.

The `v3` key allows one refund per order. A shop with partial refunds needs a key that says which refund it is, or the second legitimate one is dropped. The provider is an in-memory fake. Trace storage, semantic grading, and slice thresholds are outside this example. `trace_ref` is a placeholder for a pointer to a protected trace.

All data is invented.

## Run and validate

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.
