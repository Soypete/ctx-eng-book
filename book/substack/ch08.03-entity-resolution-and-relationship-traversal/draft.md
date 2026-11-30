---
title: The Right Edge to the Wrong Customer
module: ch08.03-entity-resolution-and-relationship-traversal
scheduled: 2027-01-01
mood: confused
---

A support assistant is asked what a customer ordered last month. It looks the customer up in a knowledge graph, where records are nodes and typed relationships between them are edges, and follows a perfectly modeled `placed` edge from an account to an order and answers confidently. The order belongs to the customer's roommate, because two records were merged on a shared email address.

That example is invented, but the shape is real. The edge was correct. The endpoint was wrong. And everything the assistant read after that point was somebody else's data, delivered with the authority of a clean graph query.

This post is part of my [context engineering series](https://substack.com/@soypetetech), where context engineering means deciding what information a model sees, where it came from, and who was allowed to see it. Last time I pulled apart RDF, OWL, SPARQL, and SHACL, the W3C standards for describing, reasoning over, querying, and validating graph data, and asked which one actually enforces which rule. All of that assumes the identifiers point at the right thing. This post is about what happens when they don't.

My argument: graph retrieval is reliable only when "these records are the same customer" is a reversible, evidence-bearing assertion, and when walking the graph is a scoped, authorized query plan instead of "grab everything nearby."

## Same name, same email, different person

Your CRM has `customer-123`. Billing has `account-456`. Support has `requester-789`. They might be one person, a household, a business account, or three unrelated people who happen to share a last name and an inbox.

**Entity resolution** is the process of deciding which records refer to the same real-world thing under a stated policy. It sounds like data cleanup. It isn't. In an AI system, a false merge leaks one person's orders into another person's context. A missed match hides evidence the model needed to answer correctly. Both failures look like a confident, well-formatted answer.

The tempting fix is a matching score and a threshold: the names are nearly identical, the emails match, merge them. The problem is that most of those signals are weaker than they look.

## Tier your evidence, route your decisions

Not every signal deserves the same trust:

- A source-owned identifier or a verified cross-system link (the customer logged in and connected the accounts) can support automatic acceptance.
- Email, phone, address, and name can generate candidates, but they get shared, recycled, mistyped, and changed.
- Fuzzy string, phonetic, and embedding similarity can rank candidates. They rarely justify a merge on their own.
- Shared neighbors in the graph (same employer, same address, same service) can mean a household or a coworker rather than the same person.

So I use thresholds to route decisions, not to manufacture certainty. A strong tier accepts a reversible link. An ambiguous tier goes to review, or stays unresolved, which is a perfectly good answer. A reject tier keeps the records separate.

The word doing the work there is *reversible*. Don't overwrite source records into one merged row. Keep each source record and link it to a domain identity through an **assertion**: a small record saying which source record represents which entity, by what method, with what evidence, under which policy version, and with what status. If the link was wrong, you revoke the assertion. If the policy changes, you replay it. The source records were never destroyed.

The unified customer is a governed view over source records, not a new source of truth for every attribute. Billing can stay authoritative for plan state while the CRM stays authoritative for contact preferences.

![Source records pass through an identity decision by evidence tier; only a verified link produces a reversible assertion, and only that assertion starts an authorized traversal that returns bounded paths to the model.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.03-entity-resolution-and-relationship-traversal/diagram-1.png)

*Notice that weak signals end in review, not in the graph walk, and that traversal has its own exit for edges it refused to follow.*

## Traversal is a query plan, not a stroll

Once you have a trustworthy starting identity, **traversal** (following edges from node to node) selects the connected evidence the model will see. Question-answering systems often call the first half of this **entity linking**: find the nodes the question is about, then pull a small neighborhood around them, usually limited to some number of hops, *k*. That vocabulary is fine. The graph still isn't the authority. The source-backed record, the identity policy, and traversal authorization decide whether a path may enter context.

A reliable traversal names, up front:

- the authenticated starting entity and the purpose of the walk;
- which relationship types it may follow, and in which direction;
- time and source-authority filters;
- maximum depth, paths, nodes, cost, and latency;
- authorization checks for nodes, edges, and any source data it fetches;
- how it handles cycles and duplicates;
- the **provenance** each returned path must carry: which system asserted each edge.

Authorization has to happen *during* expansion. Filtering the final subgraph is too late: intermediate nodes have already influenced ranking, leaked through counts, or triggered remote fetches. And a visible edge does not authorize the object it points to. You can be allowed to see that a shipment was handled by a carrier without being allowed to read the carrier's record.

For known business questions, use typed patterns. "Which services depend on this database?" follows `depends_on` edges in reverse under an environment and tenant scope. (A **tenant** is one customer organization whose data must stay separate from every other's.) Variable depth is fine there because the relationship type and the stopping rule are known. Open-ended discovery needs stricter budgets: fan-out grows fast, cycles repeat paths, and hub nodes with huge numbers of edges swallow the results. Record what you pruned, so a missing answer can be diagnosed instead of guessed at.

Graph traversal and semantic search aren't rivals, either. Search can find an incident document nobody linked; traversal can follow an explicit dependency chain. Both are ways to generate candidates, and both need scope, evaluation, and a path back to authoritative evidence.

## What that looks like in code

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.03-entity-resolution-and-relationship-traversal) has two parts. A resolver accepts only verified links and sends shared-email and similar-name candidates to review. A traversal function walks an invented order graph under a `Plan`: the tenant making the request, the allowed relationship types, a depth limit, and a node budget. Here is the check that runs on every edge before the walk follows it:

```go
// Decide before expanding; filtering the final subgraph is too late.
switch {
case !p.Allowed[e.Type]:
	excluded = append(excluded, Exclusion{e, "type not allowed"})
	continue
case g.Nodes[e.To].Tenant != p.Tenant:
	excluded = append(excluded, Exclusion{e, "unauthorized node"})
	continue
case visited[e.To]:
	continue // cycle or duplicate
case len(visited) >= p.MaxNodes:
	excluded = append(excluded, Exclusion{e, "node budget"})
	continue
}
```

Running it prints two accepted records, one requester held for review, three paths, and two exclusions: an embedding `similar_to` edge the plan doesn't allow, and a partner carrier in another tenant. The tests check that weak signals never produce a merge, that the reviewed requester's ticket never reaches context, that a revoked link keeps its evidence and policy version, and that cycles and budgets end the walk. It's all in memory with fake data. Real review queues and per-edge authorization policies are bigger, but the order of operations is the point.

## Test identity and traversal together

An evaluation that assumes perfect identities skips the most consequential failure. Test the whole chain: resolve the starting record, run the authorized path pattern, retrieve source-backed facts, assemble a bounded subgraph, and check the answer against expected evidence.

Then break it on purpose. Inject a false candidate merge, a split identity (one person left as two entities), a revoked edge, a stale relationship, a cycle, a high-degree hub, and a cross-tenant neighbor. Measure false merges and missed matches, unresolved cases, unauthorized expansions, path recall, irrelevant paths, traversal cost, and whether the downstream task still succeeds. Break results out by entity type and consequence: precision matters most where a false match crosses an authorization boundary, while recall can matter more for low-risk discovery. Put common-name collisions, shared inboxes, renamed companies, reused identifiers, transliterated names, and deliberately look-alike records in the test set.

## Guidelines

1. **Never merge on a shared email, phone, name, or neighbor alone.** Route those candidates to review and test that they can't become a starting node.
2. **Store identity as a revocable assertion.** Record method, evidence, policy version, and status; prove a bad link can be undone without touching source records.
3. **Authorize before you expand.** Check tenant and permissions on each node before the walk follows the edge, not on the finished subgraph.
4. **Give every traversal a plan.** Name allowed relationship types, direction, depth, and node budget, and fail the test if a path exceeds them.
5. **Log what the walk refused to follow.** Return excluded edges with a reason so a missing answer is diagnosable.
6. **Evaluate resolution and traversal end to end.** Include a false merge, a split identity, a cycle, a hub, and a cross-tenant neighbor in every test set.

Identity resolution gives traversal its starting point, and traversal amplifies every identity decision that came before it. Reliable graph context depends less on which graph database you own than on whether identity is reversible and path expansion is enforceable. Next in the [series](https://substack.com/@soypetetech), I'll ask the harder question: when is a knowledge graph worth its operational cost at all, compared with the databases, search, and tools you already have?
