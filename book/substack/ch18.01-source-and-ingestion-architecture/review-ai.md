# AI engineer review — The File Didn't Change. Who Can Read It Did.

**Would I finish it?** yes — stale ACLs in a RAG index are a real leak, and this is a clean telling of it.
**Would I share it?** yes — with whoever runs our indexer, after the code is fixed.

## What lands
- "It has no opinion about who's allowed to read it." Best explanation of content-hash skipping I've seen.
- Not trusting a partial listing.
- The picture admits Job 2 still leaks for 30 minutes. So does the text.

## Where I got lost or rolled my eyes
- `case strings.TrimSpace(d.Body) == "": return Quarantined` runs first, and "The last good text stays up." So if the export breaks *and* the document moves to HR in the same run, `decide` returns before it compares `Scope`. As shown, the old text stays searchable by support. That's the opening incident again, inside the fix.
- "**What processed it:** the versions of the parser and the schema." No embedding model. Change that and every digest, parser, and scope still matches, so this job says `Unchanged` while new query vectors search old document vectors.
- "check the current permission when someone searches" gets half a sentence. For access it's the real answer. An ACL copy in the index is always behind.

## Missing for me
- What `Rescoped` touches. One document is many chunks, and the search filter usually runs on chunk metadata. If only the parent row changes, support still finds the chunks.

## Top 3 edits (ranked)
1. Handle the combined case. Say that quarantining text must not hold back a permission change: apply the new readers to the last good copy, or hide it. Change `decide` to match, or state the gap right below the code.
2. Add the embedding model and chunking version to the "What processed it" bullet, with one sentence on why a change there forces a re-embed even though the text is identical.
3. In "A missing document is a question," add that a permission change has to reach every chunk, embedding, and summary, not just the document's row. In "Measure the gap," make the search-time permission check the recommendation for sensitive sources, not an aside.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
