# Data engineer review — A Search Result Is Not a Source

**Would I finish it?** yes. The discovery/evidence split and the typed exclusions are how I already treat external feeds, so it reads as "bring web data under the same contract."
**Would I share it?** yes. With the platform team that is about to let an agent call a search API with no ingestion layer in front of it.

## What lands
- "Treat all four as routing metadata." Snippet and rank are metadata. The page is the payload. That is the right line to draw.
- Typed exclusions in the assembly manifest. "A pipeline that silently drops all four just looks like a short answer" is exactly the silent row-drop problem from ETL, and the four named reasons work like a dead-letter queue with reason codes.
- Keeping the revision ID so a later audit can see what the system read. That is point-in-time reproducibility, and I want it.
- "Being able to navigate a graph of documents does not mean you can enumerate it completely." Good, and it is the completeness-versus-coverage argument I make about scraped sources all the time.

## Where I got lost or rolled my eyes
- "Attach provenance to each passage." Attach it where? A struct in memory dies when the request ends. If the audit claim is real, the page snapshot and its provenance have to be persisted, and the post never says where or for how long.
- "Keep the query, rank, URL, and retrieval time." That covers the retrieval side only. A government page can change at the same URL with no revision ID. Without a content hash or a stored copy, "retrieval time" cannot rebuild what the model saw.
- "preserve publication and retrieval dates... freshness violations." Freshness against what SLA? It is listed as a metric with no threshold and no owner.
- Fetching every candidate at query time is never priced. Latency, rate limits, robots/ToS, and licensing (Wikipedia is CC BY-SA) are each a platform decision. None are mentioned.

## Missing for me
- A schema. Ten lines of the evidence record and exclusion record (`url, rank, query, retrieved_at, published_at|revision_id, content_hash, source_class, reason`) would turn this into a data contract I can put into a table.
- One sentence on where this lives: a cache or snapshot store with retention, keyed by URL+hash, so repeated questions don't refetch and audits can replay.
- How "primary vs secondary" gets assigned. Is it a curated domain catalog, and who maintains it?

## Top 3 edits (ranked)
1. Add a short evidence/exclusion record schema that includes a content hash, and state that it is persisted. That backs up the audit claim.
2. Add a paragraph on the cost of fetching at query time (caching, rate limits, licensing/ToS) so it doesn't read as free.
3. Say who owns the source-authority labels (primary/secondary, allowlist). Treat that list as a governed catalog, not a hardcoded list.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
