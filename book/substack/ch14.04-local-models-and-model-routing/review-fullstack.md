# Full-stack engineer review — Cheap Routes Need Acceptance Tests

**Would I finish it?** yes. The opening (invoice down, queue up) is a real prod story, and the Go loop pays it off. The two middle sections run long before the code shows up.
**Would I share it?** yes. With the teammate who just pitched "let's run Llama on our own box to save on the OpenAI bill."

## What lands
- "A cheap call that fails isn't cheap; it's a down payment on the expensive call that fixes it." I'd quote that in a planning doc.
- The eligibility-before-routing rule. It maps straight onto auth middleware: check what's allowed before picking a handler. "Never 'just this once' send protected context to the API" is the kind of thing that actually happens on a Friday.
- The `Route` loop is short and readable, and the comment `// always the original task, never the last answer` makes the key rule concrete.
- The cost test that flips when the batch shifts toward the rare-language slice is the best part of the post. Same code, same models, different answer.

## Where I got lost or rolled my eyes
- "Capability is a measured property of a specific model, prompt, output schema, and distribution of tasks." That's correct, but the section never shows *how* I'd measure it. I get a list of slices and no harness.
- The quantization paragraph reads like theory I'd skip. I don't run quantized models. Either tie it to a concrete before/after or cut it down to one sentence.
- "routing regret: how much worse the chosen route did than the best route would have." How would I know the best route in prod without running every route? That needs a sentence on sampling or shadow runs, or the metric sounds like it can't be measured.
- "Shift the batch toward the rare-language slice and the same cascade costs *more*." Show the numbers. I want the two cost-per-success figures side by side, even with made-up costs.

## Missing for me
- The cost-per-success calculation as code or a small table (attempts x cost / accepted), so I can copy it into a dashboard query.
- What `Eligible` looks like. One line showing a task tag checked against the endpoint's allowed tags would make the eligibility check feel like code I already write.
- Latency. In a request path, a cascade means p99 equals local timeout plus API call. I need to hear how to budget for that before I put this behind a user-facing endpoint.
- A log line or struct for "record every route decision." I have the `Attempt` struct; tell me that's the thing to send to my logs.

## Top 3 edits (ranked)
1. Put the cost-flip numbers in the post, a two-row table (English-heavy vs rare-language-heavy, cascade vs API-only, cost per success). That one table proves the thesis.
2. Add a short "on Monday" paragraph about the request path: a timeout on the cheap route, the p99 effect of escalation, and logging `Attempt` records as structured events.
3. Trim the quantization and capability sections by about a third, and say in one line how routing regret is estimated (for example, shadow-run a sample on the expensive route).

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
