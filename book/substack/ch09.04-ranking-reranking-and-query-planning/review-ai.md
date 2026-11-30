# AI engineer review — The Best Match Was the Old Policy

**Would I finish it?** yes. The refund-policy opener is a failure I've seen in production, and the eligibility gate sitting before fusion is the right call.
**Would I share it?** yes, with teammates who keep trying to fix stale-answer bugs by swapping rerankers.

## What lands
- "relevant" and "right" are different questions. That's the thesis in one line, and it holds up.
- The diagram caption, "a stale or unauthorized document never gets the chance to win on score", says exactly where the check goes.
- "Pairwise ranking tells you what to inspect. Deterministic checks tell you what's allowed to survive." This is a good rule against LLM-as-judge overreach.
- Lineage logging (pre- and post-rerank lists) is the most practical advice in the post. Most teams don't do it.

## Where I got lost or rolled my eyes
- "That something is a **query plan**". This is metadata pre-filtering plus a retrieval spec. IR and enterprise search have done it for years. Say so and explain what's new for LLM context (stop conditions, context budgets). Otherwise it reads like a rebrand.
- `c.Slot == s && !c.Authoritative`. Who sets `Slot`, `Authoritative`, and `SupersededBy`? The post skips the hardest part. If a classifier or LLM tags slots at ingest, you've moved the similarity problem to that step. If the `SupersededBy` field is never filled in, the gate passes the old policy and nothing warns you.
- "Measure selection accuracy, whether required slots were filled, ranking quality..." This is a list of metric names. There's no labeled set, no baseline numbers, and no description of what a slot-fill eval looks like. An AI engineer notices the evals are hand-waved here.
- The Bradley–Terry paragraph adds a term that the post never uses again. Cut it to one sentence or drop it.

## Missing for me
- The pre-filter recall trap: filtered ANN search (HNSW with restrictive filters) can quietly lose recall or return too few candidates. When that happens, "required slot empty -> stop" fires and nothing actually went wrong except the search. This is the failure mode I haven't seen anyone write up, and it belongs here.
- One concrete test-table row: query, plan, expected selection, expected `insufficient`.
- A note that metadata-aware rerankers and recency boosts exist, and why a hard gate still beats them for authority.

## Top 3 edits (ranked)
1. Add a short section on where eligibility metadata comes from and how it goes stale. That's where this design breaks in practice.
2. Admit the prior art (filtered retrieval, query understanding) and name what's actually new: stop conditions and slot coverage for model context.
3. Replace the metric list with one concrete eval: a small labeled set, and assertions on slot fill and on how often superseded documents leak through.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
