# Data engineer review — Pick an Extractor per Field, Not per Fashion

**Would I finish it?** yes. It's a data contract post that happens to be about extraction, and the one-validation-box diagram got me to read to the end.
**Would I share it?** yes. I'd send it to the platform team that keeps getting "just send the whole doc to the model" requests.

## What lands
- "Notice that there is one validation box, not four. No method gets to skip it, including the rules." That's how I'd run dbt tests: the source doesn't matter, the contract applies to all of it.
- Quarantine "with the reason it was rejected" is a dead-letter table, and the post treats it like one.
- Shadow mode with document-by-document diffs is how we cut over any new pipeline. Good to see it here.
- Field-level metrics beat one F1 number. The access-grant example makes the point well.

## Where I got lost or rolled my eyes
- "keep source spans and method versions so you can replay how any value was produced." Replay needs the source document's version too. Tickets get edited. If I store only the span text and the method version, I can't rebuild the value after the ticket changes. I want a document hash or revision, plus offsets.
- `strings.Contains(doc, c.Span)` passes if the span shows up anywhere, even in the wrong sentence or quoted from another ticket. The post calls it "crude," but I'd like one line on what replaces it: offsets checked against a pinned document version.
- "Promotion is the decision that lets a candidate become graph state." Where do candidates sit before that? A staging table? Is promotion a batch merge or per record? This is the part my platform would actually run, and it gets no detail.
- "A useful version of that experiment builds the same graph from the same pages three ways..." This sentence comes out of nowhere. Is it the author's experiment? Someone else's? A link or a cut.

## Missing for me
- Schema evolution: when the contract goes from v3 to v4, do quarantined candidates get re-validated? Do promoted ones get re-checked or backfilled? Versioning is mentioned and then never used.
- Cost at volume: a rough per-field calls-per-day or dollars example would show what the cascade saves.
- Idempotency: if I re-run extraction on the same document, do I get duplicate candidates or an upsert keyed on (doc, field, method version)?

## Top 3 edits (ranked)
1. Add the source document version (hash or revision) to provenance in the cascade list and Guideline 4. Without it, "replay" isn't true.
2. Add two or three sentences on what happens to candidates and quarantine when the contract version changes.
3. Source or cut the spaCy/ontology/model experiment sentence, and say where candidates are stored before promotion.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
