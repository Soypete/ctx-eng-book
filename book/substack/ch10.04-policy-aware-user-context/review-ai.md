# AI engineer review — Access Is Not Permission for Every Use

**Would I finish it?** yes — the opening story is a real bug I've seen, and the "unsupported is not permission" adapter rule is worth the read on its own.
**Would I share it?** yes — with the teammate who owns our agent's tool layer and memory writes, less so with the RAG folks.

## What lands
- "If the model can write `purpose: marketing` into a request to one of your tools and have it believed, you don't have a policy. You have a suggestion box." Correct, and the line people will quote.
- The purchasing-agent envelope ($500/txn, $2,000 total, 8h expiry, confirm above $250) is the most concrete authorization example I've read for tool calling.
- Adapters reporting *enforced / unsupported / failed* is a real design pattern, not a slogan. Most retrieval layers silently drop filters they can't apply.
- Including eval datasets in deletion propagation. Nobody remembers those.

## Where I got lost or rolled my eyes
- "Permission to put it in context is not permission to persist it or derive from it." Once the address is in the window, the model *will* infer from it in that same turn. You can't stop that inference, only refuse to keep it or act on it. The post never says this, and it's the failure mode I'd actually hit.
- "Purpose" and "permitted interpretation" are purpose limitation (GDPR Art. 5(1)(b)) and contextual integrity (Nissenbaum). Leaving that unsaid makes it read as a new idea when it's an old one. Name the lineage; your angle is enforcing it at assembly time, and that part is new.
- `if !p.Consent` sits on a *field* policy. Consent belongs to a user and a purpose, not to a field. That makes me trust the model less.
- `p.Version != b.PolicyVersion` denies everything during a policy rollout. Is that intended? Say so.
- The metrics list ("inferences promoted to facts, revocation latency") has no measurement method. How do I detect a promoted inference in a trace?

## Missing for me
- One sentence on prompt injection: a retrieved doc telling the model to call a tool with another user's data. Host-bound contracts are the defense, so claim it.
- A short example of a test or trace event for one metric, e.g. what is logged when an adapter returns `unsupported`.
- Where this sits relative to MCP tool auth / OAuth scopes, which is what readers already run.

## Top 3 edits (ranked)
1. Admit the in-context inference limit explicitly: policy governs what enters the window and what leaves it (memory, tool args, outputs), not what the model thinks in between.
2. Move consent from `FieldPolicy` to the binding (or to a per-user/per-purpose lookup), and add one line on the version-mismatch-during-rollout behavior.
3. Add a one-sentence nod to purpose limitation / contextual integrity, and make one metric measurable.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
