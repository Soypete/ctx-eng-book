# Query plan before ranking

Companion code for the Substack post on ranking, reranking, and query planning.

## Teaching goal and scope

Two retrievers (lexical and dense) both rank an obsolete refund policy first,
because it matches the question's words best. A query plan declares the
required slot (`refund_policy`), the eligible sources, and the rule that only
the owning source may fill a required slot. Eligibility runs before fusion, so
the superseded policy and the wiki note never compete. The plan then:

- fuses lists with reciprocal rank fusion (positions, not raw scores) and keeps
  each candidate's per-retriever ranks as lineage;
- reranks the fused shortlist, or falls back to the fused order and records
  that the reranker was down;
- selects within a small budget and returns `insufficient` with no context
  when a required slot is empty, instead of the best remaining match.

The reranker is a word-overlap stand-in, not a model. The corpus is invented.
Freshness is modeled as a `SupersededBy` field; real systems need effective
dates, authority metadata, deduplication of near-duplicate chunks, and
deadlines, which are outside this example.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch09.04-ranking-reranking-and-query-planning/draft.md).
