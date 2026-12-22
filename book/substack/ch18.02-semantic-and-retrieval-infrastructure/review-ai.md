# AI engineer review — Half the Search Was Down. The List Looked Fine.

**Would I finish it?** yes — typed retrieval outcomes are something I want, and most RAG stacks really do swallow a dead route.
**Would I share it?** yes — with our retrieval team.

## What lands
- The picture. Two identical lists, two different decisions.
- "'Use whatever came back' is a rule too. It's just one nobody chose."
- Separate next steps per outcome. Retrying `unauthorized` is a thing agents really do.

## Where I got lost or rolled my eyes
- "`not_found`: every planned route finished, and there was nothing." Vector search almost never returns nothing. It returns the nearest k, however bad. So something has to decide whether a hit *fills the slot*, through a score cutoff, a type filter, or a reranker. That rule decides whether I see `found` or `not_found`, and the post never mentions it.
- `missing` "runs when no route filled a slot." So if the word search finds an old notice while the meaning search times out, the slot says `found` and nobody hears about the timeout. That's the title's bug, one level down.
- "You only get to say it when every planned route finished." Finished isn't the same as would have found it. The index may lack the notice, or approximate search may miss it. `not_found` means "we looked," not "none exists," but the picture labels that row "No notice exists."

## Missing for me
- Where slots come from for open questions. A kettle return has a known checklist. "Why is my bill higher?" doesn't.

## Top 3 edits (ranked)
1. Add a short paragraph before the outcomes list on what fills a slot: the right source and document type, matching this product, above a tested relevance cutoff. Say that nearest-match search always returns something, so without this rule `not_found` never appears.
2. Record route status on `found` slots too. Add one sentence and an example entry: notice found by words, meaning search timed out, so the search was incomplete.
3. Where `not_found` is defined, say it means the planned search finished empty, not that the thing doesn't exist. Then say this approach fits tasks with a known evidence checklist, not open-ended questions.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
