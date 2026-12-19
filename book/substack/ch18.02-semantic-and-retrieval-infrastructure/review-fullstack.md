# Full-stack engineer review — Half the Search Was Down. The List Looked Fine.

**Would I finish it?** yes — our search merges "whatever came back" in exactly this way.
**Would I share it?** yes — with the backend team. It's really an API design post.

## What lands
- The picture. Identical lists on the left, different decisions on the right.
- "'Use whatever came back' is a rule too. It's just one nobody chose."
- Each outcome having its own next step. I can map those to handlers.

## Where I got lost or rolled my eyes
- "Turn one route off and check that the outcome changes." In the post's own picture, search by meaning is down and the policy slot still says `found` / `proceed`, although that slot was also supposed to use that route. `missing` only runs "when no route filled a slot." So a dead route stays invisible whenever the other one finds something, possibly an older policy. That's the opening bug, one level down.
- "`not_found`: every planned route finished, and there was nothing." The searches by meaning I've used return the nearest matches even when none are relevant. They don't come back empty. Something has to decide "these don't count," and the post never says what.
- "**Defer**, which means stop and try again later." The customer is in the chat now. What do they see?

## Missing for me
- The manifest as JSON or a struct. It's the post's main idea, and I only get a bullet list and a picture.

## Top 3 edits (ranked)
1. Record route status on `found` slots too. Say that `found` with a failed route should carry a note such as "search by meaning timed out," and let the slot's plan decide whether that proceeds or degrades. Then reword guideline 3 so it's true for slots with two routes.
2. Add two sentences to the `not_found` section on who decides a search by meaning found nothing: a minimum score per route, or a check that the result is the right kind of document. Say that cutoff needs testing.
3. Show one manifest entry as a short JSON block (slot, document, version, route, outcome), and one example of what the assistant tells the kettle customer on `defer`.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
