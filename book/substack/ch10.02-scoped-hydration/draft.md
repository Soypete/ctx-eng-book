---
title: Authorize Before You Rank
module: ch10.02-scoped-hydration
scheduled: 2027-02-05
mood: professor
---

A support agent at Acme asks the assistant for the refund policy. The assistant says it couldn't find one. Acme has a refund policy. It is sitting in the search index, relevant and permitted, and it never made it into the answer.

Here is what happened. The platform is multi-tenant: many customers, each one a **tenant**, share the same search index. The search ranked every tenant's documents together and kept the top three. All three belonged to Globex, another customer on the same platform, because Globex writes a lot about refunds. Then a filter removed everything Acme wasn't allowed to see. The filter worked perfectly. It removed all three results, and the assistant got an empty list.

This is an invented scenario, and it runs in the companion example below. Nothing unauthorized reached the model. Unauthorized data still decided what the model saw.

## The last post drew the boundary. This one makes every store hold it.

This is part of my [context engineering series](https://substack.com/@soypetetech). In the previous post I argued that personalization is governed data access: the application, not the prompt, decides who is asking and what they may use. That decision is easy to state once. It is hard to keep when the context comes from five different systems.

Some vocabulary first. **Context** is everything the model receives for a task. A **context slot** is one piece of that input with a job, such as "the customer's refund policy" or "recent tickets for this account." **Hydration** is filling a slot with real data from a store. **Scoped hydration** means each slot is filled only from data the current **principal** (the authenticated user, in their tenant, acting for a declared purpose) may use for that purpose.

The product point matters here. Users don't want "memory" as a feature. They want the right current facts, preferences, and history for this task, under the right authority. Memory stores, search indexes, summaries, and caches are how you build that. If any one of them leaks scope or keeps stale state, the product has failed, even if the memory feature demos well.

## One policy, many enforcement semantics

Your policy might fit in one sentence: Acme support staff may use Acme support documents for support tasks. Your stores don't all speak that sentence.

- A **wiki** has page and space permissions, inherited rules, and exceptions. It has to evaluate them before it returns content *or snippets*.
- A **relational database** can use parameterized predicates, views, or row-level policies. Those only work if the session identity is trusted and you select only the columns you need.
- A **search or vector index** can filter during retrieval only if scope metadata was indexed. ACL changes and deletions have to propagate into it.
- A **graph** has to authorize the starting node, every edge, every intermediate hop, and the records you hydrate at the end.
- An **API** needs the user's delegated identity or a narrowly scoped service credential, and it has to re-check authorization on its side.

You can send all of them the same request envelope, one structure carrying tenant, user, and purpose. That coordinates them. It doesn't make them equivalent. So I want each **adapter**, the code that connects one store to context assembly, to declare a capability contract: which filters it can enforce, how identity is bound, whether authorization affects ranking, and what its failures mean.

If a store can't enforce the scope a task needs, it doesn't get to contribute. Either put a trusted mediation layer in front of it or mark it ineligible for that task.

![A task flows through an adapter's capability contract; stores that can't enforce scope are ineligible, and the rest filter before ranking and report a slot outcome.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.02-scoped-hydration/diagram-1.png)

*Notice that filtering happens before ranking, and the red branch never reaches the context slot.*

## Post-filtering is already too late

The Acme failure is **post-filtering**, search first and filter afterward, in its gentlest form. A search first does **candidate generation**, picking the possible matches, and then ranks them and keeps the **top-k**, the best k results. Filtering after that is insufficient whenever unauthorized candidates can influence ranking, counts, snippets, graph expansion, cache keys, or timing. They took all three slots in my example. In a sloppier system they show up as "3 more results you can't see," a snippet in a hover card, or a count that tells you a document exists.

So push tenant, principal, purpose, and classification constraints into candidate generation: before or during search, not after. When Acme's index applies tenant scope before ranking, Globex's documents never compete, and the Acme policy is the top result.

Identity has its own trap. "Connect to the database as the user" is one design, not a guarantee. With connection pooling, session attributes must be set inside the transaction and cleared reliably. A pooled connection still carrying the previous principal is a cross-tenant failure.

## Denied is not empty

The assembler should keep an outcome for every slot: satisfied, empty, denied, stale, unavailable, or unsupported enforcement. These are different facts.

"Denied" means a document may exist and this principal may not use it for this purpose. "Empty" means there was no permitted match. If you collapse them, the model will confidently tell the user something doesn't exist. "Unsupported" is not permission either. And never respond to a denial by retrying with a stronger service identity. That is privilege escalation with a retry loop.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.02-scoped-hydration) builds the Acme scenario with an in-memory index and invented documents. `Hydrate` fills one slot from one store, where `p` is the principal and `s` is the store's adapter:

```go
func Hydrate(p Principal, s Store, query string, k int) Slot {
	if !s.Caps().FiltersTenant { // ineligible, not trusted
		return Slot{Store: s.Name(), Outcome: Unsupported}
	}
	docs, err := s.Search(p, query, k)
	switch {
	case errors.Is(err, ErrDenied):
		return Slot{Store: s.Name(), Outcome: Denied} // not "no such fact"
	case err != nil:
		return Slot{Store: s.Name(), Outcome: Unavailable}
	case len(docs) == 0:
		return Slot{Store: s.Name(), Outcome: Empty}
	}
	return Slot{Store: s.Name(), Outcome: Satisfied, Docs: docs}
}
```

The tests check four things. Post-filtering the global top three leaves Acme with nothing. Scoped candidate generation returns the Acme document and nothing from Globex. A store without tenant enforcement contributes no context. A wrong purpose returns `denied` while a query with no match returns `empty`. It's a teaching model: no real auth, no row-level security, no graph. It does make the crowd-out failure reproducible.

## Caches and derived paths count too

A visible endpoint doesn't imply a visible relationship. Two public nodes in a graph can be joined by a sensitive edge. A document you may read doesn't give you permission to see its search neighbors.

Caches are the alternate path people forget. A cache entry needs a key that includes the principal and the policy version (which revision of the access rules made the decision), or content that is safe to reuse across scopes. The example's cache key carries tenant, user, purpose, store, query, and policy version, and a test fails if two tenants or two policy versions share an entry. Invalidate on revocation, consent change, source deletion, and policy-version change.

## Test the weakest path

Your enforcement is only as good as the weakest store and the weakest path into it. Test direct lookup, search, snippets, aggregates, graph counts, caches, exports, and error messages. Inject a wrong tenant, revoked access, an inherited wiki exception, a stale index ACL, a leaked pooled identity, and a graph path whose endpoints are public but whose edge is sensitive.

Then measure: how often unauthorized candidates are generated or included, whether denied and empty are reported correctly, how fast revocation propagates, policy latency, cache-scope failures, and required-slot outcomes.

## Guidelines

1. **Authorize before you rank.** Apply tenant, principal, and purpose filters during candidate generation, and test that another tenant's documents can't crowd out permitted results.
2. **Require a capability contract from every adapter.** Mark a store ineligible for a task when it can't enforce that task's scope.
3. **Report denied, empty, and unsupported as different outcomes.** Assert that a denial never reaches the model as "no such fact."
4. **Never retry a denial with a stronger identity.** Fail the slot and surface the outcome.
5. **Key caches by principal and policy version.** Invalidate on revocation, deletion, consent change, and policy change.
6. **Test alternate paths, not just direct lookup.** Cover snippets, counts, graph edges, caches, exports, and pooled connections.

Scoped hydration is reliable when every contributing store can show enforcement under the same authenticated task, not when every store merely receives the same JSON. Next in the [series](https://substack.com/@soypetetech), I'll look at provenance: the record of where each piece of context came from and what was done to it, so you can audit these decisions after the fact.
