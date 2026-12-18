---
title: Your Summary Remembers What You Deleted
subtitle: Derived context keeps its sources’ restrictions, and lineage is how you carry corrections and deletion through the system.
module: ch10.03-provenance-and-derived-context
mood: professor
scheduled: 2027-02-08
---

A customer asks you to delete a support ticket. You delete the row. Later, the support assistant quotes the damaged-order complaint back to a different support rep.

The ticket is gone. The summary someone generated from it is not. Neither is the fact another job extracted from that summary, or the embedding—the vector your search index uses to find the text—built from it. This is an invented scenario. The failure is that deleting the source did not reach the things made from it.

The previous post in this series argued that authorization should shape what each store may return before ranking or caching. This one follows admitted data into what gets made from it.

I want the same answer from a summarization job that I want from any data pipeline: what did you read, what did you change, and what else depends on this output?

My argument is simple: a summary of a restricted ticket is still restricted ticket content, just shorter. Every derived item needs a traceable path to its sources and restrictions at least as strict as those sources require.

## Shorter does not mean unrestricted

A **context item** is one unit of information an application supplies to a model, such as a ticket excerpt or an order record. **Derived context** is information made from other items: summaries, extracted facts, or a model conclusion saved for later use.

Call the derived item the **child** and its inputs the **parents**. A fact extracted from a summary is also a descendant of the summary’s parents. That second hop matters when the original ticket disappears.

There are several restrictions to preserve. **Purpose** is the job the data may be used for, such as resolving a support case or billing. **Retention** limits how long it may be kept. **Tenant** identifies the customer account it belongs to. Disclosure restrictions limit what may be revealed. Permission to read an item does not erase any of these.

Suppose a ticket permits support use, while an order permits both support and billing. Their summary cannot acquire billing permission just because one parent allows it. It must satisfy the restrictions of both parents and its intended use.

The same reasoning applies when a summary combines many inputs. More parents do not grant more permission. If their permitted purposes have nothing in common, I would keep that child out of usable context. Saved model conclusions need this check too; calling something “memory” does not exempt it from its inputs’ rules.

## Keep the path, not just the citation

**Provenance** records where an item came from and how it got here. **Lineage** records the relationships between sources, transformations, and their outputs. A source URL is useful, but it cannot tell you which source version was read, which authorization decision admitted it, or which summarizer produced the result.

For this failure, I need lineage at the context-item level: the ticket state selected, the operation and policy decision that permitted it, the transformation applied, and the item that reached the prompt. Recording that a summary job reads tickets does not identify which summary depends on the deleted ticket.

For each retrieved item, keep a stable source locator, source and retrieval versions, effective and retrieval times, the requesting identity and purpose scope, an authorization decision ID, and a fingerprint identifying the query or operation. For derived items, also record parent IDs, the transformation version, and the resulting item ID.

I would define effective time as when the recorded source state applies, and retrieval time as when the application fetched it. Keeping those distinct lets you inspect whether an answer used an older state rather than treating a recent fetch as proof of fresh data. Record which version of the code or prompt performed the transformation; changing the summarizer should leave a different trail.

Keep secrets and sensitive attributes out of broadly accessible lineage logs. An audit trail that copies the complaint everywhere has become another copy you must govern. Where raw content is unsafe to log, use hashes and keep the underlying evidence in a protected store.

A **tombstone** marks an item as removed or unusable while preserving metadata needed to trace it. In the example below, deleting the ticket marks both the summary and its extracted fact this way.

![A support-only ticket and an order feed a restricted summary; a parent-to-child lineage index connects deletion to the summary and its extracted fact.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.03-provenance-and-derived-context/diagram-1.png)

*Notice that billing permission does not carry over to the summary, and deletion follows lineage edges rather than table names.*

The diagram’s retention labels describe the example’s stored durations. They do not demonstrate expiry enforcement. I would carry the earliest applicable parent expiry into a child: making a summary must not restart the source’s retention clock.

## Put the rule where context enters

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.03-provenance-and-derived-context) stores invented items in memory. Its `Derive` method records parents and a transformation version, keeps only purposes every parent permits, and rejects parents from different tenants. A reverse index maps each parent to its children so deletion can find descendants.

Computing restrictions when writing the child is only half the job. The application must check them before the child enters context. Here is the example’s complete `Usable` method; `id` identifies the candidate item, and `tenant` and `purpose` describe the requested use:

```go
// Usable reports whether an item may enter context for a purpose.
func (s *Store) Usable(id, tenant, purpose string) bool {
	it, ok := s.items[id]
	if !ok || it.Tombstone || it.Tenant != tenant {
		return false
	}
	for _, p := range it.Purposes {
		if p == purpose {
			return true
		}
	}
	return false
}
```

An empty purpose intersection passes none of these checks. The example still stores that child, but `Usable` returns false for every purpose. The caller has to use this check; metadata sitting beside searchable text does not enforce itself.

The tests show that billing cannot use the combined summary, mixed tenants are rejected, and deleting the ticket clears and tombstones both the summary and its extracted fact. They also check that an auditor receives lineage metadata without content.

That is useful bookkeeping, with limits. The example takes the minimum retention duration but has no expiry timestamp or expiry check. It does not implement real authorization decisions, durable storage, search-index purges, or replay. I would not treat passing these tests as evidence that a deployed system has completed an erasure.

## Make deletion reach the answer

A tombstone in the item store does not remove a vector from a separate search index. The lineage path must drive removal or invalidation in the derived stores and indexes that can still supply context. The same requirement applies to a cache that can return the old summary.

For a summary with many parents, deleting one parent makes that existing summary a deletion target too. If I rebuild it, I would treat the replacement as a new derivation from the remaining authorized inputs, with restrictions checked again. Silently keeping the old text would preserve the original failure.

Corrections and revoked consent need this same path. Test the effect at context assembly, the step that gathers items into the model’s prompt: after the change, can the assistant still receive the obsolete or disallowed item? Finding descendants is necessary; preventing their continued use is the result that matters.

**Replay** means reconstructing the context supplied for a past request. It does not promise to reproduce the model’s answer. Versions, decision IDs, and transformations help explain the past assembly, but an old authorization decision is not permission to expose deleted or now-restricted evidence. Replay must respect the access, purpose, and retention rules that apply when it runs.

I would start with three checks:

- Check lineage completeness and flag orphaned items whose parents are missing or unrecorded.
- Check that deletion and correction reach every descendant and affected index.
- Check whether permitted replay reconstructs the recorded context, including after a summarizer change.

Lineage still is not proof. A source can be wrong, a summary can lose the sentence that mattered, and an authorization decision can be misconfigured. Traceability helps locate those failures. It does not replace checking the summary against its evidence.

## Guidelines

1. **Record parent IDs and transformation versions on every derived item.** Make the path back to the selected source state inspectable.
2. **Enforce inherited restrictions before context enters the prompt.** Test mixed tenants and purposes with no overlap.
3. **Preserve the source’s retention deadline.** Test that deriving a child does not restart the clock.
4. **Propagate deletion and correction through descendants and indexes.** Test a fact derived from a summary, not just the summary itself.
5. **Separate audit metadata from protected content.** Test an auditor who can inspect decisions but cannot read the underlying evidence.
6. **Replay only evidence the current rules permit.** Record enough metadata to explain an assembly without making logs an unrestricted copy of it.

If I cannot trace what a summary was made from, I cannot reliably correct it, delete it, or explain why it reached the model. The job is to carry the sources’ restrictions through every transformation and enforce them when the result is used. Next in the [context engineering series](https://substack.com/@soypetetech): why permission to read data still does not mean permission to use it for every job.
