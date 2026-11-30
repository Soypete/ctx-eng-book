---
title: Your Graph Edge Forgot the Contract
module: ch08.01-schemas-taxonomies-and-ontologies
scheduled: 2026-12-28
mood: confused
---

A buyer asks the procurement assistant whether Acme can ship bolt-17 to the west warehouse. Its knowledge graph, a store of entities and the named relationships between them, has an edge: `acme supplies bolt-17`. The assistant says yes.

This is an invented failure, but every part of it is ordinary. The only contract with that vendor covered the east region, and it ended in July. There are also two vendors named Acme. The edge was precise, inspectable, and wrong for this question.

The previous post in my [context engineering series](https://substack.com/@soypetetech) argued that **semantics**, meaning what your records and relationships mean for this task at this time, sits between collecting context and acting on it. This post is about the first design decision in that layer: **the representation you choose decides which distinctions survive long enough for the model to see them.**

## Inference is not a contract

A language model can read "purchase order," "vendor," and "approval" and infer plausible relationships among them. That is a useful language skill. It is not an application contract.

A procurement system still has to say which identifier denotes the vendor, which line items belong to the order, which approval policy applies, and what state permits fulfillment. If those answers live only in prose, the model has to reinvent the domain's vocabulary on every call. Sometimes it guesses well. "Sometimes" is not a reliability property.

**Semantic modeling** moves those decisions out of incidental prose and into shared identifiers, named relationships, constraints, and provenance (the record of where an assertion came from) that a program can query and test. The model can still interpret what comes back. It just stops being the place where the domain is defined.

That narrows the set of meanings your system will accept. It does not make the model deterministic, and it does not make the source data true. I'll come back to that.

## Three tools that get called one name

People use "schema," "taxonomy," and "ontology" as synonyms, which makes design meetings longer than they need to be. They do different jobs:

- A **schema** defines the shape of data: fields, types, keys, required values.
- A **taxonomy** organizes concepts into a controlled classification, usually a hierarchy.
- An **ontology** states which concepts and relationships a domain recognizes, plus rules (axioms) that let systems share an interpretation or derive new statements.

A support-ticket JSON schema can require `customer_id` and `opened_at`. A taxonomy can file the ticket under `billing > duplicate_charge`. An ontology can distinguish a reported charge from a settled transaction and relate both to an account across systems.

Most projects need the first one. Some need the second for retrieval filters. An ontology earns its cost when several teams or systems must share relationship meaning, when traversal depends on that meaning, or when software reasons or validates with it. Calling every typed record an ontology adds no reliability. It adds meetings.

Pick the smallest representation from the decision it has to support. Write the **competency question** first: the concrete question the model must let you answer, such as "which policy version governed this transaction when it committed?" If a question that spans several relationships can already be answered by embedding search plus keyword search plus a reranking model, you have not yet shown that you need a graph.

## Identity before relationship

Back to Acme. An edge is only as good as its endpoints. The string "Acme" might be a vendor, a customer, a product line, or a different company entirely. An edge attached to the wrong Acme is precise but false.

So identifiers need a documented namespace and an owner. `vendor:acme-industrial` is a decision someone made and can defend; "Acme" is a display name. When several source systems each have their own ID for the same company, mapping them to one entity is itself an assertion, with provenance and time bounds. A globally shaped identifier does not prove global identity.

Relationship names need the same discipline. If `supplies` means "has an active contract to supply" in procurement and "appeared in a historical shipment" in analytics, reusing the label hides a contract mismatch. Each relationship type should have a definition, expected participants, a time meaning, and a source of authority.

## A triple is sometimes too small

The edge in the opening is a **triple**: subject, predicate, object. RDF, the graph data model standardized by the W3C (the web's standards body), made that shape popular:

```text
vendor:acme-industrial  procurement:supplies  product:bolt-17
```

That is fine for discovery. It is not enough to approve an order. The decision also needs region, effective dates, and the contract that says so. Those facts describe the *supply assertion*, not either endpoint, so there is nowhere on the triple to put them.

The fix is to give the assertion its own identity. You can use a relationship with properties, an intermediate agreement node, or an RDF pattern that names the statement. Which one depends on your queries. In every case, the qualifiers become data:

```text
supply-agreement:981
  supplier       vendor:acme-industrial
  product        product:bolt-17
  region         region:east
  effectiveFrom  2026-01-01
  effectiveTo    2026-07-01
  source         contract:44
```

This is not a rejection of triples. It is recognizing that attribution, quantity, and time are often first-class domain data. Flatten them and you force the model to reconstruct meaning the source system already had.

![A supply agreement node links vendor, product, region, effective dates, and source contract; the order check consults the agreement and refuses a west-region order the flat edge would have approved.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.01-schemas-taxonomies-and-ontologies/diagram-1.png)

*Notice that the dotted flat edge connects the same vendor and product but carries none of the fields the order check needs.*

## The decision reads the agreement, not the edge

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.01-schemas-taxonomies-and-ontologies) puts both shapes side by side with invented data. No graph database and no model call, because the point is the shape of the assertion, not the storage product. `Agreement` is the record above; `Validate` rejects one that is missing any field the decision needs. The order check looks like this:

```go
// The decision depends on region and time, so the lookup does too.
func CanSupply(agreements []Agreement, vendor, product, region string, at time.Time) (Agreement, error) {
	for _, a := range agreements {
		if Validate(a) != nil {
			continue // invalid records never become evidence
		}
		active := !at.Before(a.EffectiveFrom) && (a.EffectiveTo.IsZero() || at.Before(a.EffectiveTo))
		if a.Supplier == vendor && a.Product == product && a.Region == region && active {
			return a, nil
		}
	}
	return Agreement{}, fmt.Errorf("no active agreement: %s %s %s at %s",
		vendor, product, region, at.Format("2006-01-02"))
}
```

The tests assert that the flat edge says yes to a west-region order and to an expired term while `CanSupply` refuses both, that an approved answer returns its source contract, that the name "Acme" fails to resolve when it matches two vendors, and that an agreement missing its source never authorizes anything. When the answer is yes, the model gets `contract:44` to cite instead of a bare edge to trust.

## Describe, infer, validate: three different jobs

Semantic models get asked to do three things:

1. **Description** gives systems shared terms and relationship definitions.
2. **Inference** derives new statements from asserted facts and axioms.
3. **Validation** checks data against operational acceptance rules.

Don't assume one technology does all three with the same semantics. The W3C ontology standards, RDF Schema and OWL, generally reason under an **open-world assumption**: missing information is not false, it is just unknown. Declare that a supplier must be a vendor, and a reasoner (the software that applies those axioms) may *infer* that whatever appears as a supplier is a vendor instead of rejecting the bad record.

A rule like "every active order belongs to exactly one tenant," where a tenant is the customer account that owns it, is a **closed-world** requirement: if the tenant is missing, the record is wrong, not merely incomplete. It needs a validation boundary you choose and test: application code, a database constraint, or a shapes language such as SHACL, the W3C standard for checking graph data against required structure. The `Validate` function above is that boundary in miniature.

Keep the jobs separate and you avoid a nasty category error. An ontology can tell you what follows from your statements without proving those statements are true, current, or authorized. Validation can reject a malformed record without proving an accepted one matches reality.

## Explicit does not mean correct

A graph makes asserted relationships inspectable, traversable, and governable. That beats asking a model to rediscover domain structure from paragraphs. It can still hold stale facts, bad identity merges, extraction errors, gaps, and edges nobody was authorized to see.

So keep the claim narrow. Semantic modeling makes decision-relevant meaning available to engineering controls. Reliability comes from the whole system around it: source authority, identity resolution, validation, versioning, scoped retrieval, and evaluation.

## Guidelines

1. **Write the competency question before the model.** Add a concept only when it changes retrieval, validation, authorization, or a decision.
2. **Use the smallest representation that answers it.** Show that a schema or taxonomy fails before you build an ontology or a graph.
3. **Resolve identity before you add edges.** Reject a display name that maps to more than one ID instead of picking one.
4. **Define every relationship type.** Write down its participants, time meaning, and source authority; never reuse a label for two meanings.
5. **Give qualified assertions their own identity.** When a decision needs region, dates, or source, store them on the assertion, not in a prompt.
6. **Validate closed-world rules where they are enforced.** Test them with valid and invalid records; don't expect open-world inference to reject bad data.
7. **Version the semantic model.** Track which queries and tools depend on each term, and deprecate a changed meaning explicitly.

An edge tells you two things are related. A decision needs to know how, where, since when, and on whose authority. Next in the [series](https://substack.com/@soypetetech), I'll take the standards apart (RDF, OWL, SHACL, and SPARQL, the graph query language) and assign each invariant to the mechanism that actually enforces it.
