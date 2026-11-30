# Data engineer review — Read Access Is Not Permission to Act

**Would I finish it?** yes. The opening refund is a data problem I recognize: a free-text ticket note treated as if it were the approval table.
**Would I share it?** yes. I'd send it to the platform and governance folks who get asked to "just give the agent read access to the warehouse."

## What lands
- "The note that says 'refund approved' is a string in a database; whether a refund is approved is a fact that lives in your approval system." That's the system-of-record argument, and it's the best line in the post.
- "Filter before you rank" is correct, and it says what row-level security already says: you filter at the source, not at the presentation layer.
- Using the resource version as part of the approved `Effect` is optimistic concurrency, which I already trust.

## Where I got lost or rolled my eyes
- "Authorization has to reduce the search space before relevance ranking begins." Agreed, but how? In a vector index, pre-filtering on ACL metadata can drop ANN recall or force a brute-force scan. Post-filtering is common because of that cost. Name the tradeoff and how to pay for it (partition per tenant, filtered HNSW, a lexical prefilter), or the advice reads as free.
- The post never asks where the read grant's ACLs come from in the index. Permissions change in the source system; the embedded copy picks that up on the next sync. A record that was revoked an hour ago may still be "inside the grant." That's the freshness problem on the read side, and it's the one I'd get paged for.
- "`x.Payments[e.PaymentID].Version != e.Version`". Where does `Version` come from? A row version column, an `updated_at`, a CDC offset? If the model read the payment from a replica or a cached document, the version can be stale before it even proposes.
- "ambiguous commits" appears in the metrics list with no definition. Is it a timeout where you don't know if the refund API ran?

## Missing for me
- One paragraph that maps the read grant onto things I already run: warehouse RLS and column masking, catalog tags, the ACL fields carried into the index.
- Provenance on the injected note: who wrote it, from which system. That's the lineage that would let the host down-weight it or quarantine it.
- A sentence on where the commit audit record lands, so I can reconcile approved effects against refunds actually issued.

## Top 3 edits (ranked)
1. In "Filter before you rank," add two or three sentences on ACL freshness in the index and the cost of filtering vector search first. As written, the advice reads as free and instant.
2. Say where `Version` comes from and tell readers to read it from the system of record at commit, not from the retrieved copy.
3. Define "ambiguous commits" or cut it from the metrics list.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
