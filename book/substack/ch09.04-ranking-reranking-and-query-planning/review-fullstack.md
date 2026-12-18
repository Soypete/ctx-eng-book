# Full-stack engineer review — The Best Match Was the Old Policy

**Would I finish it?** yes. The refund opener is a bug I have shipped, and the `eligible()` function is short enough to read on my phone.
**Would I share it?** yes. I'd send it to the teammate who owns our support-chat RAG endpoint, with "we do exactly this wrong."

## What lands
- The opening. "Every stage did its job, and the answer was still wrong" sounds like a real incident review. It made me want to keep reading.
- The diagram caption: "a stale or unauthorized document never gets the chance to win on score." I could put that line in a design doc.
- "Don't compare raw scores across retrievers." That's the mistake I'd make in my first version.
- The reranker timeout falling back to the fused order and recording it. That is the kind of prod detail I care about.

## Where I got lost or rolled my eyes
- "or that this user isn't allowed to see the enterprise contract terms." The post promises authorization, but `eligible(p Plan, c Candidate)` never takes a user. Where does the principal come in? Is it baked into `p.Sources` per request? Auth is exactly the part I'd copy, and the code skips it.
- "Filter for authority and freshness before you rank." In my stack, if I fetch top-10 from pgvector and the filter drops 8, I'm left with 2 candidates. Should the filter run as a `WHERE` clause or vector-store metadata filter *inside* the retriever query, or after it? The diagram suggests after. That's a real recall and latency tradeoff, and the post doesn't mention it.
- "A statistical model called Bradley–Terry..." I skimmed this whole section. The takeaway (judges allocate attention, they don't admit context) fits in two sentences.
- "One deadline governs the whole plan." How? A `context.WithTimeout` at the handler? Per stage? This section is a list of things to test, with no code at all.
- "Query plan" means `EXPLAIN ANALYZE` to anyone who uses Postgres. One clause separating the two would save a double-take.

## Missing for me
- Where `SupersededBy`, `Authoritative`, and `Slot` come from. Those fields do all the work, and they have to be set at ingestion time. That's my Monday task, and the post never says so.
- The `Plan` struct itself, or a JSON example of one plan for the refund route, so I can see how big this contract is.
- The `k` value people actually use in RRF (60 is the usual default) so I don't have to look it up.

## Top 3 edits (ranked)
1. Show the inputs to the gate. Add one short paragraph (or a struct) on where `SupersededBy`, `Authoritative`, and source metadata get set at ingestion, and pass the principal into `eligible()` so the auth claim shows up in the code.
2. Address filter placement: pushed into the retriever query vs. applied after retrieval, and what over-fetching costs you in each case.
3. Cut the Bradley–Terry section to two or three sentences and use the space for a concrete deadline/budget snippet in "Plan for failure and budget."

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
