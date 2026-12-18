# Full-stack engineer review — Recall Needs a Denominator

**Would I finish it?** yes. The refund opening is a bug I've shipped: the search worked, the prompt builder hit its token limit and dropped the clause that mattered, and I kept going to see how to catch it.
**Would I share it?** yes, with the teammate who owns our RAG search box and the one who wrote our prompt builder's truncation logic.

## What lands
- "Every retrieval metric on that dashboard was true. None of them measured the thing that broke." That's the hook, and the example pays it off.
- The two-line output (`retrieved ... recall 2/2`, `included ... recall 1/2`) is the best part of the post. One glance and I get the argument.
- `Recall` returning `ErrNoJudgments` instead of a number is something I can copy straight into code.
- "Measure after assembly" is a concrete change to my service: log the IDs of what went into the prompt, not just the search hits.

## Where I got lost or rolled my eyes
- "a duplicate chunk from a second retriever counts as a 'relevant' hit and makes search look better than it is." The `Recall` code I just read dedupes with `seen`. So does precision not dedupe? Is that a bug in the example or the point? I couldn't tell which, and a contradiction in the code section undercuts trust.
- The title and section name promise context *recall*, but only context precision gets a formula. Is "recall over the included evidence" the same thing? Name it once and give it the same treatment.
- The diagram caption, "metrics take input from both the retriever and the assembler", repeats the alt text. Tell me which arrow to look at.
- "Break it on purpose" is six failure injections in two sentences. Good list, but it reads like a checklist with no how. Which one do I do first?

## Missing for me
- How do I get a judged set on a small team? How many questions, who labels them, how long does it take? Without that, "no judged set, no number" sounds like "you can't do this."
- A short snippet of the instrumentation: where in the request path you record the included unit IDs (middleware, assembler return value, trace span).
- A sentence on running this in CI against a fixed snapshot versus sampling production traffic.

## Top 3 edits (ranked)
1. Settle the duplicate question. Either show that precision counts duplicates on purpose (and why that misleads), or fix the wording so it agrees with the deduped `Recall` code.
2. Add a "starting small" paragraph on building the first judged set: 20 to 50 real questions, the clauses each one needs, labeled by whoever owns the policy.
3. Define context recall next to context precision, using the same formula block, so the title's promise is kept.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
