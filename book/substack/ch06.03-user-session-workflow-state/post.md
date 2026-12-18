---
title: Your Chat Session Is Not a Workflow Checkpoint
subtitle: User, session, and workflow state need distinct owners, lifetimes, and end conditions even when they share a database.
module: ch06.03-user-session-workflow-state
mood: broken
scheduled: 2026-12-09
---

The expense report was submitted. The browser session expired before the assistant displayed the receipt. When the user returns, the assistant offers to submit it again.

This is an invented scenario. The application has treated a consequential execution record like disposable conversation state. A perfectly coherent answer can still get you a duplicate expense report. Great conversation, terrible accounting.

The previous post in my [context engineering series](https://substack.com/@soypetetech) asked which stored copy is authoritative. This one asks who owns each value and what event ends its useful lifetime. I want **user, session, and workflow state to have distinct contracts: who owns each value, how long it remains useful, and what event ends that lifetime.** They can share a database. They cannot safely share one undifferentiated expiration rule.

## Give each value a home

A **principal** is the authenticated person or service acting in the system. A **tenant** is the active organization or workspace. Both matter: knowing who someone is does not make every workspace's records available to them.

**User state** is retained information associated with that principal: preferences, consent, account settings. It needs rules for access, correction, retention, and deletion.

**Session state** supports a bounded interaction: recent messages, selected records, partial forms. Its contract must say what disappears on logout or timeout and what the product promises to restore.

**Workflow state** records one execution's progress: validated inputs, approvals, attempted operations, confirmed results, and remaining work. A **checkpoint** is a saved version of that progress from which the application can recover.

| Value | Owner and lifetime | Event that ends or changes its use |
|---|---|---|
| Preferred response length and its source | Authenticated user, within its declared scope and retention policy | Correction, deletion, or policy expiration |
| Selected expense draft in the UI | Session, for the bounded interaction | Logout or timeout, subject to the restoration promise |
| Approved report version and submission receipt | Workflow, through execution and required recovery retention | Completion ends execution; retention policy governs the saved evidence |

“Long-term” is a retention horizon, not another owner. A preference and a receipt can both persist while having different authority and deletion requirements. Completing a workflow should stop further execution without automatically erasing the evidence needed to recover it.

That gives me a placement test: if losing a value could repeat an effect or lose an approval boundary, put it in durable workflow state. A temporary copy in the session does not change that requirement.

## A temporary choice should not rewrite the user

Suppose the user says, “Keep this answer short.” Saving “always use short answers” would change both the instruction's meaning and its lifetime.

A **promotion** is a named operation that gives an observation different authority or persistence. The application must define when it is allowed. Similar-looking text is not authorization.

For this example, I would distinguish these records:

| Proposed write | Source and scope | Decision |
|---|---|---|
| “Use short answers forever” | Source turn: “Keep this answer short”; scope: this answer | Reject persistent promotion; preserve the instruction's limited scope |
| Effective concise-answer preference | Source: an account setting changed through a validated control; scope: that user's account | Accept under the setting's authorization rule |

The accepted write still needs its source, authority, effective time, scope, and deletion policy. Effective time says when it starts applying; correction and expiration rules say when to stop using it. Retaining the original source lets someone inspect why the preference exists instead of arguing with a mysterious profile sentence.

The expense report has the same boundary. Selecting or editing it in a session does not approve submission. Approval belongs to the exact report version reviewed. Change the report and the old approval must not quietly follow along.

![User preferences have their own retention rules, while an approved report and its receipt remain in workflow state after session expiration.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch06.03-user-session-workflow-state/diagram-1.png)

*Notice that session expiration does not erase the workflow's confirmed submission receipt.*

## Put the checkpoint before the attempt

A workflow needs a stable execution ID, the approved report version, and an **operation identity**, such as an idempotency key identifying the intended submission. **Idempotency** means repeated delivery of that operation does not create another effect under the receiving service's contract.

The checkpoint also needs concurrency control. **Compare-and-set** accepts an update only when the stored version still matches the version the worker read. A worker here is an application process trying to advance the execution.

These guarantees protect different things. If workers A and B both submit remotely and only then compete to save a receipt, rejecting B's checkpoint update is too late. Both submissions have already been attempted.

Here is the ordering I want for the expense workflow:

1. A and B read the same approved checkpoint. Both try to change it to `submitting`, retaining the approved report version and operation identity. Compare-and-set accepts A's update. B reloads instead of executing from its stale copy.
2. A attempts the remote submission using that retained identity. If A crashes after saving `submitting` but before sending, recovery finds an unfinished attempt. It must use the retained identity when determining whether retry is safe.
3. The remote service confirms submission. A saves the authoritative receipt and moves to `submitted`. If A crashes between the remote effect and this save, the missing local receipt does not prove submission failed. Recovery must reconcile the operation with the remote service before deciding what to do.

**Compare-and-set protects checkpoint transitions. Safe remote retries also depend on the operation identity and the receiving service's guarantees.** Winning the initial transition permits an attempt under current permissions; it does not magically make the remote effect and local receipt one operation.

## What the code proves

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.03-user-session-workflow-state) is a small program with separate user, session, and workflow records. Its in-memory checkpoint store demonstrates the local transition boundary. Here, `expected` is the version the worker read, and `allowed` checks the proposed transition and preserves the approved report, principal, and operation:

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

The surrounding function uses a mutex, a lock admitting one updater at a time, so checking and updating happen as one indivisible operation within the process. Production storage must provide that operation durably.

The tests preserve the receipt after session expiration and reject a stale worker, a changed approved report, submission without a receipt, and reopening a completed workflow. The program uses invented data and never submits a real report. It proves placement and transition rules; its in-memory store does not prove crash recovery or remote duplicate prevention.

## Resume under current permission

When the browser returns, I want it to request the workflow by execution ID under the authenticated principal and active tenant. The application checks permission to read that workflow before returning its checkpoint. The expired session's selected-report field is no longer the route to recovery, and possession of a workflow ID is not permission.

A saved approval records what was approved earlier. Current policy determines whether another action is allowed now. Recheck permission before further execution; preserve a committed receipt as history even when access is revoked. A receipt for one report cannot authorize submitting a different report.

Test workspace changes as well as timeout. A selected record must not travel into another tenant merely because the browser still remembers its ID. These boundaries let the model propose a next step without reconstructing identity, approval, and execution progress from conversation text.

## Guidelines

1. **Assign every retained value an owner, scope, lifetime, and end condition.** Check session expiration separately from workflow completion and evidence retention.
2. **Require an explicit promotion rule.** Preserve the source and effective time; test that “this answer” never silently becomes an account preference.
3. **Bind approval to the exact report version.** Reject attempts to carry it onto a changed report.
4. **Save consequential progress before attempting execution.** Retain the operation identity and test crashes before submission and after the remote effect but before receipt persistence.
5. **Enforce atomic versioned transitions.** Reject stale updates and reopening completed workflows; verify remote retry guarantees separately.
6. **Authorize resume and further execution in the current scope.** Test revoked access and tenant changes without erasing committed history.

A conversation can expire while the application still knows what it committed. I want each fact to have a home whose owner, lifetime, and end condition match its consequences. Next in the [context engineering series](https://substack.com/@soypetetech), I'll follow those facts into a source inventory: the contract for what a model is allowed to see for a task.
