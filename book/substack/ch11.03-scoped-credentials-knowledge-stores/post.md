---
title: Your Agent Doesn't Need the API Key
subtitle: Keep credentials with a trusted broker and executor, and give the model only an interface and a scoped result.
module: ch11.03-scoped-credentials-knowledge-stores
mood: professor
scheduled: 2027-02-19
---

A support assistant calls the ticketing API and gets an authorization error back. Helpfully, it summarizes the error for the user, including the request headers. Now the API key is in the chat transcript, the trace, and whatever memory store that conversation gets saved to.

This is an invented failure. The model did not “steal” anything. It read the text it was given and repeated it. The mistake happened when application code let the credential cross into text the model could read.

In the last post of my context engineering series, I argued that each authorization decision should reach the service protecting the resource as narrow, task-scoped authority. This one is about keeping the secret behind that authority away from the model. I want the model to see an interface and a scoped result, never the credential used to obtain it. Moving the key out of the prompt is a start. Keeping it out of the response is part of the same job.

## Secrets are not context

A **credential** proves authority to a service: an API key, an access token, a database password. An **agent** is a model that proposes actions, receives results, and keeps going. The **host** is the application code around that loop that decides what actually runs.

Context engineering means deciding what information the model sees. Prompts, retrieved text, tool results, memory, traces, and error messages are all the wrong places for credentials. A secret copied into a trace is still a secret, even if the model never quotes it to the user.

The model needs to ask “read this ticket.” It does not need to read the key. The host can obtain or reference the credential and attach it only to the protected network call.

That gives you a concrete starting point in an existing tool handler. Keep credential handling in trusted application code. Validate the requested operation before making the call. Return the permitted result, and replace errors that could expose credentials with a safe message. The opening failure happens on that last step; a perfectly placed secret store does not fix a tool handler that returns request headers.

## Put the authority behind the interface

A **credential broker** is the token service, vault, or trusted proxy that supplies narrow authority for an approved operation. It lives outside the model's context. A **trusted executor** is the host code that uses that authority to make the call. The **resource server** is the protected service that receives it.

The broker accepts authenticated actor and task state, the requested resource and action, the purpose, and evidence needed to make an authorization decision. The actor is the person or workload requesting access. Actor and task state come from the authenticated session, not from whatever identity the model puts in its proposal.

Here is the sequence:

1. The model proposes an operation through the tool interface.
2. The host validates the actor, task, purpose, and arguments.
3. **Policy**, the authorization rules for this request, decides whether the exact resource and action are allowed. Denial or an unavailable policy service means **fail closed**: nothing runs, and the decision is audited.
4. On approval, the broker gives the executor a **handle**, an opaque reference to authority recorded by the broker. That record is the **grant**. Bind it to the actor, task, action, resource, expiry, and **audience**: the service it is intended for.
5. The executor redeems the handle, makes the protected call, and returns only the scoped result. The handle is discarded or revoked.

![The model proposes an operation; the host and policy validate it before the broker issues a handle to the executor.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.03-scoped-credentials-knowledge-stores/diagram-1.png)

*Notice that the broker hands authority to the executor; the model is outside the credential path.*

Prefer handles when possible so secret material stays inside the broker or a **sidecar**, a process running beside the executor. The broker can also return a short-lived credential to the executor. Neither belongs in model context.

This does not require pretending that an external API understands your internal handle. The executor uses the credential the service accepts on the protected call. Bind grants as tightly as the resource server can enforce, including any supported limits. A broker's record of a restriction does not establish that the resource server enforces it.

## Close the error path, too

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.03-scoped-credentials-knowledge-stores) contains an in-memory broker, a fake ticketing service, and a host. It uses invented data and calls no model. The model's proposal contains an action and resource; the returned result contains data or an error, without a credential field.

This excerpt is the executor method. `h` is the host, `p` is the proposed operation, and `handle` is the reference supplied by the broker:

```go
// executor is the only code that touches the secret, and only for the call.
func (h Host) executor(handle Handle, p Proposal) Result {
	secret, err := h.Broker.Redeem(handle, h.Server.Audience, p.Action, p.Resource)
	if err != nil {
		return Result{Resource: p.Resource, Error: err.Error()}
	}
	text, err := h.Server.Get(secret, p.Resource)
	if err != nil {
		// Server errors can echo headers; return a fixed message, not err.
		return Result{Resource: p.Resource, Error: "resource call failed"}
	}
	return Result{Resource: p.Resource, Text: text}
}
```

That fixed resource-error message closes the opening leak. The broker errors returned above it are defined messages in this example. Carry the same credential-free requirement through every error path when replacing the fake services.

There is a scope limitation worth flagging before copying the program: its broker uses `strings.HasPrefix` for resource checks. A raw string prefix is not an exact resource boundary; it can also match a different identifier beginning with the same text. Treat that check as a teaching simplification, not proof of exact-resource isolation. Enforce the intended resource boundary before using this design for real access.

There is also a limit to the single-use demonstration. **Replay** means reusing captured authority. The example serializes redemption in the broker, but production one-time credentials reduce replay only when the resource server enforces single use atomically. A one-time token that the API happily accepts twice is a two-time token.

## Make authority freshness observable

Expiry and revocation determine whether authority is still valid when it is used. A **self-contained credential** can be validated locally, but remains valid until expiry unless you add revocation or **introspection**, a check with its issuer that it is still valid.

A **reference token** is an opaque reference checked through the authorization service. It supports immediate centralized decisions and depends on that service being available. Short lifetimes reduce exposure while increasing renewal work. I want that tradeoff chosen deliberately.

**Delegation** derives a child grant from a parent. It requires **attenuation**, meaning the child must not exceed the parent's authority. Test parent revocation as well as expiry; narrowing authority at issuance is only part of its lifecycle.

For audit provenance, record the credential identifier or hash, issuer, audience, policy decision, task, expiry, and use outcome. Never record the token itself. Those fields make the authority decision observable without putting secret values into another dataset. They describe authorization and use, not proof that the returned data is fresh.

Protect the broker's issuance, storage, audit, rotation, and recovery. Define what happens when the broker, revocation service, or clock is unavailable; high-risk operations should fail closed.

I would test replay, wrong audience, stale policy, parent revocation, concurrent single use, leaked handles, broker outage, and a model attempting to echo a credential field. Watch issuance failures, overly broad or unused grants, replay rejection, revocation latency, and secrets appearing in logs or context. A diagram establishes the intended boundary. These checks challenge whether it holds.

## Guidelines

- **Keep credentials and raw handles out of model context.** Check prompts, tool results, memory, traces, and errors; sanitize resource-server failures before returning them.
- **Derive actor and task from authenticated state.** Reject proposals that rely on model-supplied identity to establish authority.
- **Bind and enforce each grant's scope.** Check audience, actor, task, action, resource, expiry, and supported limits; reject resource matches that widen the intended boundary.
- **Test single use at the enforcing service.** Exercise concurrent redemption and replay, not just the successful call.
- **Attenuate delegated authority.** Reject children that exceed their parent and test parent revocation.
- **Define and test outage behavior.** Fail closed for high-risk operations when required authorization checks cannot complete.
- **Audit decisions without secrets.** Record identifiers or hashes and use outcomes; monitor secret appearance and revocation latency.

The model's job is to request an operation through an interface. The broker and executor keep its authority narrow and outside the transcript, including when the call fails. Next in my [context engineering series](https://substack.com/@soypetetech): why authority sufficient to retrieve evidence must not automatically authorize a change.
