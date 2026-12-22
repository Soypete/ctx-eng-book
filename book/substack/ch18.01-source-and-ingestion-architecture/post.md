---
title: The File Didn't Change. Who Can Read It Did.
subtitle: Check what search returns after a permission change, especially when the next ingestion job reports success.
module: ch18.01-source-and-ingestion-architecture
mood: broken
scheduled: 2027-05-07
---

At 9:30, someone moves `escalation-notes` from support to HR. They change who can read it without editing a word. At 10:05, the support assistant quotes it.

My first question would be, “Did the 10:00 job run?”

It did. It compared the text with the copy in the assistant's search index, found no difference, skipped the document and reported `OK`.

I'd have written that optimization. Why pay to process the same text again? The part I'd want back is the line where I decided I was done with the document.

![A timeline of one document. At 9:30 the source moves it from support to HR. At 10:00 a job that compares only the text skips it and reports OK, so at 10:05 support can still search it. A job that also compares readers updates it at 10:00.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch18.01-source-and-ingestion-architecture/visual-1.png)

*Look at how long support can read the document in each row, starting at 9:30.*

The incident and clock times are invented.

In the last post in my [context engineering series](https://substack.com/@soypetetech), I wanted the original sentence beside every claim we graded. Let's follow that sentence into search. Which copy did we get, and who can still see it?

## What did we promise to keep in sync?

A **source** is the system that owns the information, like the team wiki. **Ingestion** is the work of reading from that source and turning what we find into something the application can search. The search index is **derived data**, a copy we can rebuild from the source.

I want an **ingestion contract**, a written agreement about what the index has to keep in sync with the source and how we'll check it. Here's what I'd record for each document.

- **Identity and history.** Keep the source name, the document's ID there, its version and the time we saw that version.
- **Content.** Keep a **digest**, a short fingerprint computed from the text, so we can tell when the text changes.
- **Processing.** Record the versions of the parser that reads the file, the schema that defines the layout of the rows and the embedding model that turns text into numbers for search by meaning.
- **Access.** Record the tenant, meaning the customer whose data this is, and the group allowed to read it.
- **Lifecycle.** Record when the document must be deleted and what the job did with it on this run.

Change the parser, schema or embedding model and I want the job to rebuild the affected rows even if every word is identical.

The 10:00 job already had the readers on file. It just compared the digest. A digest has no opinion about who's allowed to read a document.

## Four changes, one green job

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch18.01-source-and-ingestion-architecture) runs two jobs against the same five made-up documents at 9:00 and again at 10:00. Four documents change between runs. Here's how the job that compares only the digest handles them.

| Change at the source | What the job did | Index at 10:05 |
|---|---|---|
| Price corrected | Updated it | Right |
| Promo deleted | Never noticed | Still searchable |
| Readers moved from support to HR | Skipped as unchanged | Still open to support |
| Export broke, text came out empty | Updated it | Serves an empty document |

One out of four, and the status says `OK`. The job very efficiently replaced a perfectly readable warranty with nothing.

The second job asks two questions. What should I do with the text? Did the readers change?

In `check`, `d` is the source document, `rec` is the indexed copy and `held` says whether we found a copy. `Gone` marks a copy we already removed. `Scope` is the group that can read it. `pipeline` holds the current processing versions.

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

**Quarantined** means the job sets the empty export aside. It keeps the last good text available, reports `NEEDS ATTENTION` and clears the problem when a good export arrives. I like that the better job has the worse-looking status.

But available to whom?

Suppose the document moves to HR and its export breaks in the same run. If the function returns as soon as it sees empty text, support keeps reading the last good copy. That's the opening bug again, inside the fix.

Look at where `readersMoved` gets set. It's already decided before the code looks at the body. The caller gets both answers and applies the new readers to the last good text. There's a test for that exact combination.

Run the job again with the same inputs and it writes nothing. That's useful when you need to retry. The example leaves out deletion deadlines, and although it records the source version, it doesn't use that version to reject an older copy that arrives late.

## The document that never reaches `check`

How do you compare a document the source quit sending you?

To find the deletion, compare the documents in the index with a complete listing from the source. Emphasis on *complete*. If the source times out halfway through, half your documents look deleted.

The example takes the caller's word for whether the listing finished. In a real job I'd follow the pages until the source explicitly says there are no more. I'd also treat a sudden large drop in the document count as a partial listing, even if every request succeeded. On a partial listing, the job removes nothing and asks for attention.

## Try searching at 9:45

A document can turn into **chunks**, smaller passages cut for search, an embedding for each chunk and a summary. Each searchable copy needs a link to the source document and version. A reader change has to reach all of them. Forget the summary and support can still read the summary.

The Go example gives each document a chunk and a summary. A separate function called `drift` compares the index with the source, checking the readers on every chunk and summary. It ignores the job's status. That's how we find the three wrong documents behind the `OK`.

Now go back to 9:45. Neither job has run since 9:00. Both indexes still offer `escalation-notes` to support. The better job updates the readers at 10:00, 30 minutes after the move. That's 30 minutes of access support should have lost at 9:30.

**For sensitive sources, check permissions when someone searches.** Ask the source whether the person can still read each result and drop anything they can't read before the assistant sees it. That costs an extra lookup per search. In the example, turning on that check at 9:45 keeps `escalation-notes` out of support's results.

I'd put the time from a source change to the moment search reflects it on my dashboard. Track corrections, deletions and permission changes separately. How long I'm willing to wait for a price correction tells you very little about how long I'm willing to let support read an HR document.

## Guidelines

1. **Write the ingestion contract.** Name the owner and the fields you'll compare for each source.
2. **Change readers without touching the text.** Repeat the test with a broken export and verify who can read the last good copy. A job with a quarantined document should never report `OK`.
3. **Change the embedding model.** Verify that unchanged documents get rebuilt.
4. **Interrupt a listing.** Check that the job reports the problem and removes nothing.
5. **Compare searchable copies with the source independently.** Include every chunk and summary.
6. **Set a time limit for each kind of change.** Test sensitive searches between runs against current permissions.

I'd keep the optimization. Skip the expensive work when the text and processing versions match. Keep the permission check independent so it runs even when you skip the text.

Next in the [series](https://substack.com/@soypetetech), I'll look at what search should hand back to the application besides a list of results.
