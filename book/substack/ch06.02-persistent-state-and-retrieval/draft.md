---
title: Your Search Index Is Not the Source of Truth
module: ch06.02-persistent-state-and-retrieval
scheduled: 2026-12-07
mood: professor
---

The account record was corrected. The assistant still retrieves the old version from a search index. Both systems are working exactly as configured.

This is an invented example of a consistency gap: one representation has changed while another has not. Calling the combined system “memory” does not make the gap disappear. We have to decide which copy is allowed to support which decision.

The previous post in my [context engineering series](https://substack.com/@soypetetech) separated model inputs from durable application state. Here is the architectural consequence: **persistent state needs an explicit source of truth, a governed write path, and a read path that knows when a derived copy is insufficient.**

Here, persistent state means records kept outside a model call. A source of truth is the authoritative record for a fact; the read path selects it, and the write path changes it.

I would start there before choosing a database. “Put memory in a vector store” names a representation for similarity search. It does not tell me how a correction takes effect, how access is revoked, or what happens when an old result outranks the new one.

## Start with the read you need

An **access pattern** is a concrete operation the application must support, such as fetching a current preference by user ID or finding prior support cases related to a question. Those operations have different requirements.

A current preference needs a defined authority and update rule. Similar historical cases need useful discovery within permitted scope. A workflow checkpoint needs recovery semantics: after a crash, the application must know what committed. None of those requirements follows automatically from a label like “long-term memory.”

Authority is specific to a fact, rather than a property of every record in a store. A **derived index** is a searchable representation built from other records. A candidate is a possible match that still needs eligibility checks. It can accelerate finding candidates while lagging behind corrections and deletions.

For a support assistant, I would fetch current policy by its authoritative key while searching historical cases for examples. The cases may explain how something happened before. They should not replace today's rule merely because their wording matches the question better.

This is not a demand that every query synchronously inspect every database. It is a demand to state the consistency requirement. A historical summary may tolerate delay. A decision that depends on current permission cannot silently inherit that same tolerance.

## The write path is part of the contract

A **proposed state change** is information offered for persistence before the application accepts it. Model-generated summaries and extracted preferences belong in that category. They can merge identities, remove exceptions, or preserve instructions that were never authorized as policy.

Validate the proposed record's scope, source, shape, and intended authority. Preserve source references when deriving a fact. Make duplicate ingestion identifiable, and define how a later correction supersedes the earlier version.

Then name each derived representation: index, cache, summary, or projection. A **projection** is state computed from underlying records or events. Give it a version and a rebuild path. If an extraction bug produced bad preferences, you need to know which artifacts to repair, not just which prompt to edit next time.

Deletion requires the same inventory. Removing the canonical row does not by itself remove cached context fragments or indexed text. Define how those copies are invalidated and what the read path does while cleanup is incomplete.

![A validated write reaches the authoritative store and a derived index; scoped candidates are checked against current records before context assembly.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch06.02-persistent-state-and-retrieval/diagram-1.png)

*Notice that candidate discovery returns to current authority before a record becomes eligible context.*

## Exercise the stale-copy boundary

The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.02-persistent-state-and-retrieval) uses SQLite tables for canonical records and a deliberately stale candidate index. It uses exact topic matches to keep the example focused; it does not implement vector search or evaluate ranking quality.

A tenant is an organization or workspace boundary. The caller's permitted tenant and user scope are supplied by the application. Candidate generation applies that scope before producing candidates. The query then joins candidates back to current source records and requires the indexed version to match the source version:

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

Here, `allowed` is a small fixture standing in for current access policy. It is not a general authorization system. The row limit is a demonstration budget, not a recommended production setting.

The tests follow one record through creation, indexing, correction, reindexing, revocation, deletion, and rebuild. An outdated index entry is excluded after correction. The new version becomes eligible only after reindexing. Revoked or deleted source records stay excluded even while the old candidate row remains present.

That design chooses temporary absence over stale output. It can miss a newly created or changed record until indexing catches up. A production task requiring complete current results would need an authoritative lookup or another explicit recovery path. Excluding stale candidates does not prove that retrieval found everything it needed.

The example checks both candidate scope and current source state, but it does not solve distributed races. In a multi-service system, a permission or record can change after validation. Bind consequential execution to current policy at the action boundary rather than treating previously assembled context as lasting permission.

## Test the lifetime, not one successful query

**A state trajectory** is the sequence of changes a record and its representations undergo. Testing that sequence catches failures that a single successful read cannot.

Start with a valid record. Deliver its write twice. Correct it. Delay indexing. Revoke access. Delete it. Rebuild derived data. Recover from an interrupted job. For each step, specify what may be returned and which omissions must be visible.

[Orogat and Mansour's governed evolving memory framing](https://arxiv.org/abs/2605.26252) puts state evolution at the center of correctness. My practical application is to make revision and forgetting first-class test scenarios, not maintenance tasks we assume will eventually work.

Measure acceptance and rejection on writes, index lag, stale-result exclusions, authorized retrieval coverage, and deletion propagation. Also record what context assembly omitted for budget reasons. A record can survive every database check and still never reach the model.

Keep these measures attached to task requirements. An empty optional history is different from an unavailable required policy. The application should know which condition occurred and whether it can proceed, rather than asking the model to guess from a shorter prompt.

## Guidelines

1. **Write access patterns before selecting storage.** Name the owner, current authority, consistency requirement, and recovery path for each value.
2. **Validate memory writes as proposed changes.** Test duplicate input, wrong scope, and a correction that supersedes an older version.
3. **Apply authorization during candidate generation.** Test that another tenant's records never enter the candidate set.
4. **Revalidate authoritative state when the task requires it.** Exercise stale versions, revoked access, and deletion while derived copies remain.
5. **Specify what happens when freshness costs coverage.** Test whether the task pauses, performs an authoritative lookup, or proceeds with labeled absence.
6. **Test rebuilds and deletion propagation.** Verify that rebuilding an index does not resurrect records the application has withdrawn.

A useful index helps find evidence. A reliable state system also knows when that evidence stopped being eligible. Next in the [series](https://substack.com/@soypetetech), I'll separate user, session, and workflow state so a temporary conversation choice cannot quietly become a permanent setting or an execution receipt.
