---
title: Authorize Before You Rank
subtitle: Every store must enforce the task’s scope before its results compete for context.
module: ch10.02-scoped-hydration
mood: professor
scheduled: 2027-02-05
---

A support worker at Acme asks an assistant for the refund policy. The assistant says it couldn't find one. Acme's policy is in the search index, relevant and permitted, but it never makes it into the answer.

The platform serves multiple customers, each called a **tenant**, through a shared search index. Search ranks every tenant's documents together and keeps the best results. Globex's documents fill that list. Then an access filter removes everything Acme isn't allowed to see.

The filter worked perfectly. It removed every result.

This is an invented scenario, reproduced in the Go example below. Nothing unauthorized reached the model. Unauthorized data still decided what the model saw.

## The boundary belongs inside each store

I treat personalization as governed data access. The application decides who is asking and what they may use. That decision has to survive every store that contributes to the answer.

**Context** is the input a model receives for a task. A **context slot** is a piece of that input with a specific job, such as supplying the customer's refund policy. **Hydration** fills that slot with data. **Scoped hydration** fills it only with resources the active **principal**, the authenticated identity making the request, may use for the declared purpose.

Users want the right current facts and history for their task. Search indexes, memory stores, summaries, and caches are implementation choices. If those mechanisms preserve stale state or weaken access rules, the product has failed even when the answer sounds helpful.

An **adapter** is the code connecting a store to context assembly. I want every adapter to declare a **capability contract**: which actions and filters it can enforce, how it binds identity, whether authorization affects ranking, and what failure means.

A shared **request envelope**, a structure carrying the authenticated tenant, user, and purpose, coordinates those adapters. It doesn't give them capabilities they lack. If a store cannot enforce the scope this task requires, it is ineligible. A trusted mediation layer must supply the missing enforcement before that source can contribute.

## Filter before results compete

**Candidate generation** selects possible matches. Ranking orders them, and **top-k** means keeping the best k results. **Post-filtering** removes disallowed results afterward. That last step is where Acme loses its policy: Globex has already occupied the available positions.

The rule is to apply tenant, principal, purpose, and classification constraints before or during candidate generation. Unauthorized candidates must not influence ranking, counts, snippets, graph expansion, cache keys, or timing. Removing their text at the end cannot undo that influence.

The contract has to describe actual enforcement in each store:

- **Wikis:** evaluate page, space, inherited, and exception permissions before returning content or snippets.
- **Relational databases:** use parameterized predicates, views, or row-level policies with trusted session identity, and select only necessary columns.
- **Search and vector indexes:** index scope metadata and enforce it during candidate generation. Having the metadata is not enough; the retrieval path must use it at the required boundary.
- **Graphs:** authorize starting nodes, edges, intermediate steps, endpoints, and the source records retrieved at the end. Visible endpoints do not make their relationship visible.
- **APIs and tools:** pass delegated identity or a narrowly scoped service credential and recheck authorization on the server.

Database connection pooling adds a particularly annoying trap. Session attributes must be set transactionally and cleared reliably. A pooled connection carrying the previous principal is a cross-tenant failure. “Connect as the user” isn't an enforcement contract by itself.

The boundary also includes cached results. A **policy version** identifies which revision of the access rules governs reuse. Cache entries need principal- and policy-aware keys, or content that is safe to reuse across scopes.

Finally, the **assembler**, the application code collecting context slots, needs explicit outcomes. A slot can be satisfied, empty, denied, stale, unavailable, or unsupported. The diagram shows the eligibility gate and the ordinary retrieval outcomes; freshness still needs checking.

![The authenticated task reaches an adapter capability check; unsupported stores are excluded, while eligible stores filter before ranking and use scoped caching.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.02-scoped-hydration/diagram-1.png)

*Notice that an ineligible store never contributes, and permitted candidates are filtered before ranking.*

## Make the gate executable

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.02-scoped-hydration) reproduces the Acme failure using invented documents and an in-memory index. Its `Hydrate` function fills a slot: `p` is the principal, `s` is the store adapter, and `k` limits the returned results.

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

That capability check is deliberately narrow. It checks tenant filtering; it isn't a complete implementation of the contract above. Inside `Search`, the example rejects a disallowed purpose before collecting candidates, then excludes other tenants before sorting and limiting the results. A production adapter must establish every enforcement capability the task requires.

The tests make the distinction concrete. Ranking globally and then filtering loses the permitted Acme document. Scoped candidate generation returns it without Globex documents. An adapter without tenant enforcement contributes nothing. A disallowed purpose produces `Denied`; a query without a match produces `Empty`.

This demonstrates the ordering failure and the eligibility gate. It does not demonstrate real authentication, database policies, graph authorization, or freshness enforcement. I wouldn't mistake a passing in-memory test for evidence that a production store enforces the same boundary.

## Keep outcomes honest without leaking existence

“Denied” means policy refused access. “Empty” means retrieval found no permitted match. Neither justifies telling the user that a fact does not exist. “Unsupported” means the store cannot enforce the required scope; it is not permission to try anyway.

Preserve these distinctions in the assembler. That does not make every internal outcome safe to disclose to the model or user. Counts and error messages are access paths too. Apply the same scope rules to what they reveal, and don't turn a denial into confirmation that a particular document exists.

Never retry a denial using a stronger service identity. That is privilege escalation with a retry loop.

Freshness belongs to this boundary as well. An **access-control list**, or ACL, records permissions. When permissions change at the source, the index must receive that change; source deletions must propagate too. A stale index ACL cannot establish current permission just because the document still matches the query.

Cache invalidation must cover revocation, consent changes, source deletion, and policy-version changes. The example tests separation between tenants and between policy versions. It does not prove that revocations reach every derived path, such as an index, summary, or cache built from the source. Test stale index permissions and cached access explicitly, and preserve a stale outcome instead of quietly treating old state as current authority.

## Guidelines

1. **Require an enforcement contract from every adapter.** Exclude stores that cannot enforce the task's scope unless trusted mediation supplies it.
2. **Authorize before ranking.** Reproduce the crowd-out failure and verify that other tenants' documents cannot displace permitted candidates.
3. **Bind identity throughout retrieval.** Check pooled session attributes and server-side authorization, not just the incoming request envelope.
4. **Preserve slot outcomes without disclosing protected existence.** Test denied versus empty internally and inspect what counts, snippets, and errors reveal externally.
5. **Never escalate identity to retry a denial.** Keep the denied slot from becoming a broader query.
6. **Test freshness and alternate paths.** Exercise stale index permissions, revocation, scoped caches, graph relationships, and exports as well as direct lookup.

I trust scoped hydration when every contributing store can demonstrate enforcement for the authenticated task. Sending the same attributes to every backend is only the start; each adapter has to hold the boundary before results compete. Next in the [context engineering series](https://substack.com/@soypetetech), I'll look at provenance: the record of where context came from and how it was transformed, so these decisions can be audited.
