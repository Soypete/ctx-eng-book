# AI engineer review — The Graph Is Not the Point

**Would I finish it?** yes. The opening failure is one I have shipped, and the `unknown` branch in `Ask` is the right fix at the right layer.
**Would I share it?** yes, with the teammate who keeps proposing GraphRAG as the fix for every bad answer.

## What lands
- "The store could not say 'I never looked,' so the answer said 'they never signed.'" A clean one-line statement of the bug.
- Keeping coverage as its own record, separate from the facts, is the useful idea here. Most RAG stacks have no way to say "no hits because nothing was indexed."
- "What the model is not allowed to decide" reads like a tool-design contract. I can turn it into review checklist items.
- Treating "a graph will help" as a hypothesis to test against BM25, dense retrieval and a reranker is exactly the right instinct.

## Where I got lost or rolled my eyes
- "Turning absence into negation was the model's guess." This is the closed-world vs. open-world assumption, an idea decades older than LLMs. Name it. If you don't, a skeptical reader will think you're presenting it as new.
- "Nobody lied. The retrieval worked." Did it? It returned an empty set and nothing said why. I'd call that a retrieval failure that just didn't raise an error.
- "When I test it, I build the strongest baseline first..." and then no results. What metric did you use, on how many questions, and did the graph win? As written, this is an eval described in the conditional. Either give the numbers or present it as a protocol.

## Missing for me
- The payload the model actually sees. Show the JSON your tool returns for the `unknown` vendor (status, reason, evidence) and a sentence on how it appears in the prompt or the MCP tool result.
- The failure mode I care about most: models collapse `unknown` into `no` anyway, especially when the user asks a yes/no question. Is there an eval that checks the final answer keeps the `unknown`? The Go tests only check the store.
- Stale or partial coverage. If a folder was "processed" but extraction failed on one PDF, `Covered` says true and you get a confident `no`. What does coverage actually certify?

## Top 3 edits (ranked)
1. Add the model-facing output for the `unknown` case, plus a single check that the model's final answer preserves it. That turns this from a store design into a context-engineering result.
2. Fix the baseline section. Either report a result (metric, question count, outcome) or reframe it explicitly as "here is the protocol," with the metric named, for example multi-hop answer accuracy.
3. Name the closed-world assumption in the "distinctions" section, and add one line on partial coverage: coverage is only as good as the extraction it records.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
