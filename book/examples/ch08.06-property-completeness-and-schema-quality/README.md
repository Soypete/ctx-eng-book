# Task-specific property completeness

## Teaching goal and scope

One invented employee record is scored two ways. A fill rate over every property the
ontology permits comes out at 38%. Task-specific completeness for an access review
comes out at 3/4 and ready, because the missing end date is an accepted `unknown`
(the person is still employed), the middle name is not applicable, and salary is
withheld from the reviewer rather than missing from the data.

The scorer keeps seven property states apart (present, absent, unknown, not
applicable, withheld, stale, invalid), reports a numerator, denominator, and schema
version instead of a bare percentage, and separates access decisions (`Withheld`) from
data defects (`Defects`).

Out of scope: a graph store, real validation rules, freshness policies, and
authorization. States are given as input; a real system would derive them from
source records, validators, and the caller's permissions.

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

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch08.06-property-completeness-and-schema-quality/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
