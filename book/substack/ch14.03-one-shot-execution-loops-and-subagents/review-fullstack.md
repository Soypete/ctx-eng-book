# Full-stack engineer review — The Next Call Has to Earn Its Cost

**Would I finish it?** yes, until the memory section. The retry loop in the opening is something I have shipped badly, and the Go snippet is short enough to steal. I skimmed the serving-memory part because I call a hosted API and don't run GPUs.
**Would I share it?** yes. With the teammate who owns our "AI assist" endpoint and its `for i := 0; i < 5; i++` retry wrapper.

## What lands
- The opening. "Same error. It edits again. Same error." is a trace I have watched in our logs.
- The `seen[obs.Defect]` loop. It has three named exits (`passed`, `no_progress`, `budget_exhausted`), I can write tests for each, and it replaces our blind retry count tomorrow.
- "progress is something the code checks, not something the model announces" is the line I'd quote in a PR review.
- `Merge` rejecting findings without a source, plus the MIT vs GPL-3.0 example. That is a real bug I'd hit, and it shows why majority vote is wrong.
- The diagram caption tells me what to look for, which helps.

## Where I got lost or rolled my eyes
- "expected_run_cost = sum(step_cost * expected_step_executions) + ..." I believe it, but I have no idea where I'd get `expected_recovery_cost` or `expected_human_review_cost` on Monday. There's no worked numbers example, so the formula stays theory.
- "Keep four kinds of memory separate: the memory to serve the model itself, the memory for attention and its cache..." That's a problem for whoever hosts the model. For someone on an API, the matching costs are rate limits, 429s, and token spend under concurrency. The section never says that, so it reads like a different post.
- "Pass authority down by **attenuation**" sounds right, but there's no example. Is it a scoped token? A smaller tool list? I need to see what a worker's narrower permissions look like.
- "the shape of the answer it must return" and "typed findings": the post never shows the `Finding` struct. I'd want the type, not a description of it.

## Missing for me
- A small table with made-up numbers: one-shot vs bounded loop vs fan-out, with cost per call, failure rate, and recovery cost, and the totals. That would make the formula usable.
- The `Finding` / `Merge` signature inline, next to the loop snippet.
- A sentence on where this loop lives in a web request: a synchronous handler with a timeout, or a background job? Tie the budget to my request latency budget.
- An API-user version of the capacity advice: what to load test when someone else hosts the model.

## Top 3 edits (ranked)
1. Add a worked numbers example for the cost formula (three designs, made-up rates, a total per successful outcome) so the main claim is something I can calculate.
2. Show the `Finding` type and the `Merge` signature in code, and make attenuation concrete (for example, a worker gets a read-only tool list and no write credentials).
3. Cut the memory section down or reframe it for API users (rate limits, concurrency, token spend, tail latency), with GPU memory as a short aside for self-hosters.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
