# Necessary access: allowed is not the same as needed

## Teaching goal and scope

A support role may read every field of 50 invented orders, but the task plan
(`refund-check/v3`) needs the totals of three of them. The example scores three
retrievals with *necessary-access precision* (authorized and task-necessary
included items / included items) and with required-item coverage, and reports
unauthorized inclusion as a separate list so it cannot be averaged away.

- `select-star`: authorized and complete, precision 0.015 (3 of 200 items).
- `plan-bounded`: the policy gate, then a projection from the task plan: precision 1, coverage 1.
- `starved`: precision 1, coverage 0.33. Minimization alone is not success.

The tests also show that the policy gate drops an item the task plan wants but
the policy forbids, and that the item is reported as unauthorized rather than
counted as necessary.

"Necessary-access precision" is the book's proposed term, not an established
standard. The denominator for "necessary" comes from a reviewed task fixture;
it is not generally knowable for open-ended work. There is no real policy
engine, database, or model here. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch11.05-authorization-coverage-and-necessary-access/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
