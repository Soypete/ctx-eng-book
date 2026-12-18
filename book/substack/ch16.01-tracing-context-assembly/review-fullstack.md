# Full-stack engineer review — Trace the Pipeline, Not the Model's Mind

**Would I finish it?** yes. The refund-policy opener is an incident I've basically had, and "the model never saw it" pulled me through.
**Would I share it?** yes, with the teammate who owns our RAG search box and keeps opening "model is ignoring docs" tickets.

## What lands
- Candidates vs. admitted context. I log one "retrieved docs" array, and this showed me why that array can't answer the question I actually ask during an incident.
- "Record the model you requested and the model that actually served the request." That's a two-attribute change I can ship Monday.
- The `Diagnose` loop that walks the boundaries in order. It reads like a middleware chain, so I get it right away.
- "No trace found is not it didn't happen." Our head sampling is at 10%, and I've made that exact mistake.

## Where I got lost or rolled my eyes
- "Each span stores references like `refund-policy@v7#303874d7` ..., A `Sampled` flag records..." There's a stray comma and a capital A, and the reference format is introduced in passing. Is that a string convention I should copy, or three attributes?
- "for _, c := range checks" / "t.has(c.span, c.attr, ref)". I don't see `checks` or the attribute names, so I can't map this to my spans. One line showing a `checks` entry would fix that.
- The OpenTelemetry section ("Use it. But it's plumbing, not the category... Keep them in durable systems of record and link them from telemetry") is where I started skimming. *How* do I link them: a span attribute holding a row ID in Postgres? Without an example it reads as theory.
- "A trace that collapses ... into one event is worse than no trace." That's strong. Give me the concrete way it misleads someone, or soften it.

## Missing for me
- One real span as it would appear in my tracer, e.g. `context.assemble` with `admitted=[...]`, `excluded=[{ref, reason:"budget"}]`, `budget_tokens=8000`. Attribute names I can grep for.
- A sentence on cost and latency: how big these spans get when assembly considers 50 candidates.
- Where this goes in a typical Node/Go service that already has OTel auto-instrumentation: do I add manual child spans inside the LLM handler?

## Top 3 edits (ranked)
1. Show one concrete assembly span with its attribute names and an exclusion reason, either next to the diagram or right after "Record the decision where the decision is made."
2. Show a single `checks` entry in the Go snippet so `t.has(c.span, c.attr, ref)` stops being opaque, and fix the "hash), A `Sampled`" sentence.
3. Turn "link them from telemetry" into a concrete pattern (span attribute holding a record ID, plus the table it points to), or cut the systems-of-record paragraph down.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
