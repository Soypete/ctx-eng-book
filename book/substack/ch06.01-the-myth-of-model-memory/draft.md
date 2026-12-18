---
title: The Model Forgot Is Not a Diagnosis
module: ch06.01-the-myth-of-model-memory
scheduled: 2026-12-04
mood: confused
---

The assistant uses a customer's old communication preference. Someone adds “remember the latest preference” to the prompt. Nobody checks which record the application actually supplied.

This is an invented support scenario, but the debugging mistake is specific. “The model forgot” collapses a whole data path into a personality flaw. I want a diagnosis that points to something we can inspect, correct, and test.

In the previous post in my [context engineering series](https://substack.com/@soypetetech), tool traces were evidence about an execution. Retaining those traces does not automatically turn them into reliable knowledge for the next one. Continuity needs a system that decides what to keep, what it means, and when it may be used.

My argument is straightforward: **apparent memory across model calls is an application-state problem before it is a prompt problem.** That does not excuse a model that receives good evidence and uses it badly. It gives us a way to distinguish that failure from everything that happened upstream.

## Name the three things called memory

**Parameters** are the numerical values learned during model training or later weight updates. They encode patterns, but they are not an inspectable transaction log for an individual customer's settings.

**Invocation context** is the working input supplied for one model call: instructions, messages, selected records, and other supported inputs. Something being present in that working set does not mean it has been stored durably.

**Durable state** is data retained outside the model so the application can use it later. That includes account settings, source events, workflow checkpoints, and derived summaries. Each needs an owner and a lifecycle.

A service may cache computation or retain conversation history. That is still a system with a storage boundary; it is not a reason to skip naming the boundary. Ordinary inference does not itself provide a per-user database with correction, access control, and deletion semantics.

If a preference seems to survive a fresh conversation, ask which component reintroduced it. An account database? A conversation store? A retrieved summary? The answer determines where to investigate stale or incorrect values.

## Follow one preference through the system

Suppose a fictional customer changes their preferred channel from email to an in-app message. The application must capture the change, bind it to the right identity, validate the source, commit it, and later select the effective value.

**Provenance** records where a value came from. **Effective time** records when a value is meant to apply. Neither is the same as the time a search index happened to ingest it.

A tenant is the organization or workspace boundary within which a user is acting. A current preference might therefore include a user ID, tenant ID, channel, source event, effective time, and version. The read path must enforce those boundaries before choosing a value.

Then more things can go wrong. The write may fail. A derived search index, a searchable copy built from source records, may lag behind it. The application may retrieve the correct record but omit it from the bounded input sent to the model. The model may receive it and still answer incorrectly.

Those failures require different fixes. Increasing retrieval depth cannot repair a write that never committed. A better summary cannot authorize a forbidden read. A new database will not guarantee that the model uses the supplied preference correctly.

![A preference moves from source event through validated durable state and scoped selection into invocation context; the answer is checked separately.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch06.01-the-myth-of-model-memory/diagram-1.png)

*Notice that storage, selection, context inclusion, and model use are separate checkpoints.*

## Prove the record survives, then prove it changes

The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.01-the-myth-of-model-memory) stores invented preferences in SQLite, a local database, using a temporary file. It closes and reopens the database connection before reading, so the demonstration does not depend on a model conversation or a Python object remaining in memory.

The example uses a trusted tenant-and-user scope supplied by the test application. A versioned write rejects a stale update. The read selects the current row by that scope and includes its source reference:

```python
# Scope is supplied by the authenticated application, not generated text.
row = db.execute(
    """SELECT channel, source_event, version FROM preferences
       WHERE tenant = ? AND user_id = ?""",
    (scope.tenant, scope.user_id),
).fetchone()
return None if row is None else dict(row)
```

Run the example to see the initial preference, its replacement, and absence after deletion. The tests also cover a different tenant, a different user, and an outdated writer trying to overwrite a newer version. The values are fixtures, not claims about an actual customer's behavior.

This is deliberately smaller than a memory platform. The scope object stands in for authentication and authorization; the example does not authenticate users. It does not include a search index, backups, or a model. It proves persistence across connection reopen, scoped selection, revision, and deletion in this local store. It cannot prove production durability or correct model use.

That small proof is still useful. It makes the question “did we retain and retrieve the intended record?” answerable without sending another prompt.

## A message is evidence, not automatically a setting

A customer saying “email is annoying today” is an event. It may support a preference proposal. It is not automatically an approved account-setting change.

I find three representation labels useful here. **Episodic state** records what happened, including source observations and outcomes. **Semantic state** records a fact or interpretation the system treats as currently applicable. **Procedural state** records how a task is allowed to proceed, including preconditions and stopping rules.

These labels describe meaning. They do not prescribe a database product. A relational row can hold a preference; an event log can hold its evidence. A graph can help when the access pattern requires relationship traversal, but calling something memory does not establish that requirement.

Promotion between representations needs rules. A summary should retain links to the source it compresses. A user statement should not silently override an authoritative policy. A successful retry in one execution should not become a universal retry procedure.

[Orogat and Mansour's work on governed evolving memory](https://arxiv.org/abs/2605.26252) frames correctness around how state changes over time, including ingestion, revision, forgetting, and retrieval. I find that framing useful because it directs testing beyond whether a single stored record looks valid. It is a research framing, not proof that a particular storage product will solve your application.

## Guidelines

1. **Name the store behind every remembered value.** Trace one answer back to the exact record and version supplied.
2. **Separate retained state from invocation context.** Test a value that is stored successfully but omitted from the model's input.
3. **Bind reads and writes to trusted identity scope.** Include wrong-user and wrong-tenant fixtures.
4. **Keep source evidence distinct from effective settings.** Require an explicit promotion rule before inferred preferences become active.
5. **Test correction and forgetting.** Supersede a value, reject an outdated writer, and verify that deletion removes it from eligible reads.
6. **Evaluate model use separately.** Once the right evidence reaches the invocation, check whether the resulting answer follows it.

“The model forgot” should start an investigation, not end one. Name the record, the transformation, the read, and the input that reached the model. Next in the [series](https://substack.com/@soypetetech), I'll turn that fault model into a state architecture where stale indexes and deleted records cannot quietly masquerade as current truth.
