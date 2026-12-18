# AI engineer review — Your Summary Remembers What You Deleted

**Would I finish it?** yes — the hook is a failure I have actually shipped, and the inheritance code is short enough to check in my head.
**Would I share it?** yes — with the team that owns our memory store and summarization jobs, not with the retrieval folks.

## What lands
- "Derivation does not shed purpose, retention, tenant, or disclosure restrictions." That is the whole post in one line, and most RAG stacks violate it.
- `ErrMixedTenants` instead of a merged rule. Failing the job is the right call, and I rarely see anyone say it.
- Tombstoning grandchildren (the fact extracted from the summary) is the test I would not have thought to write.
- "Lineage is not proof" saves the post from overselling.

## Where I got lost or rolled my eyes
- "I call the stored version of that path **lineage**." This is W3C PROV and OpenLineage under a new name. Say so in one sentence, or a skeptical reader assumes you don't know it exists.
- "the embedding ... built from either one" is the hook, then "The example does not purge a real search index." The vector store is the hard part: chunk IDs that don't map to parents, ANN indexes that soft-delete, re-embedding jobs. You tombstone the easy half.
- "a model's earlier conclusion that you saved for later." An agent memory written after a 40-item context window has 40 parents. Intersect their purposes and you usually get the empty set. The code never handles `len(child.Purposes) == 0`, and that is the common case for agent memory, not an edge case.
- `child.Retention = min(...)`: retention counted from when? A child made on day 29 of a 30-day parent should expire tomorrow, not in 30 days. A duration without an anchor date breaks the guarantee.
- "how many model claims have no evidence path at all." How do you measure that? Claim-level attribution is an eval problem in its own right. As written it is a number nobody can compute.
- Replay: the lineage record has no model ID or sampling params. You can rebuild the context, not the answer. Say which one you mean.

## Missing for me
- A second diagram or paragraph on fan-in: what happens to restrictions when a summary or memory has many parents.
- The model and prompt version in the lineage JSON.
- One sentence on caches you don't own: prompt caches and provider-side logs.

## Top 3 edits (ranked)
1. Deal with purpose collapse: show what the code does when the intersection is empty (reject, or quarantine), and connect it to agent memory.
2. Name PROV/OpenLineage, then say what is new for LLM context: transforms are prompts, and the children are embeddings and memories.
3. Anchor retention to the parent's expiry timestamp, not a duration, and fix the code and the test to match.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
