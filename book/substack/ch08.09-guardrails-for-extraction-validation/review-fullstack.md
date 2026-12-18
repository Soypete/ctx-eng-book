# Full-stack engineer review — Validated Is Not the Same as True

**Would I finish it?** yes. The Acme opener is a bug I could ship, and the post gets to Go code before I lose interest.
**Would I share it?** yes. I'd send it to the teammate who owns our ingestion worker, with "we only do the first gate" as the message.

## What lands
- "A well-formed false claim is exactly what a schema check is built to let through." That line describes our Zod-validated LLM output exactly. It kills the belief that structured outputs equal correctness.
- The six numbered gates are the most usable part. Each one maps to a function I can name and write a test for.
- The `Validate` loop is short and readable, and the comment "later gates can't rescue it" explains short-circuiting better than a paragraph would.
- "The tests also check that changing confidence never changes a decision" is a concrete, copyable test idea.
- The Dana access example ties high-consequence relations to something I already care about, authz.

## Where I got lost or rolled my eyes
- "In production, that gate is a real entailment check... and it needs its own evaluation." This is the hardest gate, and it gets one sentence. Is it an NLI model, a second LLM call, a hosted API? What does it add to latency and cost for each proposal? I can't plan it from this.
- "Accept, send to review" — review by whom, and in what tool? While a proposal sits in review, does retrieval see the old statement, nothing, or a pending flag? This is the operational part, and it's missing.
- "What I'd measure:" is a six-item run-on with no numerator or denominator. "How many bad statements escape every gate" can't be measured without labels, so say where the labels come from.
- Guideline 2 adds "doesn't mention both entities," which the gate section never mentioned. Small, but it reads like a rule that appeared at the last minute.

## Missing for me
- The `Proposal` struct, or the JSON my extractor has to emit: span offsets, source ID, source class, tenant. That is my Monday change, and the post only implies it.
- One gate body, ideally the authority gate as a lookup table from relation to allowed source classes. It's simple enough to show, and it makes "bind relations to source types" concrete.
- Where this runs: an async ingest worker, never the request path. One sentence would head off "won't this slow my chat endpoint?"

## Top 3 edits (ranked)
1. Show the `Proposal` shape and the authority-gate table next to the `Validate` loop, so readers see what their extractor must output and how one gate decides.
2. Turn the entailment sentence into a short paragraph with options (NLI model vs. LLM judge), rough cost and latency, and a note that this runs async at ingest.
3. Explain the review path: who approves, what retrieval returns while a proposal is pending, and how a reviewer's decision is written to the decision record. Cut the measurement list to two or three metrics and say where the labels come from.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
