---
title: Access Is Not Permission for Every Use
subtitle: Bind purpose before retrieval, then enforce separate permissions for context, inference, and retention.
module: ch10.04-policy-aware-user-context
mood: professor
scheduled: 2027-02-10
---

A customer asks a support assistant where their package is. The assistant reads the shipping address and resolves the shipment. Then a personalization job reuses that address to guess household income and target marketing offers.

Nothing in this invented story broke an access check. The system was allowed to read the address. It was never allowed to use it that way.

This is the bug I worry about in personalized AI systems: an authorized read becoming permission for everything downstream. Last time in my [context engineering series](https://substack.com/@soypetetech), I wrote about provenance: recording where each piece of context came from and what was derived from it. Lineage tells you where a value came from. It does not tell you what you may do with it. I want the application to answer a more specific question: **is this field permitted for this purpose and this use?**

## Read permission is only the beginning

By **context**, I mean what the application places in front of the model for a request: instructions, retrieved records, and user state. Read permission answers whether someone may access a record. **Purpose** answers why the application is using it now. **Use** answers what the application will do with it: show it to the model, derive new state from it, retain it, or act on it.

For shipment support, the address is a delivery location. Permission to use it there does not authorize interpreting it as an income signal, putting the customer in a marketing segment, or keeping a profile.

Those distinctions need executable checks. A sentence in the prompt saying “respect user privacy” does not supply the application's authorization decision. The application needs to decide what enters context and check what gets disclosed, acted on, or retained afterward.

## Bind the purpose before retrieval

The **host** is the application code around the model that decides what actually runs. Before retrieving personal state, it should bind a request contract from trusted sources. That contract identifies the authenticated **principal**, meaning who is asking; the represented user; the tenant, meaning the organizational boundary; the purpose; and the requested operation. It also carries the consent or other policy basis, retention class, policy version, and jurisdiction where relevant. The retention class specifies how the data may be kept; the policy version identifies the rules being applied.

Where does purpose come from? In the shipping example, the trusted calling workflow is shipment support. The authenticated session supplies identity; the host binds that workflow's purpose before retrieval. A purpose supplied by the client or the model is not, by itself, trusted authority.

If the model can write `purpose: marketing` into a request to one of your tools and have it believed, you don't have a policy. You have a suggestion box.

The same distinction applies when retrieved text tries to redirect the model. Input checks for prompt injection—text attempting to make the model follow unauthorized instructions—belong alongside the trusted contract. The text does not get to rewrite who is asking or what they are authorized to do.

## Make each store report what it enforced

The **assembler** is the host code that gathers records and builds the model's context. An **adapter** is the code it uses to query a particular store.

I would define a common decision contract, then translate it into mechanisms each store can uphold: page permissions, row policies, filtered indexes, API scopes, or checks inside a tool. A common contract does not require every store to use the same enforcement mechanism.

Each adapter should report whether the requested restriction was **enforced**, **unsupported**, or **failed**. Unsupported means the store could not apply it; failed means enforcement did not succeed. Neither is permission to pass the records through.

The assembler can choose an eligible source, narrow the task, or stop. That is **failing closed**: uncertainty about enforcement does not become access. If the shipping-address source cannot uphold the requested restriction, the support workflow must handle that failure before the address reaches context.

![The host binds the request contract, adapters report enforcement, and purpose-and-use checks govern context, derivation, and retention.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.04-policy-aware-user-context/diagram-1.png)

*Notice the separate denial paths for unsupported enforcement and forbidden uses, followed by checks on the model's output.*

## Put the address through the decision

A **policy decision point** is ordinary code that returns allow or deny from trusted facts. The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.04-policy-aware-user-context) isolates that decision and the assembler's response.

Its `Binding` is the host-built request contract. Its `FieldPolicy` lists permitted purposes and uses for a field, plus a policy-basis flag and version. The address policy allows shipment support to place the address in context. It grants no marketing use, persistence, or derivation of new state.

The example names those uses `UseInContext`, `UsePersist`, and `UseInfer`. Here, `b` is the binding, `p` is the field policy, and `use` is the operation being checked:

```go
// The host builds b from the session; the model never fills these fields.
func Decide(b Binding, p FieldPolicy, use Use) Decision {
	if !p.Consent {
		return Decision{false, "policy basis revoked"}
	}
	if p.Version != b.PolicyVersion {
		return Decision{false, "stale policy version"}
	}
	for _, u := range p.Purposes[b.Purpose] { // purpose AND use, not just "can read"
		if u == use {
			return Decision{true, "permitted"}
		}
	}
	return Decision{false, string(use) + " not permitted for " + b.Purpose}
}
```

The tests admit the address for support, deny it for marketing, and deny persistence and derivation even when context use is allowed. They also check revoked policy basis, mismatched policy versions, and an adapter reporting unsupported enforcement.

There are deliberate limits here. The policies live in an in-memory map; this is not a policy distribution system. `Consent` is a simplified flag on the field policy, not an implementation of consent for a particular user and purpose. A version mismatch denies, including during a rollout where the binding and policy disagree. Authentication, store-side enforcement, deletion propagation, and audit logging are outside the example.

## Govern what leaves the model, too

Checking `UseInfer` does not inspect the model's internal reasoning. The executable boundaries shown here are what enters context and what the application accepts afterward: outputs, actions, and persisted state. Read the diagram's “not derived” denial as refusing an unauthorized derivation in the application, not as a guarantee about what the model thinks.

A marketing segment derived from the address is new state. It needs a permitted purpose, **source lineage**—a record of the sources it came from—an authority label identifying it as inferred, an expiration, a correction path, and rules for reuse. Deriving a segment does not supply permission to use it for marketing. I would require that decision explicitly before accepting the derived state.

That authority label matters when a model's guess conflicts with a user's explicit setting. An inference should not silently become the authoritative profile field.

Minimize active context and durable retention separately. The address may be permitted for this support request and forbidden in memory. Conversely, a retained account preference may be unnecessary for this request. Consent changes and deletion must reach caches, indexes, summaries, and evaluation datasets too. Source lineage connects that requirement to the derived summaries whose parents changed or expired.

## Test the permission as it changes

I would start with the transitions in the module: consent granted then revoked, a user moving tenants, support changing to marketing, an inferred preference conflicting with an explicit setting, cached context after logout, and a derived artifact whose source expires.

Make the unsupported-enforcement case observable first. The example returns a failure reason and no admitted context when an adapter cannot enforce the restriction. Count those stops as unsupported-enforcement stops; test that the failure actually prevents assembly. A reported restriction without a stopped request is not the behavior we wanted.

For derived-state promotion, test whether an inferred preference can become authoritative when an explicit setting contradicts it. For deletion completion, check the downstream copies and derived artifacts, not just whether the source row disappeared. These checks turn the opening failure into behavior the team can verify.

## Guidelines

1. **Bind identity, purpose, and policy version before retrieval.** Accept authority from trusted sources, not client or model assertions.
2. **Check purpose and use together.** Test the same address under support and marketing, then test context, persistence, and derivation separately.
3. **Stop when enforcement is unsupported or failed.** Assert that the assembler returns no context from that attempt.
4. **Check outputs, actions, and persistence after context assembly.** Do not treat admission to context as approval for downstream use.
5. **Keep derived state labeled and traceable.** Require a permitted purpose, sources, expiration, correction path, and reuse rules before accepting it.
6. **Test revocation and deletion across downstream copies.** Include caches, indexes, summaries, and evaluation datasets.

Read permission starts the decision. Purpose, permitted interpretation, and use determine whether the address belongs in this request, a derived record, or memory. I want that distinction enforced where the application retrieves, discloses, acts, and persists. Next in the [context engineering series](https://substack.com/@soypetetech), I'll look at whether the evidence needed to audit those decisions survives context assembly.
