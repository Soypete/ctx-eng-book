# Full-stack engineer review — Metrics Say Something Changed. Not Why.

**Would I finish it?** yes — the opening refund story is a bug I could ship next sprint, and the Go excerpt plus the "cost per run fell, cost per success rose" numbers keep it out of theory.
**Would I share it?** yes — with the teammate who owns our LLM feature's Grafana board and the PM who celebrates cost charts.

## What lands
- "A fast failure is a cheap failure, so average cost per run fell." Best line in the post. I get it right away.
- "Keep labels boring." I have been burned by a `user_id` label in Prometheus. The `Key` struct comment, "Adding a field here is a cardinality decision", is something I would paste into a PR review.
- The concrete numbers (30 to 18 cents per run, about 33 to 36 per success, p95 from 1.3s to 6s) prove the point better than a paragraph would.
- The diagram caption, "no arrow goes straight from a metric to a decision", is a good stop-and-look moment.

## Where I got lost or rolled my eyes
- "Record each attempted and committed transition, then watch time in state..." Record it where? A counter, a span event, a row in Postgres? The State section is the only one of the four signals with no example of what it looks like in code.
- "A budget should produce an observable decision: admitted, degraded, deferred, rejected, or exhausted." Five terms with no definitions. What is the difference between rejected and exhausted, or degraded and deferred? I'd guess at it, and I'd guess wrong.
- "roll out to a randomized slice of traffic. Record who was assigned, who was exposed..." Assigned vs. exposed is A/B-testing jargon. Most app developers have a feature flag, not an experimentation platform. One sentence on why the difference matters would help.
- "Version your telemetry contracts." I don't know what a telemetry contract is in my stack. Is it a span attribute schema? This closes the post on a vague note.

## Missing for me
- One line mapping this onto OpenTelemetry: Key = metric attributes, exemplars = OTel exemplars on a histogram, tail sampling = collector config. That would answer "what do I change on Monday" for most of us.
- A small snippet of a budget check emitting its decision, for example a middleware that returns `degraded` and increments a counter.
- Where cost comes from in practice: the token usage fields on the provider response, multiplied by a price table.

## Top 3 edits (ranked)
1. Define the five budget decisions in one short line each, or cut the list to the two or three that matter, and show one as a counter or log line.
2. Add one sentence mapping labels, exemplars, and tail sampling to OpenTelemetry/Prometheus, so readers know which config they are touching.
3. Give the State signal a concrete shape (a `state_transition_total{from,to,result}` counter, or similar) so it is as actionable as Cost and Latency.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
