# Data engineer review — The File Didn't Change. Who Can Read It Did.

**Would I finish it?** yes — this one is about my job, and it's mostly right.
**Would I share it?** yes — with my whole team, and with the people asking us to "just index the wiki."

## What lands
- Permission drift as the opening failure. Content hashes miss it, and plenty of sync jobs rely on them.
- "If the source times out halfway through, half your documents look deleted." Somebody here has actually operated a pipeline.
- "I like that the better job has the worse-looking status."
- Measuring source-to-search lag by kind of change.

## Where I got lost or rolled my eyes
- `case strings.TrimSpace(d.Body) == "": return Quarantined` runs first, and "the last good text stays up." If the same update also moved the document to HR, quarantine wins and support keeps reading the old text. That's the opening incident again, inside the fix.
- "The second job follows the contract." The contract lists source version, schema version, and a deletion deadline. `decide` compares text, parser, readers, and tenant. You admit deadlines are missing, but not the other two.
- "Each one needs a pointer back to its source and version." This is only about deletes and rebuilds. A permission change has to reach every chunk, embedding, and summary too, and that's where I'd expect it to get lost.

## Missing for me
- How the job knows a listing was "complete." A source that returns page one with a success code looks complete.

## Top 3 edits (ranked)
1. Deal with a broken export that also changes readers. Either apply the reader change before quarantining the text, or add a sentence under the code saying quarantine holds back the *text* only and access changes must still go through.
2. In the derived-data paragraph, say a reader change must update every chunk, embedding, and summary, and that the `drift` check should look at those as well as the parent document.
3. Say how to tell a listing finished: follow pages to an explicit end marker, and treat a sudden large drop in document count as partial.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
