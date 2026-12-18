---
title: The Right Edge to the Wrong Customer
subtitle: Reliable graph context starts with reversible identity decisions and authorization at every step.
module: ch08.03-entity-resolution-and-relationship-traversal
mood: confused
scheduled: 2027-01-01
---

A support assistant can follow the right relationship and still retrieve the wrong customer's orders. In a knowledge graph, records are nodes and typed relationships between them are edges. A perfectly accurate `placed` edge is no help if a shared inbox convinced your system that two different people were the same customer.

The edge was correct. The endpoint was wrong. Now somebody else's data is model context: the information the model receives to answer a question.

Last time in this series, I separated what an ontology lets a reasoner conclude from what a validator lets an application refuse. Both assume the identifiers point at the right thing. This post is about what happens when they don't.

I care about this because identity decisions don't stay in the matching pipeline. Every relationship we follow afterward amplifies them. My rule is to preserve the evidence behind an identity decision, make that decision reversible, and check authorization as we follow each relationship.

## A shared inbox is a candidate, not a customer

**Entity resolution** means deciding which records represent the same real-world thing under a stated policy. Your customer relationship management system, or CRM, has `customer-123`. Billing has `account-456`. Support has `requester-789`. They might represent one person, a household, a business account, or unrelated identities.

A false merge can put one person's orders into another person's context. A missed match can hide evidence needed for the answer. A clean-looking graph doesn't settle either problem.

I use evidence tiers to route decisions:

- A source-owned immutable identifier or verified cross-system link may support automatic acceptance.
- Email, phone, address, and name can suggest candidates, but people share, recycle, mistype, and change them.
- Fuzzy string matching and embedding similarity—comparing vector representations of records—can rank candidates without proving identity.
- Shared graph neighbors can mean a household, employer, or common service rather than the same person.

A strong tier accepts a reversible link. An ambiguous tier goes to review or stays unresolved. A reject tier keeps records separate. Thresholds route decisions; they don't manufacture certainty. “Unresolved” is a useful result when the alternative is confidently retrieving the wrong person's data.

## Keep the source records; store the decision

An **assertion** is a record of the decision to link a source record to a domain identity: the identifier used to group records for this customer. Preserve the original records instead of overwriting them into one merged row.

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.03-entity-resolution-and-relationship-traversal) is an in-memory, invented support scenario. Its `Assertion` has these fields; here's the accepted billing link:

| Field | Value | What it records |
| --- | --- | --- |
| `Entity` | `customer:789` | The domain identity |
| `Record` | `billing:account-456` | The preserved source record |
| `Method` | `verified_account_link` | How the link was established |
| `Evidence` | `identity-link:event-981` | An evidence reference stored in a list |
| `PolicyVersion` | `customer-resolution-v3` | The policy used for the decision |
| `Status` | `accepted` | Whether the record currently belongs in the resolved view |

The graph's relationships still connect source records. The resolver's `Records` method selects only accepted records as starting points for retrieval. A support requester with a shared email and similar name stays under review, so its ticket never enters the returned paths.

Calling `Revoke("customer:789", "billing:account-456")` changes the accepted assertion's status to `revoked`. The next `Records` call leaves billing out. The assertion retains its evidence reference and policy version, so the decision remains auditable.

That is the demonstrated reversal. The program doesn't snapshot evidence, replay old decisions, or invalidate previously assembled context. An evidence reference alone doesn't demonstrate that the evidence remains available as it was when the decision was made. I would not call this a complete replay system.

The unified customer is a governed view over source records. Billing can remain authoritative for plan state while the CRM remains authoritative for contact preferences. Keep the features and policy versions needed to audit decisions without retaining unnecessary sensitive data.

## Every step needs a plan

**Traversal** means following edges from node to node. A returned path is a sequence of those edges. Its **provenance** identifies which system asserted each relationship.

Resolution determines where traversal starts; it doesn't grant permission to follow everything nearby. A **tenant** is a customer organization whose data must stay separate from other organizations' data. Tenant scope belongs in the traversal plan, along with the authenticated starting identity, the question's purpose, permitted relationship types and directions, and limits on the walk.

![Source records pass through an identity decision; verified links produce reversible assertions, weak signals go to review, and authorized traversal returns bounded paths or exclusions.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.03-entity-resolution-and-relationship-traversal/diagram-1.png)

*Notice that weak identity evidence stops before traversal, while refused relationships leave an exclusion reason.*

In the example, application code constructs `orderPlan()`. It permits specific outgoing relationship types, sets `MaxDepth` to 3 steps, and sets `MaxNodes` to 20 visited nodes. Those are demonstration settings, not recommended production defaults. The program doesn't let a model choose its starting identity or widen the plan through tool arguments.

Authorization must happen during expansion, before following an edge. Filtering the finished result is too late if intermediate nodes have already influenced ranking, leaked through counts, or triggered source-data fetches. A visible relationship also doesn't authorize the object it points to.

Here is the check from `traverse.go`. `p` is the plan, `g` the graph, and `e` the edge being considered. `visited` tracks nodes already reached; `excluded` records refused edges and their reasons.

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

The tenant comparison is this example's authorization boundary. It does not implement per-user permissions, per-edge authorization policies, or authorization for fetched source data. Those checks belong in a real traversal plan too.

Provenance and freshness need separate attention. The example labels an embedding-generated `similar_to` edge with source `embeddings`; the plan refuses that relationship type. Knowing where an edge came from doesn't make it authoritative. Likewise, an allowed relationship can be stale. The broader plan needs time and source-authority filters; this program's edges record their source but have no temporal validity fields or freshness checks.

Run `go run .` from the [example directory](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.03-entity-resolution-and-relationship-traversal) to see the accepted records, returned paths, and exclusions. One printed exclusion is `excluded shipment:77 -handled_by-> carrier:partner-5: unauthorized node`. The shipment is reachable; the partner tenant's carrier is refused. These are diagnostic outputs printed by the program, not a demonstrated model prompt. Cycles and duplicates are skipped separately, so the exclusion list isn't a complete account of every skipped edge.

## Start with the failure you can prove

My first test would be the shared-inbox case. The fixture deliberately leaves the requester unresolved. Assert that it never becomes a starting record and that `ticket:55` never appears in the returned paths. The expected evidence is explicit in the fixture; a plausible answer from a model wouldn't prove this boundary held.

Next, test the cross-tenant carrier: no returned path may enter its tenant, and the exclusion must name the authorization failure. Then revoke the billing link: it must disappear from resolved records while its assertion retains the evidence and policy version. The companion tests cover these cases; run `go test .` to check them.

Beyond those boundaries, test stale relationships, a split identity—one person left as separate entities—and hubs, nodes with enough relationships to dominate retrieval. The example already tests cycles and traversal limits. A full evaluation still needs to retrieve source-backed facts and check the downstream answer against expected evidence; this program stops at paths.

## Guidelines

1. **Keep weak matches out of automatic acceptance.** Test that shared-email candidates cannot become starting records.
2. **Preserve source records and revocable assertions.** Verify that revocation removes a record from resolution while retaining its decision evidence.
3. **Authorize before following each edge.** Test a reachable neighbor in another tenant, not just the starting node.
4. **Bound the walk explicitly.** Specify relationship types, direction, depth, and node limits; test cycles and exhausted budgets.
5. **Check source authority and freshness separately.** Include a stale relationship in the evaluation instead of treating provenance as proof of currency.
6. **Return exclusion reasons and test expected evidence.** Verify both what retrieval includes and what it refuses.

I trust graph context when I can explain why a source record belongs to this customer and why each relationship was allowed into the answer. Reversible identity decisions and enforceable traversal belong together. Next in my [context engineering series](https://substack.com/@soypetetech), I'll ask when a knowledge graph justifies its operational cost at all.
