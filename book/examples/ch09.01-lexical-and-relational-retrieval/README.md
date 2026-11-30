# ch09.01 — Search ranks, lookups answer

Companion code for the Substack post "Don't Search for What You Can Look Up"
and the book module `ch09.01 Lexical and Relational Retrieval`.

Retrieval proposes candidates; it does not decide what is true. This example
puts a small BM25 index (lexical candidate generation) next to a tenant-scoped,
versioned entitlement lookup (authoritative relational state), and routes each
information need before either one runs.

- `retrieval.go` — `Classify` (route the need first), `Index` (analyzer + BM25),
  `ExactCode` (raw keyword field), `Store.TierAsOf` (scoped, as-of lookup that
  mirrors the SQL in the post)
- `main.go` — invented notes, tickets, and entitlement rows
- `retrieval_test.go` — proves the post's claims:
  - the top BM25 hit for "what plan tier is acme on?" is a stale note that says
    Enterprise, while the system of record says Pro (version 2);
  - the top BM25 hit for `ERR-4012` is a chat log that never contains the raw
    string, because the analyzer split it into `err` and `4012`; the keyword
    field returns only the runbook;
  - the same account name in another tenant returns that tenant's row, and an
    unknown tenant returns `ErrNotFound`, not someone else's data;
  - an as-of date returns the version that governed at that time.

No model or database is called. All data is invented.

```sh
go test ./...
go run .
```

Expected output:

```
route: relational lookup
search top hit: note-17 (BM25 2.26)
lookup: tier=Pro version=2 effective=2026-10-01
BM25 top for ERR-4012: chat-88
exact code ERR-4012:   [runbook-4012]
```
