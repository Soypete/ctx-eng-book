# A result list versus an evidence manifest

## Teaching goal and scope

A toy support assistant asks whether a customer can send back the kettle on order `A-1042`. The same three routes (a lookup, a search by words, a search by meaning) feed two services:

- `searchList` merges the results by rank and returns the top three.
- `retrieve` follows a plan and returns one manifest entry per slot: the outcome, the document and its version, the route that found it, how every planned route ended, how current the index was, and what the caller may do.

Two situations produce the same list: no safety notice is on file, and a notice exists but the search by meaning timed out. The manifests differ (`not_found`, proceed; `timeout`, defer). The policy slot is filled both times, but during the outage its entry still shows the dead route and the decision drops to degrade. A slot marked `EveryRoute` defers even when one route filled it.

A hit fills a slot only if its kind, source, and product match and its score clears the route's cutoff (`fits`). The cutoffs are invented.

The tests also check that a slot the caller may not read is refused before its route runs, that stale evidence, weak matches, and the wrong product, source, or kind don't fill a slot, and that `not_found` requires every planned route to finish.

Left out: a real index or model, per-document permissions, conflicting sources, retries, deadlines (the timeout is injected), token budgets, acting on the age of the index, and scoring results against relevance labels. All data is invented. Nothing here measures search quality.

## Run and validate

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only.
