# Path coverage for one competency question

## Teaching goal and scope

The competency question is "what homework is due for this student?" It needs the path
`Student -enrolled_in-> CourseOffering -has_assignment-> Assignment -due_at-> Timestamp`.

`PathCoverage` takes authoritative enrollment records, a populated graph, and a scope
(tenant and cutoff). The denominator is the set of distinct students with an active
enrollment in that scope. For each one it walks the path, counts only edges to offerings
the source backs, and records the first hop that is missing. `Report.Ratio` refuses to
return a percentage when there is no denominator.

The sample graph has a node for every eligible student and still answers the question
for one of four: the derived `enrolled_in` relationship was only partly built, one edge
points at an offering the source never enrolled the student in, and one assignment has
no due date.

The tests check that out-of-tenant and out-of-term records leave the denominator, that
a stale edge does not count as coverage, that gaps name the missing hop, and that an
empty scope yields no ratio.

Out of scope: real graph stores, identity resolution, refresh lag, deletion propagation,
rebuild equivalence, and runtime hydration. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch08.05-instance-coverage-and-ontology-population/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
