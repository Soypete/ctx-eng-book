---
title: Access Is Not Permission for Every Use
module: ch10.04-policy-aware-user-context
scheduled: 2027-02-10
mood: professor
---

A customer asks a support assistant where their package is. The assistant reads the shipping address, finds the stuck delivery, and fixes it. Good. Then a "personalization" job reuses that same address to guess household income and drop the customer into a premium-offers segment.

Nothing in that story broke an access check. The system was allowed to read the address. It was never allowed to use it that way.

This is an invented example, but it is the shape of the bug I worry about most in personalized AI systems. Last time in my [context engineering series](https://substack.com/@soypetetech), I wrote about provenance: recording where each piece of context came from and what was derived from it. Lineage tells you where a value came from. It does not tell you what you may do with it. That is today's problem.

## Read permission answers the wrong question

By **context** I mean everything the application places in front of the model for one request: instructions, retrieved records, user state. Most systems guard context with one question: can this user (or this service) read this record? That question is necessary. It is nowhere near sufficient.

The same address can be fine for resolving a shipment and off-limits for marketing, for inferring income, or for keeping in a long-lived profile. Access says the record may leave the store. It says nothing about the **purpose** (why we are using it right now), the permitted interpretation (what we are allowed to conclude from it), or what happens to it afterward.

I find it useful to split the question three ways, using the framing I use throughout this series:

- **Lexicon:** which records exist and which source is authoritative for them.
- **Semantics:** what a record is allowed to mean here. An address is a delivery location, not an income signal.
- **Pragmatics:** what the system may do with it: show it, infer from it, keep it, act on it.

Read permission lives almost entirely in the first layer. The failures in the opening story live in the other two.

## Bind the contract before you retrieve

The fix starts before retrieval. The **host**, meaning the application code around the model that decides what actually runs, should bind a request contract from trusted sources: the authenticated **principal** (who is asking), the user they represent, the tenant, the purpose, the requested operation, the consent or policy basis, the retention class, and the policy version.

The model does not supply any of those values. If the model can write `purpose: marketing` into a request to one of your tools and have it believed, you don't have a policy. You have a suggestion box.

A purchasing **agent**, a model that proposes actions such as buying something and lets the host carry them out, makes this concrete. Handing it a credit card gives it a credential, not an authorization contract. The governed version says: this principal, for conference supplies, office and event merchants only, at most $500 per transaction and $2,000 total, expiring in eight hours, with confirmation above $250. Even that object is only a proposal until a trusted **policy decision point** (ordinary code that answers allow or deny from trusted facts, without asking the model) validates it and the payment boundary enforces every limit. The model can propose a purchase inside the envelope. It cannot widen the envelope by writing a bigger number.

## Push the decision into the stores

You won't get one universal policy layer in front of every store, and you may not want one. Define one decision contract, then translate it into whatever each store can actually enforce: page permissions, row policies, filtered indexes, API scopes, checks inside the tool.

The **assembler** is the host code that gathers records from your stores and builds the model's context. Each **adapter** (the code that queries one store for the assembler) should report whether a requested restriction was *enforced*, *unsupported*, or *failed*. "Unsupported" is not permission. When a store can't filter by purpose, the assembler can pick a different source, narrow the task, or stop. That last option is what I mean by **failing closed**: when in doubt, deny. It should not quietly pass the rows through and hope.

![Request flow: the host binds the contract, adapters report enforcement, and a purpose-and-use check decides what the model sees and what is never stored or derived.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.04-policy-aware-user-context/diagram-1.png)

*Notice the two red exits: one for a store that can't enforce the rule, and one for uses (storing, inferring) that the purpose doesn't allow, even when reading was fine.*

## Make "purpose and use" executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.04-policy-aware-user-context) is a tiny policy decision point. Each field's policy lists which purposes may use it, and for each purpose, which uses: placing it in the model's context for this request, persisting it to memory, or inferring new state from it. Here, `b` is the host-built request contract and `p` is one field's policy:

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

The tests check four things. The same address is admitted for shipment support and dropped for marketing. Permission to put it in context is not permission to persist it or derive from it. Revoked consent and a stale policy version deny. And an adapter that reports "unsupported" stops assembly instead of leaking the row. The example has no real policy engine, authentication, or store-side filters; it isolates the decision so you can see it.

## Govern what the system derives and keeps

Personalization rarely stops at reading. It derives: preference summaries, segments, inferred relationships, risk scores. Each derived value needs its own permitted purpose, a record of its sources, a label that says "inferred," an expiration, and a way for someone to correct it. A model's guess should not silently become an authoritative profile field. That is how "probably likes premium offers" ends up overriding the setting the user actually chose.

Minimize two things separately: what goes into this request's context, and what you retain. A field can be fine for one call and forbidden in memory. A durable preference can be retained and still be irrelevant to this task. When consent changes or a user asks for deletion, that change has to reach caches, search indexes, summaries, and evaluation datasets too, not just the primary table.

## Test the transitions, not just the happy path

Most policy bugs show up when something changes. I'd want tests for consent granted then revoked, a user moving tenants, a purpose switching from support to marketing, an inferred preference contradicting an explicit setting, cached context surviving logout, and a derived summary whose source record expired.

Then measure: purpose mismatches, unauthorized inclusions, stops on unsupported enforcement, minimization violations, inferences promoted to facts, revocation latency, and deletion completion. A reliable system can answer not only "was this user allowed to read it?" but "was this use, inference, retention, and disclosure permitted here?"

## Guidelines

1. **Bind purpose, principal, and policy version in the host before retrieval.** Reject any of those values when they arrive from model output.
2. **Check purpose and use together.** Test that a field admitted for one purpose is dropped for another.
3. **Treat "unsupported" enforcement as a stop.** Assert that the assembler fails closed when an adapter can't apply a restriction.
4. **Decide context and retention separately.** Test that a field permitted in context is not written to memory without its own permission.
5. **Label derived state as inferred, with sources and an expiry.** Never let an inference overwrite an explicit user setting.
6. **Propagate revocation and deletion everywhere the data went.** Test caches, indexes, summaries, and eval sets, not just the source table.

Personal context is governed data access. Read permission gets the record out of the store; purpose, use, and retention decide whether it belongs in front of the model, in memory, or nowhere. Next in the [series](https://substack.com/@soypetetech), I'll look at how to measure whether the evidence you need to audit those decisions actually survived assembly.
