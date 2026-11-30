---
title: Memory Is Not an Authorization Model
subtitle: Personalization starts with trusted identity and enforceable data access, and those restrictions must follow the memories you keep.
module: ch10.01-personalization-as-retrieval
mood: confused
scheduled: 2027-02-03
---

A customer asks the support assistant, “Which shipping address do you have for me?” The system prompt says, in capital letters, ONLY USE DATA THIS USER IS ALLOWED TO SEE. The assistant answers with an address belonging to a customer of a different company on the same platform.

Same internal user ID, different **tenant**: one customer organization's slice of a shared system.

That failure is invented, but the mistake is concrete. The lookup took the user ID from the model's **tool call**, a structured request asking the application to run a function, and never checked the tenant. The prompt asked the model to be careful with data it had already been handed. A sentence in a prompt cannot un-run a query.

In the last post of my context engineering series, I argued that every guardrail needs an address: a check at a named boundary, not a hope in a prompt. Personalization is where that boundary is easiest to lose. My argument is that personalization is a data-access decision before it is a generation problem. “Memory” is a fine name for the feature. It is not an authorization model.

## Start with whose data it is

**Personalization** means selecting user- or account-specific state for a response, recommendation, classification, workflow, or action. It includes remembering a preferred name and drafting renewal emails for an account. You don't need a chat interface to have this problem.

**Retrieval** fetches that state from a database, search index, cache, or API before it becomes **context**, the data the model sees for a request.

I want three questions answered before that happens: whose data is this and where did it come from; what does it mean now; and what may this workflow do with it?

An address the user supplied is different from an inferred household relationship. An address that was replaced is different from the current one. Neither distinction is useful if the application loses it on the way to the model.

The model can interpret what the user wants. It must not establish who the user is or grant itself access.

## Build the request from trusted state

An **agent** is a model that proposes tool calls and continues in a loop. The **host** is the application code around it that decides what runs. In the opening failure, the host accepted the model's identity claim and omitted the tenant check. Both need fixing.

The host should build a retrieval **envelope**: a structured record binding a request to authenticated identity and task policy. The **principal** is the authenticated identity; the **actor** is the software acting for it. The envelope also carries tenant, declared purpose, action, and resource scope.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.01-personalization-as-retrieval) is a runnable demonstration using an in-memory store and invented data. It has no model or real authentication. Its `Session` represents identity already established by authentication, `Task` represents the job chosen by application code, and `ToolArgs` contains the model's proposal. This is its envelope builder, verbatim:

```go
// NewEnvelope derives the envelope from trusted state. Only the resource
// type comes from the model's proposal; the user_id it supplied is dropped.
func NewEnvelope(s Session, t Task, args ToolArgs, requestID string) Envelope {
	return Envelope{
		Principal:     s.Principal,
		Actor:         t.Actor,
		Tenant:        s.Tenant,
		Purpose:       t.Purpose,
		Action:        "read",
		ResourceType:  args.ResourceType,
		RequestID:     requestID,
		PolicyVersion: PolicyVersion,
	}
}
```

The purpose comes from application code declaring `resolve_support_case`, not from the model interpreting the chat. `PolicyVersion` identifies the rules associated with the retrieval. If the model proposes `user:207`, that identity field never enters the envelope.

Resource type is still a proposal. Passing it through this builder does not authorize it: the requested resource must fit the task's permitted scope. The example is not a complete resource-scope policy engine.

A human support representative acting for a customer needs another distinction: the authenticated person and the person whose data is requested are not interchangeable. The task policy must authorize that relationship. This example deliberately handles the simpler case where the requested facts belong to the principal; it does not implement delegated customer access.

## Enforce before data becomes context

An **authorization decision** says whether access is permitted. A policy service, database policy, or application code can make that decision. Enforcement must happen at every query and action boundary that can expose the data.

A **retrieval adapter** is the code that turns the request into a query against a particular store. Give every adapter the trusted envelope. For a database query, put tenant and subject—the person the fact describes—into the query's restrictions. Apply the equivalent restrictions at other retrieval boundaries. Fetching broadly and hoping the prompt ignores forbidden records repeats the opening mistake.

![The host builds an envelope from trusted session and task state, drops model-supplied identity, and passes it to an adapter that returns permitted facts and records its decisions.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.01-personalization-as-retrieval/diagram-1.png)

*Notice that the adapter checks trusted identity before facts become context; the model cannot supply that identity.*

The diagram shows the example's logical boundary. Its in-memory adapter loops over stored facts; it does not demonstrate database query enforcement. Treat that as a teaching implementation, not a reason to pull every tenant's records into your application.

The policy also depends on the data contract. Candidate facts need an identified owner and tenant, source and authority, freshness, and sensitivity. Their meaning matters too: stated or inferred, current or superseded. Permitted purposes must be available to the enforcement code. These are inputs to authorization, not labels the model gets to invent to approve its own request.

The example represents part of that contract with `Tenant`, `Subject`, `Explicit`, `Purposes`, `SupersededBy`, and `ExpiresAt`. Its facts are fixtures, so it does not show a production process maintaining those fields. A check for a replaced address is only useful when the replacement is recorded. I would make the source and freshness of those attributes part of the access review, rather than assume a field's existence makes it trustworthy.

## Memory keeps the restrictions

Read permission is not permission for every use. A support workflow may read an address to resolve a shipment without permission to persist “these customers probably live together” for marketing. That inference is new data, and it must not escape the source restriction.

This is where “memory” makes the boundary easy to forget. A summary is derived context too. Saving a fact in a summary does not make its purpose restriction disappear. Code governing that saved context must preserve the restrictions; asking the model to label its own output is not an authorization check.

Minimize the fields retrieved and expire context artifacts, not just source facts. If consent changes, checking the next source query is necessary, but it does not establish that previously saved context is still usable. Cached results after logout need testing for the same reason.

The requirement is to keep derived state within its source restrictions. Neither that requirement nor this example supplies a propagation deadline or a complete implementation for every saved copy. I would not claim that updating the source proves all those copies are governed.

## Test the failure, not the prompt

The example's tests cover both parts of the opening bug: a model-supplied user ID is ignored, and a record with the same user ID in another tenant is denied. They also check a purpose mismatch, a superseded address, expiry, and consent withdrawn between retrievals.

Denied facts stay out of the returned context. A separate **decision record** captures whose data was requested, the purpose, the policy version, and reasons candidates were denied. That gives the application something to inspect; it is not a model-facing refusal script.

Those tests establish behavior for this adapter. They do not establish it for your cache, search index, or tools. Test changed consent, revoked access, and cached results after logout at the boundaries your application actually uses.

## Guidelines

1. **Build identity from authenticated state.** Verify that changing a model-supplied user ID cannot change whose facts are returned.
2. **Enforce tenant and subject restrictions at the query boundary.** Test the same user ID in different tenants.
3. **Bind purpose and resource scope to task policy.** Reject requests outside that scope, even when the model asks confidently.
4. **Check provenance and freshness before using a fact.** Distinguish stated from inferred data, and reject superseded or expired facts.
5. **Preserve source restrictions in derived context.** Test that saving a summary cannot widen permitted use.
6. **Record purpose and policy version with retrieval.** Make the decision explainable without relying on the model's account of it.
7. **Retest after consent changes or access ends.** Include saved context and cached results after logout.

I want personalization that can explain whose data it used, why that use was permitted, and where the check ran. The useful memory is the one the application is allowed to retrieve and keep using. Next in the [context engineering series](https://substack.com/@soypetetech), I'll follow that contract across different stores, where a correct check in one adapter is only the beginning.
