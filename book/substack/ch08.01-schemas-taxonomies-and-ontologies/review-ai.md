# AI engineer review — Your Graph Edge Forgot the Contract

**Would I finish it?** yes — the Acme opening is a failure I have shipped, and the agreement-node fix is concrete enough to steal.
**Would I share it?** yes — with the teammate building our GraphRAG index, after I add a note on how the agent uses it.

## What lands
- "The edge was precise, inspectable, and wrong for this question." That is the GraphRAG failure in one line.
- The competency-question test against "embedding search plus keyword search plus a reranking model" is the right bar. I'll use it to push back on graph projects.
- The open-world vs. closed-world split is correct, and "a reasoner may *infer* that whatever appears as a supplier is a vendor instead of rejecting the bad record" is the trap most people miss.
- `CanSupply` returning `contract:44` so the model has something to cite is the part I'd copy first.

## Where I got lost or rolled my eyes
- "an RDF pattern that names the statement": just call it reification, RDF-star, or an n-ary relation. These ideas are decades old. Without their names, a skeptical reader thinks the post is relabeling them as new.
- "When the answer is yes, the model gets `contract:44` to cite instead of a bare edge to trust." Gets it how? The post never shows the agent boundary. Is `CanSupply` a tool? Who fills `region` and `at` when the buyer only says "west warehouse"? What does the model do with the "ambiguous Acme" error: ask the user, or pick one?
- "the representation you choose decides which distinctions survive". This is asserted, never measured. The failure is invented, which is fine, but there's no eval showing the flat edge failing on a question set and the agreement node passing.
- `continue // invalid records never become evidence`. Dropping invalid records silently hides data problems. I'd want them counted or logged.

## Missing for me
- A tool schema for `CanSupply` and the exact JSON that lands in the context window on yes, no, and ambiguous.
- One line on where flat edges come from: LLM extraction pipelines produce exactly this triple. That is the failure mode my readers are living in.
- Competency questions framed as an eval set, with pass/fail per representation.

## Top 3 edits (ranked)
1. Add a short "at the agent boundary" section: the tool signature, what the model sees for each outcome, and how ambiguity or a missing region goes back to the user instead of getting guessed.
2. Turn the competency questions into the eval. Show the flat edge failing two of them and the agreement passing, even with invented data, so the thesis has evidence.
3. Name reification, RDF-star, and property-graph edges in "A triple is sometimes too small" so the post reads as applying known patterns, not discovering them.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
