# Extracted records are proposals

## Teaching goal and scope

`Validate` takes one proposed extraction record and decides whether it may be promoted into durable state or must be quarantined. It checks four things the companion post argues a bare triple loses:

- the source document is retained and the evidence text sits at the recorded span (otherwise the record was generated, not extracted);
- an `asserted` record does not come from hedged evidence ("may", "said", "after", ...);
- an attributed claim stays that person's statement instead of becoming a fact;
- both entities are resolved to an identity, not just detected as mentions.

The tests show a bare `Acme — acquires → Beta` triple quarantined, the richer record kept as Dana's conditional claim, invented evidence rejected, a customer's delivery claim kept out of promotion, and only a plain, sourced, resolved assertion promoted.

The hedge list is a deliberately crude stand-in for a modality classifier, and exact-span matching proves the passage exists, not that it entails the record. There is no entity resolver, review queue, index, or model call. All documents, names, and records are invented.

## Run and validate

From this directory:

```sh
go run main.go
GO111MODULE=off go test ./...
GO111MODULE=off go vet ./...
gofmt -l *.go
```

Go standard library only. `GO111MODULE=off` runs this isolated example without a go.mod file.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch07.06-information-extraction-pipelines/draft.md). Links target the eventual repository location; this preparation does not commit or publish artifacts.
