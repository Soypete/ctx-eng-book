# Making another model call earn its cost

## Teaching goal and scope

Three small pieces from the post, with no model and no network:

- `ExpectedRunCost` prices a whole workflow: each step's cost times its expected
  executions, plus expected recovery and human review. A second "verify" call can lower
  the per-run cost when it cuts recovery; extra iterations that do not reduce failure
  only add cost.
- `RunBounded` is a loop that pays for another attempt only when the last observation
  names a new, specific defect. A repeated compiler error or a vague "it failed" stops
  the loop as `no_progress` instead of spending the rest of the budget.
- `Merge` is a parent's reconciliation rule for delegated workers. Findings must carry
  provenance; a sourced disagreement is surfaced as a conflict rather than settled by
  majority vote.

All costs and findings are invented, in arbitrary units. Real budgets come from your
traces. Tree budgets (depth, fan-out, tools, time), authority attenuation, and memory
load testing are discussed in the post but not modeled here.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch14.03-one-shot-execution-loops-and-subagents/post.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
