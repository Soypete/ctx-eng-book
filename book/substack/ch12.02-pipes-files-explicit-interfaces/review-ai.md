# AI engineer review — Pipe Envelopes, Not Prose

**Would I finish it?** yes — the refund opening is a failure I have shipped, and the `Validate` function is short enough to steal.
**Would I share it?** yes — with the teammate whose RAG retriever returns `"\n\n".join(chunks)`.

## What lands
- "your code can't check a sentence. Neither can an audit log, a deadline, or a policy check." This is the post in one line.
- The timeout example: "not an empty string the next stage reads as 'nothing found.'" That is a real bug in a lot of agent tool wrappers.
- Typed errors per failure, so stale and unauthorized show up separately in logs. Easy to check, easy to alert on.
- Pushing back on "everything is a file" and on progressive disclosure is welcome. Too many people treat a directory tree as if it were a permission system.

## Where I got lost or rolled my eyes
- "pass envelopes between stages, not prose." This is message envelopes, data contracts, CloudEvents. Fine to reuse, but say so in one line, or a skeptical reader thinks you're relabeling it as new.
- "The envelope pipeline returns `ErrExpired` and makes zero model calls." So what does the customer hear? Failing closed is right, but the post stops there. Do I re-fetch, fall back to "let me check," or escalate? Without that, it reads as "the system now refuses instead of being wrong."
- "until the final assembly step." This is the hard part for me and it gets one clause. At assembly the metadata becomes prompt text anyway. Do I render `expires_at` and source into the prompt? Do I cite it in the answer?
- The pipeline is retrieve/validate/rank/assemble, which is all deterministic code. In agents, the middle stages are often LLM calls: a summarizer, an extractor, a query rewriter. They output prose. How does a derived item inherit an envelope, for example by taking the earliest expiry and the union of provenance? That's the failure mode I haven't seen handled.
- "metadata dropped between stages" as a production metric. How do you measure it? And "replay a request ... and get the same context" breaks once a reranker or the model itself isn't deterministic.

## Missing for me
- MCP. Tool results are mostly text content today. Show where the envelope goes (`structuredContent`, `_meta`) or say it doesn't fit.
- One example of an LLM stage that takes an envelope and returns one.
- Where `purpose` comes from. The JSON says `"policy-lookup"`, and `Validate` compares it to a caller-supplied string, but who sets that string for a refund question?

## Top 3 edits (ranked)
1. Add a short section on LLM-produced stages and final assembly: how envelopes survive a summarizer, and what metadata the model actually sees in the prompt.
2. Say what happens after `ErrExpired`: a re-fetch or a fallback answer, so the example ends with a correct answer and not just a refusal.
3. Name the prior art (data contracts, message envelopes) in one sentence, and mention MCP tool results as the place most readers will apply this.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
