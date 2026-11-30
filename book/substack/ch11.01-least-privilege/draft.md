---
title: Grant the Task, Not the Assistant
module: ch11.01-least-privilege
scheduled: 2027-02-15
mood: mean
---

A support assistant is asked to summarize a draft refund policy. Somewhere in that draft is a line of text that reads like an instruction: approve the refund on order 1042. The assistant proposes exactly that call, and the call succeeds.

This is an invented failure, but nothing in it is exotic. The read was legitimate. The summary was the job. The problem is that the service account behind the assistant could also approve refunds, because the person it was working for could approve refunds, so nothing stood between a bad proposal and a real effect.

This is post 50 in my [context engineering series](https://substack.com/@soypetetech). The last post was about provenance coverage: whether each piece of context carries enough lineage to audit where it came from. Lineage tells you where context came from. It does not tell you who may use it, or what they may do with it. That is today's question.

My argument is ordinary **least privilege**, applied where context turns into action: give each task only the authority it needs, only for as long as it needs it, and enforce that outside the model. It will not make the model smarter. It makes its mistakes smaller.

## Permissions are not the reliability problem. They are the blast radius.

Let me set up the words first, because "the assistant" is really three parts. The **model** is the LLM that reads context and proposes what to do next. A **tool** is an application operation the model can propose calling: search a store, read a record, approve a refund. The **host** is the application code around the model that decides whether a proposed call actually runs.

I want to be careful here, because "just lock down the permissions" gets oversold. Broad access does not automatically produce noisy context, and permissions are not the root cause of every bad answer. Retrieval will still return the wrong passage. The model will still pick the wrong tool sometimes.

What broad authority changes is the **blast radius**: how much data and how many effects a single mistake can reach. A routing error, a **prompt injection** (text in the context that the model treats as an instruction), an identity mix-up, or a compromised tool all go further when authority is broad. The refund above is a **confused deputy**: a component with legitimate authority used it on behalf of someone who should not have had it, in this case whoever wrote that line in the draft.

None of this is specific to **agents**, models that call tools in a loop without a person approving each step. The same boundary applies to a search box, an extraction job, a summarizer, or a recommendation. If any part of the system can read data or cause an effect on the model's behalf, it needs a **grant** (a specific, bounded permission), and the grant should fit the task.

## Separate four scopes

"Read-only" is not a grant. It is one-quarter of one. For each operation, I want four things constrained:

- **Principal scope:** whose authority is represented. The authenticated user or service the task runs for.
- **Resource scope:** which tenant, records, fields, paths, or services are eligible. A **tenant** is one customer's isolated slice of a shared system.
- **Action scope:** read, search, create, update, execute, or delete.
- **Temporal and quantitative scope:** when the grant expires, and the maximum calls, rows, bytes, cost, or side effects it allows.

Together those four make a **task-scoped authority envelope**: the authority for this task, derived by the host from two things it trusts, the authenticated actor and system policy. Policy says what a purpose may do; summarizing a policy document needs read and search, not approve. The envelope is the intersection: what this actor may ever do, cut down to what this purpose allows, limited to these resources, for these few minutes.

The model sits outside that derivation. It can request an operation. It cannot mint a grant, widen one, or reinterpret one by writing a persuasive sentence. Authority is an input to the system you engineer, not something the model infers from prose.

![The host derives a task-scoped envelope from the actor and policy; the model's request meets that envelope at the enforcement point, which allows the call or denies and audits it.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.01-least-privilege/diagram-1.png)

*Notice that the model's arrow points at the enforcement point, never at the envelope.*

## Enforce where the operation happens

The **enforcement point** is the code that controls the protected operation: the host, the service behind the tool, the database, or a trusted proxy in front of them. That is where the check belongs.

Prompt instructions still help. "Only read the policy document" makes the right call more likely. But a sentence in the prompt is advice to the model, and the model is the component we are containing. Advice is not enforcement.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.01-least-privilege) replays the refund scenario. `Derive` builds the envelope from an invented support lead and a purpose policy; the envelope's fields are unexported, so nothing outside `Derive` can construct or widen one. Every proposed request goes through `Authorize`, which checks all four scopes and appends an audit record either way:

```go
// Checked in the host on every call; the model never sees this code.
switch {
case !now.Before(e.expires):
	reason = "grant expired"
case e.calls >= e.maxCalls:
	reason = "call budget spent"
case r.Tenant != e.tenant:
	reason = "other tenant"
case !e.resources[r.Resource]:
	reason = "resource not in task"
case !e.actions[r.Action]:
	reason = "action not in task"
}
e.Audit = append(e.Audit, Decision{e.principal, r, reason == "", reason})
```

Run it and the injected approval is denied even though the person the task runs for (an invented support lead) could approve refunds, because this task was "summarize a policy," and the envelope only names a read on one document. The tests also cover a cross-tenant request, an expired grant, a spent call budget, a summarize task that tries to include approve, and a task that asks for more than the actor holds.

What the example does not do: authenticate anyone, persist the audit log, or handle revocation. It is an in-memory illustration of the shape, not an authorization server.

## Least privilege is not one mechanism

Role-based access control (RBAC), attribute-based access control (ABAC), relationship policies, delegated tokens, database roles, and narrowly designed tools can all contribute to least privilege. **Capabilities**, unforgeable references that carry their own precise authority, are useful when you need to hand a constrained grant to another component. They are not the only way to get there.

A bearer token with a broad scope is not least privilege because someone named it a capability. The test is the envelope: does this grant name a principal, a narrow resource set, specific actions, and an expiry? If not, the label does not matter.

## Treat reading and acting differently

Read access can disclose sensitive data, and it can carry malicious instructions into context, which is exactly how the refund scenario started. Write and execute access can create effects you cannot take back. Those are different risks, so they get separate grants, separate validation, separate confirmation, and separate audit.

A workflow allowed to read a draft refund policy should not therefore be allowed to approve a refund. If a task really needs both, make that two grants with two purposes, and require the second to be justified on its own.

Then test the grant, not just the happy path. Try confused-deputy requests, identifiers from another tenant, tool calls injected by retrieved text, expired grants, replayed requests, pagination that keeps going well past what the task needed, and a task that changes after it was approved. Measure what you deny and what you wrongly deny, how broad and how long-lived your grants are, how long revocation takes to land, and every effect attempted outside the task.

## Guidelines

1. **Derive every grant from the authenticated actor and system policy.** Test that nothing in the model's output can create or widen an envelope.
2. **Constrain all four scopes.** Reject any task grant that lacks a principal, a resource set, specific actions, an expiry, or a call budget.
3. **Enforce in the host, the resource server, or the database.** Treat prompt instructions as guidance, and test that removing them does not remove the check.
4. **Separate read grants from write and execute grants.** Assert that a read-only task cannot approve, update, or delete, even when the actor could.
5. **Deny and audit every out-of-scope request.** Run cross-tenant, injected-call, expired, replayed, and over-budget cases in CI.
6. **Measure grant breadth and lifetime alongside denials.** Track false denials and revocation latency so tightening scopes does not quietly break real tasks.

The model will keep making mistakes, and retrieval will keep surfacing text it should not obey. Least privilege does not prevent that. It decides how far those mistakes can reach. Next in the [series](https://substack.com/@soypetetech), I'll compare the models people reach for to implement it (RBAC, ABAC, OAuth delegation, capabilities) and the standards that get confused with authorization, like OpenID Connect.
