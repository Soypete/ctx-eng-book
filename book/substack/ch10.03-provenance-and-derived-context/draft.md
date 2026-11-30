---
title: Your Summary Remembers What You Deleted
module: ch10.03-provenance-and-derived-context
scheduled: 2027-02-08
mood: professor
---

A customer asks you to delete a support ticket. You delete the row. A week later, the support assistant quotes the damaged-order complaint back to a different support rep, word for word.

The ticket is gone. The summary someone generated from it is not. Neither is the fact a second job pulled out of that summary, or the embedding (the vector your search index uses to find the text) built from either one. This is an invented scenario, but every piece of it is ordinary pipeline behavior. Nothing broke. The system simply had no way to know which things were made from the thing you deleted.

This post is part of my [context engineering series](https://substack.com/@soypetetech). Last time I argued that authorization has to shape which records each store is even allowed to return, before ranking or caching gets a vote. That keeps unauthorized data out of the prompt. This post is about what happens after the authorized data gets in, gets transformed, and outlives the decision that let it in.

My argument: every piece of context needs a traceable chain back to its sources, and anything derived from those sources keeps their restrictions. A citation string is not enough.

## Derived context is still that data

A **context item** is one unit of information your application puts in front of a model: a ticket excerpt, an order record, a retrieved document chunk. Some items come straight from a source system. Others are **derived context**: summaries, extracted facts, resolved entities, graph edges, even a model's earlier conclusion that you saved for later.

Teams tend to treat derived items as new data. A summary feels like the pipeline's own output, so it lands in whatever store is convenient, with whatever access rules that store happens to have. That is how a ticket restricted to support work ends up in an index that the billing assistant can search.

Three kinds of restriction carry the rest of the post:

- **Purpose**: the job an item may be used for, such as `resolve_support_case` or `billing`. Reading permission and permitted use are different things.
- **Retention**: how long you may keep the item.
- **Tenant**: the customer account an item belongs to in a multi-customer system.

Call a derived item the **child** and the items it was made from its **parents**. A summary of a restricted ticket is still restricted ticket content, just shorter. Derivation does not shed purpose, retention, tenant, or disclosure restrictions. When a child has two parents with different rules, it needs a rule at least as strict as both, then narrowed further if its intended use requires it.

## Provenance is a chain, not a link

**Provenance** is the record of where a context item came from and how it got here. Most systems stop at a source URL. A URL tells you where something lives. It does not tell you which version you read, which policy decision allowed it, which code transformed it, or what was built from it later.

To debug a context failure, you need to reconstruct the whole path: the source state that was selected, the query and authorization decision that admitted it, the transformation applied, and the item that finally reached the prompt. I call the stored version of that path **lineage**. For a derived item, a minimal lineage record looks like this:

```json
{
  "item_id": "ctx-44",
  "kind": "summary",
  "parents": ["ticket:18#p4", "order:91@v7"],
  "transform": "support-summary-v3",
  "policy_decision": "authz-771",
  "purpose": "resolve_support_case",
  "effective_at": "2026-08-06T12:00:00Z"
}
```

`transform` is the version of the code or prompt that produced the item, so a new summarizer leaves a different trail than the old one. `policy_decision` points at the authorization decision instead of copying its reasoning into every log line. For retrieved items I would also keep source and retrieval versions, retrieval time, and a fingerprint of the query. Keep secrets and sensitive attributes out of that record; lineage that leaks the data it describes has made your audit logs the new problem.

When a source is deleted, each descendant gets a **tombstone**: a marker that says "this existed and was removed," so later jobs and lineage queries can tell a deleted item from one that never existed.

![Two sources with different rules feed one summary; the summary keeps the stricter rule, and deleting the ticket reaches every descendant through the lineage index.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.03-provenance-and-derived-context/diagram-1.png)

*Notice that billing access to the order does not carry over to the summary, and the deletion follows lineage edges, not table names.*

## Make inheritance executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.03-provenance-and-derived-context) keeps context items in memory with a reverse index from each parent to its children. All data is invented. When it derives a new item, a loop over the parents does the inheritance. Here `p` is the current parent and `child` is the new item:

```go
// Inherit from the first parent, then only ever narrow.
if i == 0 {
	child.Tenant, child.Purposes, child.Retention = p.Tenant, p.Purposes, p.Retention
	continue
}
if p.Tenant != child.Tenant {
	return nil, ErrMixedTenants // no rule makes this child safe for both
}
child.Purposes = intersect(child.Purposes, p.Purposes) // narrow, never widen
child.Retention = min(child.Retention, p.Retention)
```

The tests check the cases I would want before trusting a pipeline like this. A summary of a support-only ticket and a support-and-billing order is usable only for support, and only for 30 days. Parents from two tenants are rejected outright. Deleting the ticket tombstones the summary *and* the fact extracted from the summary. And an auditor's view returns parents and transform versions with no content.

The example does not purge a real search index, hash protected evidence, or replay anything. It shows the bookkeeping, which is the part teams skip.

## Design for replay and deletion

Two operations decide whether lineage is worth the storage: replay and deletion.

**Replay** means rebuilding the exact context a past request put in front of the model, when policy permits, so you can explain a bad answer. That requires deterministic metadata: versions, decision IDs, transforms. It does not require logging every payload. Where raw content is unsafe to log, store hashes and keep the evidence in a protected store with its own access rules.

**Deletion** means corrections, revoked consent, and erasure requests reach every descendant: summaries, extracted facts, graph edges, index entries, caches. Without a parent-to-child index, you are grepping for ticket text in a vector store and hoping. With one, you walk the graph.

The tests I would write before shipping: a child with several parents, a deleted source, a change in consent, a corrected record, a new summarizer version, and an auditor who may inspect decision metadata but not the content behind it. The numbers I would track: how many items have complete lineage, how many orphaned items exist (derived items whose parents are missing or unrecorded), how often replay succeeds, whether deletions reach every descendant, and how many model claims have no evidence path at all.

## Lineage is not proof

One caution. Lineage tells you where something came from. It does not tell you it is right. The source can be wrong. The summarizer can drop the one sentence that mattered. The authorization decision can be misconfigured. Provenance makes those failures traceable; it does not prevent them. You still need semantic validation, authorization, and judgment about source quality.

## Guidelines

1. **Record parents and transform version on every derived item.** A summary without parents cannot be corrected or deleted on purpose.
2. **Compute a child's restrictions from all its parents.** Test that purposes only narrow and retention takes the shortest parent.
3. **Reject derivations that cross tenants.** Fail the job rather than invent a rule that fits neither customer.
4. **Keep a parent-to-child lineage index.** Test that deleting a source tombstones grandchildren, not just children.
5. **Log decision IDs and hashes, not payloads.** Give auditors lineage metadata without the content behind it.
6. **Measure lineage completeness and orphaned items.** An item with no evidence path is a claim you cannot defend.

If you can't say what a context item was made from, you can't delete it, correct it, or explain it. Provenance makes derived context something you can govern instead of something that just accumulates. Next in the [series](https://substack.com/@soypetetech): data the assistant was allowed to read can still be used for the wrong job, and read permission alone doesn't stop that.
