# Full-stack engineer review — The File Didn't Change. Who Can Read It Did.

**Would I finish it?** yes — I've written the hash-and-skip job, and it has this bug.
**Would I share it?** yes — with whoever owns our search sync, today.

## What lands
- The four-row table. One of four right, and the status is `OK`.
- "After a partial listing it removes nothing and asks for attention." That's a production lesson.
- The picture is honest that the better job also leaks from 9:30 to 10:00.

## Where I got lost or rolled my eyes
- "don't overwrite good text with a broken export." This case comes first in `decide`, before the `Scope` check. If a document moves to HR *and* its export comes out empty in the same run, the job returns `Quarantined`, and "the last good text stays up." Up for whom? As written, still for support. That's the opening incident again, inside the fixed version.
- "or check the current permission when someone searches." This is the fix I'd reach for first, since I already do authorization per request. It gets half a sentence near the end, so the post reads as if a better sync job solves access.
- "This is usually where somebody draws six databases on a whiteboard." The store list interrupts a tight post about one bug. I skimmed it.

## Missing for me
- What happens to a quarantined document next. Who looks at it, and what clears it?
- What checking at search time looks like, even in two sentences.

## Top 3 edits (ranked)
1. Deal with the empty-and-moved document. Either apply reader changes before quarantining the text, or say under the code that a quarantined document must still take the new readers (or be hidden until it's fixed). If the example changes, add that case to its tests.
2. Move the search-time permission check into its own short paragraph in "Measure the gap." Say that syncing readers narrows the window, checking at search closes most of it, and the cost is an extra lookup per search.
3. Cut the store list to its last two sentences: each store is another copy that has to hear about the 9:30 change, so use the fewest that meet your needs.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
