# AI engineer review — Trace the Pipeline, Not the Model's Mind

**Would I finish it?** yes. The split between candidates and admitted context is the most useful idea here, and the opening incident is one I've been paged for.
**Would I share it?** yes. I'd send it to whoever on my team owns RAG observability, with a note that it under-sells the ranking problem.

## What lands
- "you'll blame the model for a decision your own code made": this is accurate, and most LLM tracing dashboards still make the mistake it describes.
- Recording the model requested *and* the model served. Silent routing and fallback are real, and few teams log both.
- "No trace found" is not "it didn't happen". `Diagnose` returning "unknown" for unsampled runs is the right call.
- Asking for a replay before you convict the model, instead of reading the model's chain of thought.

## Where I got lost or rolled my eyes
- "got cut when the application trimmed the input to fit its token budget": *why* was it cut? Budget is rarely the real reason. Something ranked the new policy below the cutoff, whether a reranker, recency or the order of insertion. An exclusion reason of "budget" hides that ranking decision, and that decision is the bug.
- "Run a **controlled replay**... and see whether it uses the policy": one replay of a sampled model tells you almost nothing. You need N runs, pinned temperature and seed, and the served model version. Without them the replay is an anecdote, and this is where I expected the evals argument to get specific.
- "is worse than no trace, because it looks like evidence": I agree with the spirit, but this is a strong claim with no example behind it.
- "(an ID, a version, and a short content hash), A `Sampled` flag": a comma splice with a stray capital. Also, the hash of what: the source, or the transformed representation?
- OpenTelemetry gets a paragraph, but the GenAI semantic conventions (`gen_ai.*`) and existing tools like Langfuse, Phoenix and LangSmith get no mention. Readers will ask "how is this different?" Answer it in one sentence: those tools log the prompt, and this post wants the admit/exclude decision.

## Missing for me
- The failure mode where the policy is **admitted but still ignored**: where it sat in the context, how many tokens it got, and whether it was truncated mid-chunk. The assembly span should record position and token count, not only admitted or excluded.
- References at chunk level. `refund-policy@v7` passes even when the one paragraph that matters was dropped.
- Agent loops: across many turns, context compaction and summarization are assembly decisions too. One line on per-turn assembly spans would help.

## Top 3 edits (ranked)
1. Make the incident's exclusion reason name the ranking cause (for example `excluded: rank 14 > budget cutoff 10, reranker score 0.31`), and add a guideline: record the score and position of each excluded candidate.
2. Tighten controlled replay: N samples, a pinned config, the served model version, and a pass rate compared against a baseline.
3. Add one sentence placing this against the GenAI semconv and existing LLM tracing tools, and fix the comma splice.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
