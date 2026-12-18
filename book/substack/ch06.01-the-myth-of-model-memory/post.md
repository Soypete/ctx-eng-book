---
title: The Model Forgot Is Not a Diagnosis
subtitle: Trace a remembered preference from its source record to the model's answer before rewriting the prompt.
module: ch06.01-the-myth-of-model-memory
mood: confused
scheduled: 2026-12-04
---

The assistant uses a customer's old communication preference. Someone adds “remember the latest preference” to the prompt. Nobody checks which record the application actually supplied.

This is an invented support scenario, but the debugging mistake is specific. “The model forgot” collapses a whole data path into a personality flaw. I want a diagnosis that points to something we can inspect, correct, and test. The database does not read our pep talks.

In the previous post in my [context engineering series](https://substack.com/@soypetetech), tool traces were evidence about an execution. Retaining those traces does not automatically turn them into reliable knowledge for the next one. Continuity needs a system that decides what to keep, what it means, and when it may be used.

My argument is straightforward: **apparent memory across model calls is an application-state problem before it is a prompt problem.** A model can receive good evidence and use it badly. We need to distinguish that failure from everything upstream.

## Name what survives the call

**Parameters** are the numerical values learned during training or later weight updates. They encode patterns, but they are not an inspectable transaction log for a customer's settings.

**Invocation context** is the working input supplied for one model call: instructions, messages, selected records, and other supported inputs. Presence there does not mean something has been stored durably.

**Durable state** is data retained outside the model for later use: account settings, source events, workflow checkpoints, and derived summaries. Each needs an owner and a lifecycle.

A service may cache computation or retain conversation history. Persistence still belongs to a system with a storage boundary. If a preference survives a fresh conversation, ask which component reintroduced it. An account database? A conversation store? A retrieved summary? That answer tells us where to look for stale values.

## Follow the preference, not the metaphor

Suppose our fictional customer changes their approved channel from email to an in-app message. The application must capture that change, bind it to the right identity, validate its source, commit it, and later select the applicable value.

**Provenance** records where a value came from. **Effective time** records when it is meant to apply. A **tenant** is the organization or workspace boundary within which a user acts. The preference needs enough information to establish its source, identity, authority, and validity before it enters a model call.

A **derived search index** is a searchable copy built from source records. It can lag behind the authoritative store. A recent ingestion time does not prove that a value is currently effective; a future-dated preference can be the latest write without applying today.

Those distinctions matter before we touch a prompt. Increasing retrieval depth cannot repair a write that never committed. A better summary cannot authorize a forbidden read.

![A preference moves from source event through validated durable state and scoped selection into invocation context; the answer is checked separately.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch06.01-the-myth-of-model-memory/diagram-1.png)

*Notice that storage, selection, context inclusion, and model use are separate checkpoints.*

For the opening incident, I would want a diagnostic record like this. These are hypothetical labels, not captured production evidence. An invocation ID identifies the particular model call; the other references point to protected records and input evidence.

| Trace field | Invented incident |
|---|---|
| Invocation ID | `support-call` |
| Authorized scope reference | `customer-scope` |
| Source event reference | `approved-channel-change` |
| Committed preference version | `current`: in-app |
| Selected preference version | `superseded`: email |
| Version included in invocation context | `superseded`: email |
| Answer's channel | email |

The trace links the source event to the stored version, selected version, and version actually supplied. Keep those references access-controlled; inspecting an incident should not create an unrestricted copy of customer history.

Here, the first visible divergence is selection: the current record exists, but the application selected its predecessor. I would inspect the query and any derived index. The answer alone cannot tell us which caused the stale read.

Change the evidence and the diagnosis changes:

| Possible failure | Evidence needed to classify it |
|---|---|
| Failed write | The approved source event exists, but its intended update did not commit to the authoritative store. |
| Wrong selection | The applicable record exists in the authorized scope, but selection returned a stale or wrong record. |
| Context omission | Selection returned the applicable record, but the actual model input lacks it. |
| Incorrect model use | The actual input contains the applicable record and clear task rules, yet the answer violates the expected behavior. |

An intentionally withheld record is not a retrieval failure. Check authorization before treating absence as a bug.

## Prove the store's part in code

The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.01-the-myth-of-model-memory) stores invented preferences in SQLite, a local database, using a temporary file. It closes and reopens the connection before reading, so persistence does not depend on a conversation or Python object staying alive.

This example handles **immediately effective preferences only**. It stores a single current row per tenant and user. It has no effective-time selection for scheduled changes or late-arriving corrections. Its version check rejects an outdated writer; it does not decide when a preference should apply.

Here, `scope` contains the trusted tenant and user supplied by the test application. `source_event` identifies the evidence behind the setting, and `version` identifies its revision. The read returns those alongside the channel:

```python
def read(db, scope):
    # Scope is supplied by the authenticated application, not generated text.
    row = db.execute(
        """SELECT channel, source_event, version FROM preferences
           WHERE tenant = ? AND user_id = ?""",
        (scope.tenant, scope.user_id),
    ).fetchone()
    return None if row is None else dict(row)
```

Run the full program to see persistence after reopening, replacement, and absence after deletion. Its tests cover wrong-user and wrong-tenant reads and an outdated writer attempting to overwrite a newer version.

That proves local persistence, scoped selection, revision, and deletion in this store. The scope object stands in for authentication and authorization; the example does not implement them. It has no index, backups, or model, and proves neither crash durability nor correct model use. The diagnostic trace above is a proposed application check, not output this program produces.

## Give the model-use test an expected answer

Now suppose the selected and included versions are both current. We still need to say what correct use means.

For a hypothetical evaluation, let the retained preference be in-app. The current request says, “Use email for this reply.” Define the application's rule explicitly: when both channels are authorized, that request overrides the default for this reply without changing the stored preference. This is a test condition, not a universal precedence rule. If policy forbids email, the application must enforce that restriction.

Under that condition, the expected channel is email. An answer choosing in-app despite receiving both the preference and the override rule is a model-use failure. Merely checking whether the answer matches the stored preference would mark the wrong behavior as correct.

To isolate that stage, replay the saved invocation context with the applicable record and task rules held fixed, bypassing retrieval. Inspect conflicting instructions before blaming generation. If assembling a new input changes the evidence, it is no longer the same model-use test. This is an evaluation I would add around the application; the SQLite example cannot demonstrate its result.

## Keep evidence separate from authority

“Email is annoying today” is an event. It may support a proposed preference, but it is not automatically an approved setting change. Likewise, a summary is a derived interpretation: keep its source links and transformation metadata so it can be audited or rebuilt.

The same boundary applies to procedures. A successful retry is evidence about an execution, not permission to rewrite the application's retry policy. Retained procedural knowledge does not grant authority; the application enforces permissions and stopping rules.

[Orogat and Mansour's work on governed evolving memory](https://arxiv.org/abs/2605.26252) frames correctness around state changes, including ingestion, revision, forgetting, and retrieval. I find that useful because a valid row today does not establish a reliable lifecycle.

Deletion exposes the boundary plainly. The example deletes the authoritative row. A derived summary or previously assembled input may still contain the old value; removing the row alone does not invalidate those copies. That is part of the architecture we need to test next.

## Guidelines

1. **Trace each remembered value.** Link the invocation to its source event, committed version, selected version, and included version through protected references.
2. **Enforce identity and authorization before selection.** Test wrong-user and wrong-tenant reads; distinguish denied access from missing data.
3. **Declare when a preference becomes effective.** Test scheduled changes if supported; otherwise state the immediate-effect constraint.
4. **Require an explicit promotion rule.** Keep observations and summaries from silently becoming authoritative settings or policies.
5. **Test correction and forgetting across copies.** Reject outdated writes and check derived records and assembled inputs after supersession or deletion.
6. **Evaluate model use with fixed evidence and expectations.** Include a current-request conflict and state which instruction should win.

“The model forgot” should start an investigation, not end one. Name the record, the selection, the input, and the expected behavior before rewriting the prompt. Next in the [series](https://substack.com/@soypetetech), I'll turn that fault model into a state architecture where stale indexes and deleted records cannot quietly masquerade as current truth.
