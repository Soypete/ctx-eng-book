# AI engineer review — Every Call Succeeded. The Context Didn't.

**Would I finish it?** yes. The 4/4 calls vs 2/3 required split is a failure I have shipped, and the typed outcome list is the part I'd steal.
**Would I share it?** yes, with the platform engineer who owns our RAG observability dashboard. I wouldn't send it to the evals team.

## What lands
- "Not 67% of a basis. Zero." That is the right argument against blended ratios, and it holds up.
- The outcome taxonomy, especially `excluded`. Budget-dropped context almost never shows up in traces, and it should.
- "Report it as two pairs, never one blended percentage" with numerator and denominator kept side by side.
- Being honest that the metric is "not an industry standard."

## Where I got lost or rolled my eyes
- "I call each entry a **slot**". Slot filling is a decades-old dialog-systems idea, and "required field present and valid" is a data contract. Say that, then say what is new: applying it per request to an LLM's context. Otherwise skeptical readers will call it relabeling.
- "write down what the task requires before retrieval runs". That works for a fixed refund workflow. Most of what I build is agentic: the model picks tools and queries as it goes. Where does the plan come from then? The post never says.
- "A search slot can be hydrated and still miss the document that matters". So what is the contract for a search slot? Top-k non-empty? A reranker score threshold? Without an answer, `support.related_cases` is hydrated by any ten documents, and that is the exact failure the opening criticizes.
- In the code, `s.hydrated` is just a boolean. The contract check, which is the hard part, isn't shown.
- "A single request that proceeds with an unsatisfied required slot is an incident." The gate already makes that impossible, so what path is this alert catching? A bypass, an override, a bug in the gate? Name it.

## Missing for me
- One paragraph placing this next to context recall (RAGAS-style) and next to how you'd run it as an offline eval versus a runtime gate.
- A worked contract for one fuzzy slot, not just the typed ones.
- How a plan gets declared when an agent chooses its own tools: per tool, per intent, or inferred from the system prompt.

## Top 3 edits (ranked)
1. Add a short section on agentic or dynamic retrieval. Say whether slots are declared per intent or per tool, or admit the pattern only fits fixed workflows.
2. Give the search/evidence slot a concrete contract (for example, a minimum reranker score or required entity match) and show where it lives in code.
3. Name the prior art in one or two sentences (slot filling, data contracts, context recall), then state the delta.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
