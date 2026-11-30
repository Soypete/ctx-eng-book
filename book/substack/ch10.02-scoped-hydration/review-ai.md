# AI engineer review — Authorize Before You Rank

**Would I finish it?** yes. The Acme/Globex crowd-out opening is a failure I've seen in multi-tenant RAG, and the post stays short and concrete after it.
**Would I share it?** yes, with the platform and RAG folks on my team who still post-filter a shared vector index.

## What lands
- "The filter worked perfectly." Explaining the failure as a correct filter in the wrong place is the right framing.
- Treating a capability contract per adapter as the condition for being allowed to contribute.
- "That is privilege escalation with a retry loop." Agents really do this when a tool call fails.
- Cache keys that include the policy version, with a test behind them.

## Where I got lost or rolled my eyes
- "push tenant, principal, purpose, and classification constraints into candidate generation." Agreed, but filtered ANN has a known cost. A restrictive filter on HNSW can tank recall or return fewer than k results. That shows up as `Empty` when the real cause is a recall failure. The tradeoff you skip is per-tenant namespaces or partitions versus filtered search.
- "Post-filtering the global top three leaves Acme with nothing." Nobody serious uses k=3 here. The usual fix is to overfetch (k×10) and then filter. Say why overfetching still fails: it lowers the odds without removing them, and it still lets other tenants' documents affect timing and reranker inputs.
- "Denied is not empty." This conflicts with your own earlier point that a count telling you a document exists is a leak. If the model, and so the user, sees `denied`, you've confirmed the document exists. Who is allowed to see each outcome: the model, the user, or only the logs?
- "Then measure: how often unauthorized candidates are generated…" That's a list of metrics with no method, no harness, and no threshold. How do I get ground truth for "unauthorized candidate" in an eval?
- Is any of this new? Enterprise search has called this early-binding versus late-binding security trimming for 15+ years. Name that history and then say what LLMs change. Two things I'd point to: semantic caches and agent-chosen queries.

## Missing for me
- Semantic caches. A cache keyed by embedding similarity is the cross-tenant leak I'd actually worry about, and exact-key advice doesn't cover it.
- Agent loops and MCP servers as adapters. When the model writes the query, what binds the principal?
- Where a cross-encoder reranker sits relative to the authorization filter.

## Top 3 edits (ranked)
1. Resolve the denied-versus-existence contradiction. Say which outcomes the model sees and which only the logs see. Show `Denied` being rendered to the model as something that doesn't confirm the document exists.
2. Add one paragraph on filtered ANN recall and overfetching: why per-tenant partitioning or filter-aware indexes beat "filter harder," and how to tell `Empty` apart from a recall miss.
3. Name the security-trimming history in one sentence, then add semantic caches and agent-written queries as the failure modes that are actually new.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
