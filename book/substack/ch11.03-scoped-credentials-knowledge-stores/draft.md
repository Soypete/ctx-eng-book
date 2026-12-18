---
title: Your Agent Doesn't Need the API Key
module: ch11.03-scoped-credentials-knowledge-stores
scheduled: 2027-02-19
mood: professor
---

A support assistant calls the ticketing API and gets a 401 back. Helpfully, it summarizes the error for the user, and the error message includes the request headers. Now the bearer token is in the chat transcript, the trace, and whatever memory store that conversation gets saved to.

This is an invented failure, but nothing in it is exotic. The model did not "steal" anything. It read the text it was given and repeated it, which is the one thing a language model is guaranteed to be good at. The mistake happened earlier, when someone decided the credential belonged anywhere the model could read it.

This post is part of my [context engineering series](https://substack.com/@soypetetech). The last one was about authorization models: roles, attributes, delegation, and capabilities, and how they decide who may do what. That post ended on a design rule: the model sees an interface and a scoped result, never the authority material used to obtain it. This post is about where that authority material lives instead.

## Secrets are not context

A **credential** is whatever proves to a service that a call is allowed: an API key, an OAuth access token, a database password. An **agent** is a model that proposes actions, gets their results back, and keeps going in a loop. The **host** is the ordinary application code around the model that decides what actually runs.

Context engineering is the work of deciding what information a model sees. Most of that work is about getting the *right* things in. This part is about keeping one class of thing out. Prompts, retrieved documents, tool results, memory, traces, and error messages are all language-visible, and all of them are the wrong place for a credential.

The model does not need to read a secret to ask for an authorized operation. It needs to say "read ticket 42." Something trusted, outside the model, can find the credential and attach it to the one network call that needs it.

The user wants the answer to their ticket. They do not want a secret-bearing model. That is the product promise: engineered context, not credential memory.

## Put a broker between the model and the secret

The trusted thing is a **credential broker**: a token service, vault, or proxy whose job is to hand out narrow authority on request. I call it a broker on purpose. It is tempting to call this component a "knowledge store." That name is a trap. Knowledge is something you retrieve into context. Authorization artifacts are not knowledge, and naming them that way invites them into context assembly.

Here is the flow I want:

1. The model proposes an operation. No credential appears in it.
2. The host checks that proposal against the authenticated session: who the actor is, which task this is, the purpose, and the arguments.
3. A **policy**, the rules from your authorization model, decides this exact resource and action. If it denies, or the policy service is down, the call fails closed: nothing runs, and the decision is audited.
4. On allow, the broker issues a **handle**: an opaque reference bound to the **audience** (the one service it is good for), the actor, the task, the action, the resource, and an expiry. The record of that authority inside the broker is the **grant**.
5. A trusted **executor**, host code that is not the model, redeems the handle and makes the call to the **resource server**, the API that actually holds the data.
6. The model gets the scoped result. The handle is spent, expires, or gets revoked.

![The model proposes, the host and policy decide, the broker issues a bound handle, and only the executor touches the resource server.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.03-scoped-credentials-knowledge-stores/diagram-1.png)

*Notice that the model's only arrows are in and out of the host. It never sits on the path the credential travels.*

Prefer handles over handing out the secret itself when you can, so the secret material stays inside the broker or a sidecar process running next to the executor. And bind every grant as tightly as the resource server can enforce: audience, actor or workload, task, action, resource, expiry, and any limits the server supports. A grant the resource server does not check is documentation, not enforcement.

## The check lives at redemption

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.03-scoped-credentials-knowledge-stores) is an in-memory broker, a fake ticketing API, and a host. It uses invented data and calls no model. A model's proposal is a struct with an action and a resource; the result it gets back is a struct with text or an error and nothing else.

The interesting part is redemption, where `g` is the grant behind the handle `h`:

```go
// Every check runs under one lock, so two racing redemptions
// of a one-time handle cannot both succeed.
if err := b.liveLocked(h); err != nil { // expired, revoked, or parent revoked
	return fail(err)
}
if audience != g.Audience {
	return fail(ErrWrongAudience)
}
if action != g.Action || !strings.HasPrefix(resource, g.Resource) {
	return fail(ErrOutOfScope)
}
if g.OneTime && g.used {
	return fail(ErrReplay)
}
g.used = true
```

The tests check the things I would want checked before trusting this in front of a model: the secret and the raw handle never appear in model-visible results or the audit log; a wrong audience, action, or resource is rejected; an expired handle is rejected; fifty goroutines racing on a one-time handle produce exactly one success; a broker outage returns an error and no data; and a model asking for `read_secret` gets denied without an echo.

One honest limit: in the example the broker enforces single use. In production that check only reduces **replay**, someone reusing a captured credential, if the resource server enforces single use atomically. A one-time token that the API happily accepts twice is a two-time token.

## Pick your revocation story on purpose

There are two broad shapes for what the executor carries.

A **self-contained credential**, such as a signed token, can be validated locally by the resource server without calling anyone. That is fast and survives a broker blip. It also stays valid until it expires, unless you add revocation or **introspection** (asking the issuer "is this still good?").

A **reference token** is an opaque ID the resource server has to look up. That gives you immediate, centralized decisions, including instant revocation. It also makes every call depend on the authorization service being up.

Short lifetimes shrink the window a leaked credential is useful and raise the renewal load. Neither shape is free, and I would rather you pick one knowing the tradeoff than inherit whatever the SDK default was.

**Delegation** is when one grant is used to derive another, say a planning step passing narrower authority to a subtask. It needs explicit **attenuation**: a child grant must never exceed its parent. In the example, a child that asks for a broader resource, a new action, or an expiry past its parent's is refused, and revoking the parent kills the child. Workload attestation, cryptographic proof of which workload is asking, can strengthen broker decisions where your platform supports it. It is not a default requirement, and it says nothing about whether the user intended the action.

## Operate it like the security infrastructure it is

The broker is now the most sensitive service in your agent stack. Protect issuance, storage, audit, rotation, and recovery.

Never log tokens. Log the credential identifier or a hash, the issuer, audience, policy decision, task, expiry, and use outcome. That is enough to answer "who used what, for which task" without creating a second place to steal from.

Decide in advance what happens when the broker, the revocation service, or the clock is unavailable. For high-risk operations, the answer is fail closed.

And watch it: issuance failures, over-broad grants, grants issued but never used, replay rejections, revocation latency, and any appearance of secret material in logs or context.

## Guidelines

1. **Keep credentials out of every language-visible surface.** Test that prompts, tool results, memory, traces, and error messages never contain a secret or raw handle.
2. **Let the model propose operations, never present credentials.** Derive actor and task from the authenticated session, not from model output.
3. **Bind each grant to audience, actor, task, action, resource, and expiry.** Reject redemption against any other audience or scope.
4. **Enforce single use where the resource server can do it atomically.** Race concurrent redemptions in a test and expect exactly one success.
5. **Attenuate every delegation.** Refuse a child grant wider or longer-lived than its parent, and revoke children with their parent.
6. **Fail closed when the broker, policy, or revocation check is unavailable.** Test the outage path returns no data.
7. **Log hashes and decisions, never tokens.** Alert on any secret appearing in logs or context.

The model's job is to say what it wants done. The broker's job is to make sure the authority for it is narrow, short-lived, and never in the transcript. Next in the [series](https://substack.com/@soypetetech), I'll pull apart two kinds of authority this post treated as one: why a credential good enough to retrieve evidence should not automatically be good enough to change anything.
