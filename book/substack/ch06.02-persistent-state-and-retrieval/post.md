---
title: Your Search Index Is Not the Source of Truth
subtitle: Persistent state needs an authoritative record, governed writes, and a retrieval path that knows when search is insufficient.
module: ch06.02-persistent-state-and-retrieval
mood: professor
scheduled: 2026-12-07
---

The account record was corrected. The assistant still retrieves the old version from a search index. Both systems are working exactly as configured.

This is an invented example of a consistency gap: one representation has changed while another has not. Calling the combined system “memory” does not make the gap disappear.

The previous post in my [context engineering series](https://substack.com/@soypetetech) separated model inputs from durable application state. Persistent state means records kept outside a model call. A source of truth is the authoritative record for a fact; the write path changes it, and the read path selects what the application uses.

Here is the architectural consequence: **persistent state needs an explicit source of truth, a governed write path, and a read path that knows when a derived copy is insufficient.**

“Put memory in a vector store” names a representation for similarity search. It does not tell me how a correction takes effect or when an old result must stop reaching the model.

## Start with the decision, then the lookup

An **access pattern** is a concrete operation the application must support. Fetching the current refund policy and finding similar historical support cases are different operations, even when their results share a prompt.

Authority belongs to a fact, not automatically to everything in a database. A **derived index** is a searchable representation built from other records. Its results are candidates: possible matches that still need eligibility checks. An index can help discover evidence while lagging behind corrections and deletions.

For a support assistant, I would fetch current refund policy by its versioned key from the authoritative policy store. I would search historical cases for examples. The application code that selects material for the model—context assembly—should label which is binding policy and which is historical evidence.

That choice also defines failure behavior. Required policy gets an authoritative lookup regardless of whether search returns anything. If the application cannot obtain a current, permitted policy, I would pause the policy-dependent decision. An old support case cannot fill that hole.

Optional history can be absent while the task proceeds with a clear indication that no usable history was supplied. But a lookup by a known policy key cannot recover unknown cases that search never discovered. If the task requires complete current results, it needs a read path designed for that requirement; retrying similarity search is not a completeness guarantee.

## Govern what becomes durable

A model-generated summary or extracted preference is a **proposed state change**: information offered for persistence before the application accepts it. It can merge identities, discard exceptions, or preserve instructions that were never authorized as policy.

Validate the record's shape, owner, permitted scope, and intended authority. Preserve provenance—the source references explaining where a derived claim came from. Make repeated delivery produce the same intended change, and define how a correction supersedes the previous record. Higher-authority records need stronger approval than unverified notes.

For derived copies, I would keep distinct identifiers for the source revision, transformation version, and index generation. The source revision identifies the evidence used. The transformation version identifies the extraction logic, so a bug fix can rebuild affected artifacts. The index generation identifies which built representation served a query. Matching the source revision alone does not establish that extraction logic was correct.

I would keep indexing time and deletion status alongside those identifiers. These are proposed implementation choices for traceable versioning and recovery, not fields implemented by the small example below.

Deletion needs a rebuild rule too. Consider a correction followed by deletion, then a delayed replay of the older update. I would require replay to check current authoritative state before recreating a derived copy. Otherwise, rebuilding becomes a very efficient way to bring withdrawn content back. Define what reads may return while deletion is still propagating through indexes and cached copies.

![Validated writes reach authoritative records; scoped search candidates are checked against current versions and eligibility before becoming context.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch06.02-persistent-state-and-retrieval/diagram-1.png)

*Notice that candidate discovery returns to current authority before a record becomes eligible context.*

## Make the stale-copy boundary executable

The [full Python example and tests](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.02-persistent-state-and-retrieval) use SQLite tables for authoritative records and a deliberately stale candidate index. Candidates match an exact topic; this demonstrates lifecycle checks, not vector search or ranking quality.

A tenant is an organization or workspace boundary. The application supplies trusted tenant and user scope, which restricts candidate discovery. That is a coarse boundary, not the complete authorization decision. The query below also checks current source eligibility: `allowed` stands in for current access policy, and `deleted` marks a withdrawn record.

This excerpt from `example.py` returns the authoritative body only when its version matches the indexed source version:

```sql
SELECT s.id, s.body, s.version
FROM candidate_index i
JOIN source_records s ON s.id = i.source_id
WHERE i.tenant = ? AND i.user_id = ? AND i.topic = ?
  AND s.tenant = i.tenant AND s.user_id = i.user_id
  AND s.version = i.source_version
  AND s.deleted = 0 AND s.allowed = 1
ORDER BY s.id
LIMIT 5;
```

The row limit is a demonstration budget, not a production recommendation. The tests correct a record while leaving its index entry stale: retrieval excludes it until reindexing. Revocation excludes it even while the candidate remains. Deletion is tested separately from denial in `test_example.py`:

```python
        # Exercise deletion independently of denial.
        db.execute("UPDATE source_records SET allowed=1 WHERE id='a'")
        delete(db)
        self.assertEqual(retrieve(db, *scope), [])
```

That design chooses temporary absence over stale output. It can also miss a new record entirely until indexing catches up. Rejecting stale candidates does not establish complete retrieval.

With a separate search service and database, I would translate the join into a bounded batch: discover candidate IDs within enforced scope, fetch their current authoritative records, check versions and permission, then apply the context budget. Set a maximum candidate fetch and retry allowance so rejection cannot cause unbounded searching. This adds a database round trip and may leave fewer usable results than requested.

Current access checks still belong at the storage boundary; stale access metadata in a remote index is insufficient. And this SQLite example does not solve distributed races: permission can change after retrieval. Recheck current policy when executing a consequential action. Previously assembled context is not lasting permission.

## Give an empty result a meaning

The displayed query returns accepted rows. It cannot tell a handler whether an empty result means no candidates or candidates rejected as stale, deleted, or unauthorized. I would add a separate diagnostic path, with access restricted to authorized operators.

My proposed response envelope would separate eligible records, task status, and a restricted diagnostic reference. Model-visible task status could say “optional history unavailable” or “required policy unavailable.” Operator diagnostics would distinguish no candidates, stale exclusions, access denials, and budget omissions. Forbidden record contents and rejection details would stay out of the model's context.

Even “no candidates” means only that discovery returned nothing. It does not prove that no relevant authoritative records exist. The required-policy lookup therefore runs independently of that diagnostic, rather than waiting for a stale-candidate signal that might never arrive.

A **state trajectory** is the sequence of changes a record and its copies undergo. [Orogat and Mansour's governed evolving memory framing](https://arxiv.org/abs/2605.26252) makes that evolution central to correctness. My practical application is to test creation, duplicate delivery, correction, delayed indexing, revocation, deletion, rebuild, and replay, checking both returned evidence and the diagnostic trace.

Make the measurements concrete. I would measure index lag from an authoritative revision's commit until that revision becomes searchable, keeping pending revisions visible. For authorized retrieval coverage, use a known set of relevant, permitted records and measure how many retrieval returns. Include newly created records missing from the index; counting surviving candidates cannot reveal those omissions. Record context-budget exclusions separately, because eligible evidence can still be left out of the prompt.

## Guidelines

1. **Name authority for each access pattern.** Specify the owner, consistency requirement, and behavior when the required record is unavailable.
2. **Validate proposed writes.** Test wrong scope, duplicate delivery, and corrections; preserve source references and transformation versions.
3. **Enforce scope before discovery and current permission before use.** Test another tenant's records and revoked access with stale index entries present.
4. **Fetch required policy independently of search.** Pause the dependent decision when current, permitted policy is unavailable.
5. **Separate safe absence from restricted diagnostics.** Test empty discovery, stale exclusions, and budget omissions without exposing forbidden content.
6. **Test coverage and recovery across record changes.** Include unindexed records and verify that deletion survives rebuild and delayed replay.

A useful index helps find evidence. A reliable state system also knows when that evidence stopped being eligible and what the application must do next. Next in the [series](https://substack.com/@soypetetech), I'll separate user, session, and workflow state so a temporary conversation choice cannot quietly become a permanent setting or an execution receipt.
