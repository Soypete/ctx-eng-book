# Full-stack engineer review — Route the Assertion, Not the Document

**Would I finish it?** yes. The invoice-in-XML opening is a bug I've shipped, and the `switch` block is short enough to copy.
**Would I share it?** yes, with the teammate who owns our "extract fields from uploaded PDFs" endpoint. It's one big prompt today.

## What lands
- "The invoice number was sitting in an XML field the whole time." I stopped skimming there.
- The `Choose` switch. It's six cases with a reason string for each, and "consequence is checked first" is a rule I can put in a code review comment.
- Storing the route reason plus the extractor and policy versions on the row. That's an audit column I can add on Monday.
- "If rules say the 15th and the LLM says the 5th, the answer is not the 10th." That one's memorable.

## Where I got lost or rolled my eyes
- "It records what offline evaluation showed about each route." So where do `ModelMeets` and `LLMMeets` come from? Is it a config file, a flag set by a CI eval job, or a hand-edited bool? In my service that's the part that drifts, and the post leaves it out.
- "Run it and four types route automatically..." I can't see any output. Show the five lines it prints, or at least the escalated renewal-terms line.
- "Shared validation means separate, named checks..." This is a list in prose. I'd want a function signature or a struct for one check (grounding, say) so I know the shape: does it return `[]Failure`, an error, something else?
- "Consequence" and `AutoCeiling` are compared with `>`, but I never learn what a consequence value looks like. An int from 1 to 5? An enum? It matters if I'm modeling it in Postgres.
- The metrics paragraph ("coverage, precision and recall, abstention rate, review rate, latency...") reads like a checklist with nothing to act on. Which one would you alert on?

## Missing for me
- The `Contract` struct itself, or a single filled-in example for the penalty clause next to one for the invoice number.
- What "escalated to a person" means in the system: a queue table, a status column, a webhook? That's where my latency budget breaks.
- A note on doing this per request vs. in a batch job. Does routing happen in the upload handler or async?

## Top 3 edits (ranked)
1. Show the `Contract` struct with two filled-in examples (invoice number and penalty clause), including how `Consequence`, `AutoCeiling`, and `LLMMeets` are typed and where the eval sets them.
2. Paste the example's actual output, with the escalated renewal-terms line, right after "Run it and..."
3. Turn the validation-checks paragraph into a tiny code snippet: one named check returning a named failure, so "wrong label" vs. "made-up evidence" is visible in code.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
