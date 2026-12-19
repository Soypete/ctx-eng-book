---
title: The File Didn't Change. Who Can Read It Did.
subtitle: An ingestion job is finished when the index agrees with the source, not when the job exits without an error.
module: ch18.01-source-and-ingestion-architecture
mood: broken
scheduled: 2027-05-07
---

At 9:30, someone moves a document called `escalation-notes` from the support team to HR. They don't edit a word of it. They change who can read it.

At 10:00, the job that feeds the support assistant's search index runs. It compares the text with the copy it already has, finds no difference, skips the document, and reports `OK`.

At 10:05, the support assistant quotes it.

I made this incident up, but look at how reasonable each step is. Skipping unchanged text is what you'd want. It saves work. The job just had a narrow idea of what "unchanged" means.

![A timeline of one document. At 9:30 the source moves it from support to HR. At 10:00 a job that compares only the text skips it and reports OK, so at 10:05 support can still search it. A job that also compares readers updates it at 10:00.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch18.01-source-and-ingestion-architecture/visual-1.png)

*Same document, same 10:00 run. Only the second job looked at who can read it.*

**Ingestion** is the work of copying information from the systems that own it into a form your AI application can search. Those systems are the **sources**: the wiki, the order database, the policy folder. The search index is **derived data**, a copy you could throw away and rebuild.

The last post in my [context engineering series](https://substack.com/@soypetetech) was about grading the facts a program pulls out of text. This one starts the final stretch, where I put the pieces of the series together into a platform. It begins at the front door.

My argument: **ingestion is done when the index agrees with the source on everything you promised to track.** A finished job is only evidence that a program ran.

## Write down what has to match

You can't check a promise nobody made. So I want an **ingestion contract**: a list of the facts every indexed document must carry, so it can be compared with its source later.

For each document I'd record:

- **Where it came from:** the source, its ID there, and its version.
- **When we looked:** the time we observed that version.
- **What it said:** a **digest**, which is a short fingerprint computed from the text. Change the text and the digest changes.
- **What processed it:** the versions of the parser (the code that reads the file), the schema (the layout of the rows), and the embedding model (which turns text into numbers you can search by meaning). Change any of them and you rebuild, even if the text is identical.
- **Who it's for:** the tenant (the customer whose data this is) and who can read it.
- **How it ends:** when it must be deleted.
- **What happened:** the outcome of this run.

The job in my story compared one item from that list, the digest. A digest can tell you the text is the same. It has no opinion about who's allowed to read it.

## Four changes, one green job

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.01-source-and-ingestion-architecture) syncs five made-up documents at 9:00 and again at 10:00. Four of them change in between. Here's what the digest-only job does with each one:

| Change at the source | What the job did | Index at 10:05 |
|---|---|---|
| Price corrected | Updated it | Right |
| Promo deleted | Never noticed | Still searchable |
| Readers moved from support to HR | Skipped as unchanged | Still open to support |
| Export broke, text came out empty | Updated it | Serves an empty document |

One out of four, and the status says `OK`. The job did everything it was written to do.

The second job follows the contract. For each document it asks two questions and keeps the answers apart: what should happen to the text, and did the readers change? `d` is the document at the source, `rec` is the copy in the index, and `held` says whether we have a copy at all:

```go
func check(d Doc, rec Record, held bool) (text Outcome, readersMoved bool) {
	held = held && !rec.Gone
	readersMoved = held && (rec.Scope != d.Scope || rec.Tenant != d.Tenant)
	switch {
	case strings.TrimSpace(d.Body) == "":
		text = Quarantined // keep the last good text, if we have any
	case !held || rec.Digest != digest(d.Body) || rec.Pipeline != pipeline:
		text = Indexed
	default:
		text = Unchanged
	}
	return text, readersMoved
}
```

`Scope` is the group that can read the document. `Gone` marks a copy we already removed.

**Quarantined** means the new text is set aside and not published. The last good text stays up until a good export arrives, and the job reports `NEEDS ATTENTION` so someone goes looking for one. I like that the better job has the worse-looking status. It found a problem it couldn't fix, and it said so.

Quarantine holds back the text, never the permissions. Suppose one update moves a document to HR and breaks its export. A single list of cases would stop at "broken export," and support would keep reading the old text. That's the 9:30 bug again, inside the fix. Here the new readers still apply, and a test covers that exact case.

Run the job twice on the same input and the second run writes nothing, so a retry is safe. Some of the contract is still missing. The example has no deletion deadlines, and it stores the source's version without using it to reject an older copy that arrives late.

## A missing document is a question

Deletion isn't in that function, because a deleted document never shows up to be compared. You only notice it by listing everything the source has and looking for what's gone.

Be careful with that list. If the source times out halfway through, half your documents look deleted. The example removes a document only when the listing was complete. After a partial listing it removes nothing and asks for attention.

The example is simply told whether the listing finished. Yours has to find out. I'd follow the pages until the source says there are no more, and treat a sudden large drop in the count as partial, even if every request succeeded.

## Copies of copies

One document usually becomes several searchable things: chunks (smaller passages cut for search), an embedding for each chunk, maybe a summary. Search often checks permission on those, not on the original. So a reader change has to reach every one of them. Move the document to HR, forget the summary, and support still has the summary.

Each copy needs a pointer back to its source and version, so you can find it when something changes. The same goes for extra databases. Each one is another place that has to hear about the 9:30 change, so use the fewest that meet your needs.

## Measure the gap, not the job

The number I'd put on a dashboard is the time from a change at the source to the moment search reflects it. Track it separately for corrections, deletions, and permission changes, because they don't deserve the same patience.

In the example, the contract job fixes the permission change after 30 minutes. That beats never. It's also 30 minutes of the wrong people reading an HR document.

For sensitive sources, don't rely on the copy. Ask the source who can read each result at the moment someone searches, and drop what they can't. Syncing the readers makes the gap shorter. Checking at search time covers the gap that's left, and it costs an extra lookup per search. In the example at 9:45, before the next run, the index alone still offers `escalation-notes` to support. With the extra check, it doesn't.

And don't let the job grade itself. The example has a separate `drift` check that compares every chunk and summary in the index with the source and ignores the job's status. That check is what catches the three wrong documents behind the `OK`.

## Guidelines

1. **Write the contract before the pipeline.** For each source, list the fields the index must match, and include who can read it.
2. **Change permissions without changing text, then run your job.** If support can still find the document, you have this bug. Then break the export in the same run and check again.
3. **Delete only after a complete listing.** Know how your source says "that's everything." Test it by cutting a listing short and checking that nothing disappears.
4. **Quarantine the text, not the permissions.** New readers apply right away, and a job with a quarantined document should never report `OK`.
5. **Compare the index with the source in a separate check.** Include chunks and summaries. Don't use the job's own status as proof.
6. **Set a time limit per kind of change.** If an access change can't wait for the next run, check permission at search time.

The file didn't change, the job didn't fail, and the assistant still read something to the wrong people. I'd rather have a job that tells me what it couldn't sync than one that's always green.

Next in the [series](https://substack.com/@soypetetech): the index is right, and now something has to search it. I'll look at what a search should hand back besides a list of results.
