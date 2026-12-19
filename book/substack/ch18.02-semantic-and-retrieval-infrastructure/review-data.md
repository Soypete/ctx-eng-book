# Data engineer review — Half the Search Was Down. The List Looked Fine.

**Would I finish it?** yes — "no rows" against "query didn't finish" is a distinction I fight for constantly.
**Would I share it?** yes — with the search team, as an argument for changing their response format.

## What lands
- One list, two situations. The picture makes it in five seconds.
- "'Use whatever came back' is a rule too. It's just one nobody chose."
- Naming who owns each answer before searching. That's a data contract, and I'm glad to see it on the retrieval side.

## Where I got lost or rolled my eyes
- The code "runs when no route filled a slot." So if word search returns an older kettle notice while meaning search times out, the slot is `found`, this function never runs, and the timeout vanishes. That's the same silent failure one level down.
- "`not_found`: every planned route finished, and there was nothing." Finished against what? If the index is an hour behind, a notice published 20 minutes ago is a confident `not_found`. "Say you did that perfectly" waves away the part I'm paged for.
- "Each entry holds the document and its version, the route that found it, and an outcome." The picture shows only the slot, outcome, and decision, so I never see a full entry.

## Missing for me
- One complete manifest entry as JSON. That's what I'd take into a design meeting.

## Top 3 edits (ranked)
1. After the code, cover the partly searched slot: one route found something, another timed out. Say the entry should still list the unfinished route, and that for a safety slot this means defer, even with a document in hand.
2. Add "how current the index was" to each entry, and qualify `not_found` as "nothing in the index as of that time." One sentence linking back to the previous post's lag measure would do it.
3. Show one full entry for `safety_notice` in the timeout case, with both routes and the result of each, next to the outcome list.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
