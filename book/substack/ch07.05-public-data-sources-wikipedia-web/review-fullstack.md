# Full-stack engineer review — A Search Result Is Not a Source

**Would I finish it?** yes. The tax-question opener describes a bug I could plausibly ship next sprint, and the Go excerpt arrived before I gave up.
**Would I share it?** yes. I'd send it to the teammate who owns our "search the web" tool call, before they wire snippets straight into the prompt.

## What lands
- "Treat all four as routing metadata." This is the most useful line in the post. It gives me a rule I can enforce in code review.
- The `Exclusion{c.URL, c.Rank, "unavailable"}` excerpt. It's short, readable, and shows the pattern without a framework.
- The four-way split ("search found nothing," "unavailable," "extraction failed," "didn't support the claim") maps straight onto the error enums and log fields I'd add.
- The diagram caption, "no arrow goes from the snippet straight to evidence," made the diagram worth stopping for.

## Where I got lost or rolled my eyes
- "Here is the sequence I'd use:" — eight steps and no costs attached. Fetching every candidate page puts N network calls in my request path. What happens to my p95? Do I fetch in parallel, set a timeout, cache by URL plus revision? The post never mentions latency.
- "Strip active content, present page text to the model as quoted data, constrain what browsing tools can do" — that's three different jobs in one sentence. What does "quoted data" look like in a messages array? A delimiter? A separate tool-result role? I'd need one concrete example.
- The Wikipedia "list every city in France" paragraph reads like a detour from a different post. I skimmed it.
- "`Supports` is a phrase match standing in for a real check" — fair, but then what is the real check? An LLM judge call? An NLI model? Even one sentence on what I'd swap in would help.

## Missing for me
- The shape of a single evidence record as JSON or a Go struct: `{url, rank, query, retrieved_at, revision_id, published_at, authority: primary|secondary, visibility: public|private, passage}`. The post lists these fields in prose three times. Show them once as a type.
- A one-line "Monday change": e.g. "If your web tool returns snippets to the model today, change it to return fetched passages plus an exclusions list."
- A latency/cost note for fetch-then-validate, and what to do when the page times out mid-request.

## Top 3 edits (ranked)
1. Add the evidence record as a Go struct (or JSON) next to the `Gather` excerpt. That one block makes the provenance, labeling, and manifest sections concrete.
2. Show what "present page text to the model as quoted data" looks like in an actual prompt or tool-result message, with the planted "everyone qualifies" line inside it.
3. Add two sentences on latency: fetch candidates in parallel with a deadline, record timeouts as `unavailable`, and cache by URL plus revision. Cut or shorten the France-categories paragraph to make room.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
