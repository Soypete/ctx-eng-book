# ch09.03 Graph and Hybrid Retrieval — companion example

Companion code for the Substack post "Similar Is Not Connected" and the book module
`ch09.03-graph-and-hybrid-retrieval`.

It answers one invented question, "Which services depend on payments-db?", three ways:

- **Dense and lexical stand-ins** return documents that are *about* payments (a runbook,
  a postmortem, a FAQ). None of them is a dependency.
- **Typed graph traversal** (`Graph.Dependents`) walks `depends_on` edges backwards from
  `payments-db`, follows only the allowed relation types, stops at a depth limit, and
  checks authorization *during* traversal. Each result carries the path that produced it.
- **Reciprocal Rank Fusion** (`Fuse`) merges ranked lists by rank position
  (`1 / (k + rank)`), deduplicates by canonical ID, and records which retrievers found
  each candidate and at what rank.

`Plan` picks candidate generators from the evidence shape instead of running every
retriever on every request.

All data is invented. Nothing calls a model, a vector database, or a graph database.

## Run

```sh
go test -v .
go run .
```

Expected output of `go run .`:

```text
question: Which services depend on payments-db?
plan: [graph]

graph candidates (depends_on only, depth 2, authorized):
  payment-api  payment-api -depends_on-> payments-db
  refunds      refunds -depends_on-> payments-db
  checkout     checkout -depends_on-> payment-api -depends_on-> payments-db

mixed plan, fused with RRF (k=60):
  0.0325 postmortem-0412      [dense#2 lexical#1]
  0.0320 refunds              [graph#2 lexical#3]
  0.0164 payment-api          [graph#1]
  0.0164 runbook-payments     [dense#1]
  0.0161 payments-db-schema   [lexical#2]
  0.0159 billing-faq          [dense#3]
  0.0159 checkout             [graph#3]
```

Notice the second block. Fusing every retriever for a relationship question puts the
postmortem first (two lists agreed on it) and `checkout` last, tied with the billing FAQ.
RRF rewards agreement; it does not know what kind of evidence the question needs. That is
why the plan, not the fusion step, decides which generators run.

## What the tests prove

- Dense hits contain no dependents; graph traversal finds all three authorized ones, with
  paths.
- A `mentions` edge from an incident write-up is never followed as a dependency.
- The depth limit holds.
- A restricted node (`fraud-scorer`) never takes a rank position, and neither does a node
  reachable only through it (`invoice-mailer`). This example chooses the conservative
  behavior; a real system needs its authorization service to decide whether a visible
  node behind a hidden one may be shown.
- RRF scores match `1/(k+rank)`, duplicates merge into one candidate, and lineage (ranks
  per retriever, graph path) survives the merge.
- `Plan` does not fan out to every retriever.

## Limits

The constant `k = 60` is a common default, not a universal truth. The ranked lists are
fixtures. Edge provenance is recorded but not checked for validity or freshness here.
