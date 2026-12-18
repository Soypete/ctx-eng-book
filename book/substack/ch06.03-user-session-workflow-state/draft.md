---
title: Your Chat Session Is Not a Workflow Checkpoint
module: ch06.03-user-session-workflow-state
scheduled: 2026-12-09
mood: broken
---

The expense report was submitted. The browser session expired before the assistant displayed the receipt. When the user returns, the assistant offers to submit it again.

This is an invented scenario. The problem is not that the conversation ended. The problem is that the application treated a consequential execution record like disposable conversation state.

The previous post in my [context engineering series](https://substack.com/@soypetetech) asked which stored copy is authoritative. Now I want to ask two more questions: who owns the value, and what event ends its useful lifetime? **User, session, and workflow state need distinct contracts even when they share a database.**

The storage product does not answer those questions for you. A table named `memory` is especially unhelpful. It tells me almost nothing about what can safely expire, what may be corrected, or what must survive a crash.

## Give each value a home

A **principal** is the authenticated person or service acting in the system. **User state** is retained information associated with that principal, such as preferences and account settings. It needs identity binding, access control, correction, and deletion rules.

**Session state** supports a bounded interaction: selected tabs, recent messages, partial forms, and temporary references. Its expiration should be explicit. Some values can disappear harmlessly when the interaction ends; others need promotion into a durable record before they support an action.

**Workflow state** records the progress of one execution: validated inputs, approvals, attempted operations, confirmed effects, and remaining work. A **checkpoint** is a saved version of that progress from which the application can recover.

| Value | Owner and lifetime | What must survive? |
|---|---|---|
| Preferred response length | User, until changed or expired by policy | The effective preference and its source |
| Selected expense draft in the UI | Session, for the current interaction | Only what the product promises to restore |
| Approved report version and submission receipt | Workflow, through recovery and retention | The exact approved operation and confirmed effect |

“Long-term” is a retention horizon, not another owner. A preference and a submission receipt can both persist for months while having very different authority and deletion requirements. Duration alone does not make them interchangeable.

## A temporary choice should not rewrite the user

Suppose the user says, “Keep this answer short.” That instruction applies to the present interaction unless the product has a defined process for making it a persistent preference. Saving “always use short answers” would change both its meaning and its lifetime.

Call that a **promotion**: a named operation that moves an observation into a representation with different authority or persistence. A promotion should retain its source and the rule that allowed it. It should also leave a correction path.

The same boundary applies to an expense report. Editing an amount in a session does not approve it for submission. Approval must bind to the report version the user actually reviewed. If the report changes, the prior approval should not quietly follow along.

I want the application to distinguish an observation, an effective preference, an approval, and a receipt. They may all be strings in a prompt eventually. They should not all be strings with equal authority in the underlying system.

![User preferences and temporary session choices remain separate; a workflow checkpoint preserves the approved report version and confirmed receipt through session expiration.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch06.03-user-session-workflow-state/diagram-1.png)

*Notice that expiring the session does not erase the workflow's submission receipt.*

## Recover from a checkpoint, not a sentence

A workflow should have a stable execution ID. Its state should name the approved report version, operation identity, and confirmed result. **Idempotency** means repeated delivery of the same intended operation is handled without creating another effect under the receiving service's contract.

If a process crashes after submission but before saving the receipt, local state may still say `submitting`. Recovery must reconcile using the retained operation identity. It cannot infer failure from the missing local receipt. That is why the remote service's guarantees matter alongside the checkpoint.

A different failure happens when two workers read the same checkpoint and both try to advance it. **Compare-and-set** means accepting an update only if the stored version still matches the version the worker read. One worker wins; the other reloads and reevaluates.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.03-user-session-workflow-state) isolates that second boundary. It has separate user, session, and workflow records, plus an in-memory checkpoint store. The host, meaning the application code that controls execution, accepts only a valid next transition at the expected version:

```go
// A stale worker must reload; it cannot overwrite newer progress.
if current.Version != expected {
	return errors.New("checkpoint conflict")
}
if current.State == "submitted" || !allowed(current, next) {
	return errors.New("invalid transition")
}
next.Version = current.Version + 1
s.workflows[next.ID] = next
return nil
```

The tests expire a session and verify that its workflow receipt remains. They also reject a stale worker, a changed approved report version, a missing receipt on submission, and a transition out of a completed workflow. The program uses invented IDs and does not submit an expense report.

This store is in memory, so the example does not prove crash durability. Its mutex, a lock that admits one updater at a time, makes the version check and update one indivisible operation within the process. Production storage must provide the equivalent atomic operation durably. The code teaches state placement and transition invariants; it is not a complete orchestration engine or authorization service.

## Keep history separate from permission

A checkpoint can tell you that a user approved an operation earlier. Whether that approval remains valid is a current policy question. A stored receipt can tell you an effect committed. It cannot authorize a new effect on a different report.

For recovery, retain both kinds of information without conflating them. Recheck current permission where execution requires it, while preserving evidence of what already happened. Revocation should stop new unauthorized work; it should not rewrite history to pretend a committed submission never occurred.

Session isolation matters too. Bind the session to its principal and tenant, meaning the active organization or workspace. Switching workspaces should not carry a selected record into a new scope merely because the browser still has the old ID. Test expiration, logout, scope changes, and duplicate delivery explicitly.

The result is a simpler job for the model. It can help interpret a request or propose the next step. It does not have to reconstruct ownership, approval, and execution progress from a compressed transcript.

## Guidelines

1. **Assign every retained value an owner and an end condition.** Distinguish session expiration from workflow retention.
2. **Make promotions explicit.** Test that “this answer” does not become an enduring user preference without the required rule.
3. **Bind approval to the exact artifact version.** Reject a modified report under an earlier approval.
4. **Keep consequential progress in durable workflow state.** Test recovery after the session disappears and after an effect precedes its local receipt.
5. **Enforce atomic versioned transitions.** Reject stale workers and transitions out of completed states.
6. **Treat historical approval and current permission separately.** Test revoked access before another side effect can execute.

A conversation can expire without erasing what the application has committed. Put each fact behind the ownership, lifetime, and recovery rules its consequences require. Next in the [series](https://substack.com/@soypetetech), I'll follow those facts and other inputs into a source inventory: the contract for what a model is actually allowed to see for one task.
