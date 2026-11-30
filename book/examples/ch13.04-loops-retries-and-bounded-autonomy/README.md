# Bounded agent loop

## Teaching goal and scope

A loop runner where the model (here a scripted function) proposes each step and
software owns everything that decides whether the loop continues: classified
outcomes, required-outcome progress, a no-progress window, a transient-retry
limit with jittered backoff, a step limit, and a spending budget.

The tests prove the post's claims:

- a repeated invalid proposal stops on **no progress** long before the step limit;
- a model's "I'm done" claim never completes a run; only filled required slots do;
- filling a slot the task does not require is not progress;
- denied, ambiguous, and known-permanent outcomes end the run after one step instead of retrying;
- transient retries are bounded and their backoff stays under the cap;
- a productive loop still stops when its budget is spent.

Out of scope: real model calls, durable checkpoints, reconciliation itself,
circuit breakers, and global retry budgets across workers. The demo sleeps for
nothing; `Record.Backoff` is the delay a real worker would wait. All data is invented.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch13.04-loops-retries-and-bounded-autonomy/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
