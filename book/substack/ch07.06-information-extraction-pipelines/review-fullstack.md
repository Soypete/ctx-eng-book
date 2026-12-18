# Full-stack engineer review — An Extracted Fact Is Only a Proposal

**Would I finish it?** yes — the Acme/Beta opener is a bug I could ship next sprint, and the Go validator showed up before I lost patience.
**Would I share it?** yes — with the teammate who owns our "summarize tickets into rows" job, and in our RAG feature channel.

## What lands
- The opener. "Every step in it looks reasonable on its own" is exactly what our incident write-ups say.
- "Guessing an identity so the row looks complete is how one customer's history ends up in another customer's context." That is a data leak, and data leaks get budget. Lead with it more.
- The diagram works. Quarantine as a branch off validation reads like a dead-letter queue, which I already know how to build.
- The Go snippet is short and each check maps to a failure named earlier.

## Where I got lost or rolled my eyes
- The JSON record and the Go code don't match. JSON has `source_span` and `attributed_to` but no evidence text. The Go code checks `r.Evidence`, `r.Span`, `r.AttributedTo`. Where does `Evidence` come from? I'd copy the JSON into a migration and then fail to write the validator.
- "The richer record passes the modality check but stays Dana's statement." Is it promoted or quarantined? If any reason means quarantine, then every attributed claim is quarantined forever. Say what the decision is.
- `// "may", "said", "after"`: "after" as a hedge word will flag "shipped after the outage." The post says the list is crude, but that caveat is two sections later.
- "Everything else waits in quarantine or goes to a human." Which human, on what screen? Quarantine with no reviewer is just a table that grows.
- "Missing edges are invisible" is the most theory-heavy section, and I don't run a knowledge graph. It needs a sentence for people using Postgres joins or a vector index.

## Missing for me
- The Monday change: a `validation_status` column, and the retrieval query filtering `WHERE validation_status = 'promoted'`. One SQL line would make "nothing reaches the index without passing validation" concrete.
- Where validation runs: inline in the ingestion worker, or as a separate job? What does it cost in latency, and does it block the write path?
- What happens to promoted records when the extractor version changes. Reprocess, then diff, then swap?

## Top 3 edits (ranked)
1. Make the JSON record and the Go struct the same shape (add the `evidence` field, use the same names), and state what the validator returns for each test case, including the Dana record.
2. Add a short "in your service" paragraph: a status column, a retrieval filter on `promoted`, and a quarantine review queue with an owner.
3. Turn the graph-recall section into general advice: any retrieval, graph or SQL, can only return rows that extraction produced. Keep the per-relation recall advice.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
