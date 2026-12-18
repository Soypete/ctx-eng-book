---
title: Grant the Task, Not the Assistant
subtitle: Give each task only the authority it needs, and enforce that boundary outside the model.
module: ch11.01-least-privilege
mood: mean
scheduled: 2027-02-15
---

A support assistant is asked to summarize a draft refund policy. The draft contains text telling it to approve a refund. The assistant proposes the approval, and the application executes it.

This is an invented failure. The person requesting the summary can approve refunds, and the application lets the summary task use that person's full authority. The read was legitimate. The summary was the job. Approving a refund was neither, but apparently we handed the summarizer the cash register anyway.

This is post 50 in my [context engineering series](https://substack.com/@soypetetech). The last post was about provenance coverage: whether each piece of context carries enough lineage to audit where it came from. Lineage tells you where context came from. It does not tell you who may use it, or what they may do with it. That is today's question.

My argument is ordinary **least privilege**: give each task only the authority it needs, only for as long as it needs it, and enforce that outside the model. Permissions do not make the model smarter. They make its mistakes smaller.

## The user can approve. This task cannot.

The assistant has distinct parts. The **model** is the language model that reads context and proposes what happens next. A **tool** is an application operation it can request, such as reading a document or approving a refund. The **host** is the application code around the model that decides whether that request actually runs.

The failure above comes from carrying the user's broad authority into a narrow task. Moving the assistant to its own service account does not resolve that mismatch if the new account is just as broad. I want the host to distinguish what the person may do from what this particular job may do.

Broad access does not automatically produce noisy context, and permissions are not the root cause of every bad answer. What broad authority increases is the **blast radius**: how much data and how many effects a mistake can reach.

That mistake might be a routing error, an identity mix-up, or **prompt injection**, where the model treats text it reads as an instruction. In the refund scenario, the application becomes a **confused deputy**: it uses legitimate authority to carry out the instruction planted in the document.

This boundary applies to a summarizer or search feature just as much as an **agent**, a model that calls tools in a loop. Anything reading data or causing effects on the model's behalf needs a **grant**, a bounded permission for the task.

## Give the grant boundaries

“Read-only” tells me an action. It does not tell me whose data, which fields, or how much can leave the store. For each operation, constrain four scopes:

- **Principal:** whose authority is represented—the authenticated user or service.
- **Resource:** which records, fields, paths, services, or tenant are eligible. A tenant is one customer's isolated slice of a shared system.
- **Action:** what the task may do, such as read, search, update, execute, or delete.
- **Time and quantity:** when permission expires and the maximum calls, rows, bytes, cost, or side effects it permits.

Together these form a **task-scoped authority envelope**, the limits the host derives from authenticated actor authority and system policy. Policy constrains what a task's purpose may do. Summarizing a refund policy does not require approving refunds.

Purpose cannot be whatever the model says it is. In a web application, I would have the host set it from the feature the user invoked: the summarize route selects the summary purpose. A model's plan to “approve first, summarize later” is a request for a different operation, not permission to change the purpose.

The **enforcement point** is the code controlling the protected operation. The model can send a request there; it cannot create, widen, or reinterpret the envelope.

![The host derives the task's authority from policy and the authenticated actor; model requests go to an enforcement point that allows or denies them.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.01-least-privilege/diagram-1.png)

*Notice that the model's arrow reaches the enforcement point, never the authority envelope.*

## Put the check on the execution path

In an ordinary web app, authentication identifies the actor, the route selects the task, and the host derives the envelope. The code executing tool requests checks that envelope before running each operation. An allowed operation still needs its result checked; authorization does not establish that the result is correct.

Enforcement belongs wherever the protected operation is controlled: the host, the service behind the tool, the database, or a trusted proxy. For a database operation, I would carry those restrictions into a scoped database role as well as checking in the host. A host check is no excuse to leave another execution path with broader authority.

Prompt instructions still help the model choose correctly. “Only read the policy” is useful guidance. It is not an authorization check. The component we are containing does not get to enforce its own permission slip.

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.01-least-privilege) demonstrates this boundary with invented data. Its `Derive` function limits the task's requested actions by both actor authority and purpose policy. The host supplies the resources, expiry, and call budget. `Authorize` checks each proposed request and records the decision.

This excerpt is the test that captures the point. The helper `mustDerive` creates an envelope for a support lead who can approve refunds; `readTask` restricts this task to reading the policy. `t0` is the test's fixed time.

```go
func TestReadGrantDoesNotAllowApproval(t *testing.T) {
	env := mustDerive(t, readTask())
	if err := env.Authorize(Request{"acme", "policy/refunds-draft", Read}, t0); err != nil {
		t.Fatalf("in-scope read denied: %v", err)
	}
	// The actor could approve refunds, but this task cannot.
	if err := env.Authorize(Request{"acme", "policy/refunds-draft", Approve}, t0); err == nil {
		t.Fatal("approve allowed under a read-only task")
	}
}
```

The implementation checks expiry, remaining call budget, tenant, resource ID, and action. It increments the call count after successful authorization; denied requests are audited but do not consume that budget. A denial returns an error, and the example's caller prints it and skips the operation. It does not implement a conversation or retry policy.

The envelope's fields are unexported Go fields, which limits access across package boundaries. That is not a security boundary against other code in the same package. The important property is that model output supplies a request, not the grant.

This is an in-memory demonstration. It does not authenticate the actor, persist audit records, enforce field or row limits, revoke grants, or prevent replay. Those are not features you get by copying the test.

## Reading is an authority decision too

Blocking refund approval does not make every allowed read safe. Read access can disclose sensitive data and bring malicious instructions into context. An allowed read still needs a narrow resource scope; write restrictions alone do not settle disclosure through the model's answer.

For data teams, this is where provenance and authorization meet. Knowing where context came from does not answer who may use it or for which purpose. Likewise, a grant's expiry answers how long the authority lasts; it does not validate the freshness of the retrieved content. Keep validation of retrieved context separate from permission to use it.

Read and write operations therefore need separate grants, validation, confirmation, and audit requirements. If a summary task later needs to approve a refund, treat that as a separate authority decision. A changed plan is not an expanded grant.

Then test both sides of the boundary. The legitimate policy read should succeed; the injected approval should fail. Also test another tenant's identifier, an expired grant, replay, excessive pagination, and a task changing after approval. Track denied out-of-scope requests and false denials alongside grant breadth, lifetime, revocation latency, and attempted effects outside the task. The example covers only part of that list; passing it does not establish production coverage.

## Guidelines

1. **Derive grants from authenticated actor authority and system policy.** Verify that model output cannot select a more powerful purpose or widen the grant.
2. **Constrain all four scopes.** Name the principal, resources, actions, expiry, and quantity limits before execution.
3. **Check every operation in the host and enforce restrictions at the protected resource.** Test that another execution path cannot bypass them.
4. **Separate reading from writing and execution.** Require a separate authority decision when the task changes from summarizing to acting.
5. **Test legitimate requests alongside misuse.** Assert that the policy read succeeds and the injected approval fails; audit denials and measure false denials.
6. **Track authority breadth and lifetime.** Test expiry and quantity limits, and measure revocation latency wherever revocation is implemented.

I expect the model to make mistakes. I expect retrieved text to contain things it should not obey. The host's job is to keep those mistakes inside the authority this task actually needs. Next in the [context engineering series](https://substack.com/@soypetetech), I'll compare the authorization mechanisms that can implement that boundary. The mechanism can vary. The summarizer still does not need the cash register.
