# Search results are candidates, not evidence

## Teaching goal and scope

Three invented search results compete to support one claim about a home office
deduction. The top-ranked result has the most confident snippet, but its page is a
forum thread that never states the rule and contains an instruction aimed at
automated readers. `Gather` fetches every candidate, keeps only passages that
support the claim, and attaches provenance: query, rank, URL, retrieval time,
source class (primary or secondary), publication date, and a wiki revision ID when
there is one. Everything else becomes a typed exclusion (`unavailable`,
`bad_content_type`, `unsupported`).

The tests prove four properties:

- a top-ranked snippet does not become evidence when its page does not support the claim;
- an instruction embedded in a page is never selected, and public text stays labeled as quoted evidence;
- surviving evidence keeps its query, retrieval time, source class, and revision or publication date;
- an unavailable page or unusable content type is recorded as a typed failure, and snippets alone yield "no evidence."

`Supports` is a phrase-match stand-in for a real entailment check, so the example
can isolate the pipeline shape. It does not detect paraphrase, negation, or
disagreement between sources. There is no network access, HTML extraction, or
model call. All URLs, pages, and claims are invented; this is not tax advice.

## Run and validate

From this directory:

```sh
go run .
go test .
go vet .
gofmt -l .
```

Go standard library only; the folder has its own `go.mod` with no dependencies.

[Companion draft](https://github.com/Soypete/ctx-eng-book/blob/main/book/substack/ch07.05-public-data-sources-wikipedia-web/draft.md).
Links target the eventual repository location; this preparation does not commit or
publish artifacts.
