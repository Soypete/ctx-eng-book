# Route extraction per field, validate through one contract

## Teaching goal and scope

An invented incident ticket has three fields with different shapes. The ticket ID and the
opened date have stable formats, so deterministic parsers (rules) extract them and the
model is never called for them. The root cause is open-ended language, so a fake
language-model extractor proposes it. Every candidate, from every method, passes through
the same versioned `Contract.Validate`:

- unknown field or missing method version → reject (no replay, no contract)
- extractor abstained → review
- span not found verbatim in the source → reject (quarantine with reason)
- value fails the field check → reject
- consequential field proposed by a model → review
- otherwise → accept

The tests prove that rule-routed fields never call the model, that a supported model
cause goes to review while an invented one is rejected for missing source support, that
the contract rejects a rule candidate with an unsupported span too, and that a missing
date abstains instead of guessing.

The "model" returns canned output; there is no network call, trained classifier, or
OpenIE system here. A trained tagger or OpenIE generator would plug into the same
`Extractor` type and the same contract. Exact-substring span checks are a stand-in for
real source-entailment review, which is the subject of the next post.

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

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch08.08-knowledge-extraction-methods/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
