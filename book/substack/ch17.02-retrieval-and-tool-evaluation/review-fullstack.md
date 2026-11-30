# Full-stack engineer review — Candidate Recall Went Up. The Answers Didn't.

**Would I finish it?** yes — the opener is a bug I have shipped, and the Go `switch` shows me what the fix looks like in code.
**Would I share it?** yes — with the teammate who owns our RAG search box and keeps saying "retrieval is fine, recall is 100%."

## What lands
- "Two bugs traded places." That explains why our eval average sat flat for a sprint while support tickets changed shape.
- The idempotency and postcondition section reads like payments code review. "The provider saying '200 OK' is not proof the order is refunded" is a rule I'd add to our PR checklist.
- The first-failure `switch` is the Monday change: one function that names the stage that broke, not one more score.
- The oracle-evidence ablation ends the "just use a bigger model" argument in a single run. I can sell that to a PM.

## Where I got lost or rolled my eyes
- "Pairwise preferences ... and adaptive samplers that spend more of your evaluation budget on the strategy that looks promising." Nothing earlier sets this up and the example never uses it, so it sounds academic. Either show one in the example or cut it to a single sentence.
- "Pool candidates from several routes and from human search when you build the labels." How? I don't have an annotation team. Tell me the smallest version: a spreadsheet of question, doc ID, label, filled from logged candidates.
- "If only one number goes on the dashboard, make it admission." Which dashboard? I don't have one for this yet. What does the trace need to log so I can compute admission recall from prod traffic?
- The admission bug is the best part of the post, but the fix is never stated. Did the policy win because of a reranker, an authority boost, or dedup against the wiki copy? I'm left knowing what broke but not what to change in my top-k code.

## Missing for me
- A small trace struct, something like `type Trace struct { Candidates, Blocked, Admitted []DocID; Proposal *Call; Postcondition bool }`, so I know what to emit from my service and where authorization filtering gets logged.
- One line on where the auth filter sits in a real stack. Is it before vector search (filtered by metadata), or after? It affects latency and leaks.
- The example output table (config by candidate recall, admission recall, outcome). The draft describes it; I'd rather see it.

## Top 3 edits (ranked)
1. Add a short "what fixed admission" beat after the blog-post failure, e.g. an authority or freshness boost or dedup, with the before/after numbers, so the opening problem gets a resolution.
2. Show the trace shape and the example's output table as code blocks, so readers can copy the logging into their own service.
3. Cut or shrink the pairwise/adaptive paragraph to one sentence and fold it into Guideline 6. Right now it's theory that never lands in code.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
