# Cost per success and the context admission boundary

Companion code for the post "Price the Answer, Not the Prompt"
(module `ch14.01-token-and-context-economics`).

## Teaching goal and scope

- `CostPerSuccess` divides the cost of every attempt, failures and human review
  included, by the number of successful outcomes. The test shows a lean policy
  that is cheaper per call and more expensive per success, and the same lean
  policy winning once it stops failing.
- `Admit` treats the context window as an admission boundary: it reserves output
  space, admits required items or returns `ErrRequiredDoesNotFit`, then admits
  optional items and reports what it dropped. Nothing is truncated silently.

Rates, token counts, and outcomes are invented. Real prices belong in versioned
configuration; real token counts come from the deployed model's tokenizer. This
example does not call a model, count tokens, or compact content.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch14.01-token-and-context-economics/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
