---
title: Your Graph Edge Forgot the Contract
subtitle: The representation you choose decides which distinctions survive long enough for the model to see them.
module: ch08.01-schemas-taxonomies-and-ontologies
mood: confused
scheduled: 2026-12-28
---

A buyer asks the procurement assistant whether Acme can ship bolt-17 to the west warehouse. Its knowledge graph, a store of entities and the named relationships between them, has an edge: `acme supplies bolt-17`. The assistant says yes.

This is an invented failure. The contract covered the east region and ended in July. There are also two vendors named Acme. The edge was precise, inspectable, and wrong for this question.

The previous post in my [context engineering series](https://substack.com/@soypetetech) argued that **semantics**, what your records and relationships mean for this task at this time, sits between collecting context and acting on it. Here's the first design decision in that layer: **the representation you choose decides which distinctions survive long enough for the model to see them.**

## Start with the question you need to answer

A language model can infer plausible relationships among “purchase order,” “vendor,” and “approval.” That is useful. It is not an application contract. Your system still has to define which vendor, which approval policy, and which state permits fulfillment. “Sometimes the model guesses well” is not a reliability property.

**Semantic modeling** puts those decisions into shared identifiers, named relationships, constraints, and provenance—the record of where an assertion came from—that programs can query and test.

I start with a **competency question**: a concrete question the representation must let the system answer. Here it is: “Does this vendor have an active agreement for this product, region, and order date, and which contract supports that answer?”

That question tells me what must survive extraction from the contract. Keep only “Acme supplies bolt-17” and the information loss has already happened before the model receives anything.

People tend to call every fix an ontology. These tools do different jobs:

- A **schema** defines data shape: fields, types, keys, and required values.
- A **taxonomy** organizes concepts into a controlled classification, usually a hierarchy.
- An **ontology** defines domain concepts and relationships, plus rules called **axioms** that support shared interpretation or the derivation of new statements.

A support-ticket schema can require `customer_id` and `opened_at`. A taxonomy can classify the ticket under `billing > duplicate_charge`. An ontology can distinguish a reported charge from a settled transaction and relate both to an account across systems.

Use the smallest representation that answers your question. An ontology earns its maintenance cost when teams or systems need shared relationship meanings or software uses those meanings to reason or validate. Calling every typed record an ontology adds meetings. If your retrieval system already answers the question, demonstrate what a graph improves before adding one.

## Resolve Acme before connecting it

“Acme” is a display name. `vendor:acme-industrial` is an identifier in a namespace—a naming scheme whose scope and owner you can document. A graph edge attached to the wrong Acme is precise but false.

Mapping several source-system IDs to one vendor is itself an assertion. It needs provenance, time bounds, and someone responsible for maintaining it. A globally shaped identifier does not prove global identity.

Relationship names need definitions too. If procurement uses `supplies` for “has an active contract” and analytics uses it for “appeared in a historical shipment,” sharing the label hides a contract mismatch. Define the participants, time meaning, and source authority before sharing the relationship.

## Give the agreement its own identity

The opening edge is a **triple**: subject, predicate, object. RDF, the graph data model standardized by the W3C, the web's standards body, uses this shape. Here the subject is the vendor, the predicate is `supplies`, and the object is the product.

That can answer a discovery question. The order decision needs more. Region, dates, and source contract describe the *supply assertion*, not either endpoint.

Give that assertion an identity. In the invented example, `supply-agreement:981` links `vendor:acme-industrial` to `product:bolt-17`, records the east region and effective dates, and points to `contract:44` as its source. The qualifiers become data the decision can inspect.

You can represent this as a relationship with properties, an intermediate agreement node, or an RDF statement pattern that names the assertion. In a relational database, think of an agreement row linking vendor and product, with region, validity dates, and a source-contract reference. The query decides the shape; this does not require buying a graph database.

![A supply agreement links vendor, product, east region, effective dates, and source contract; the order check refuses a west-region order that the flat edge cannot qualify.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.01-schemas-taxonomies-and-ontologies/diagram-1.png)

*Notice that the dotted flat edge connects the same vendor and product but carries none of the qualifiers the order check needs.*

## Put the check before the answer

The [full Go example and tests](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.01-schemas-taxonomies-and-ontologies) compare these representations with invented data. `Agreement` holds the qualified assertion. `Validate` rejects missing required fields and invalid date ranges; an absent end date means open-ended validity. `CanSupply` checks the requested vendor, product, region, and date:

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

For an assistant, I'd have the service resolve the vendor, warehouse region, and order date, then run this check before building the model's input. An ambiguous “Acme” or missing region should trigger clarification. It should not become a guessed argument.

On success, pass the agreement and source reference as evidence. On failure, pass an explicit “no qualifying agreement found” result so the assistant can refuse or escalate. That is narrower than claiming the vendor cannot supply the product anywhere. The example implements the lookup, not this model integration.

Its tests turn the competency question into concrete checks:

| Question about the invented agreement | Flat lookup | Agreement check |
|---|---|---|
| Does it cover west during the active term? | Reports a relationship | Refuses |
| Does it cover east after expiration? | Reports a relationship | Refuses |
| Does it cover east during the active term, with a source? | Reports a relationship without a source | Returns the agreement and `contract:44` |

Other tests reject an ambiguous vendor name and an agreement missing its source. This demonstrates preserved distinctions and application behavior, not improved model accuracy.

The example also has limits. It silently skips invalid records and returns the first match. I would make rejected records visible to the data owner and define how overlapping agreements are resolved before using it for production decisions. Neither silence nor list order is a source-authority policy.

## A valid record can still be stale

**Validation** checks operational acceptance rules. **Inference** derives statements from facts and axioms. Keep those jobs separate.

RDF Schema and OWL, standards for describing graph vocabulary and ontologies, generally use **open-world reasoning**: missing information is unknown, not necessarily false. If you declare that anything which `supplies` is a supplier, a reasoner (the software that applies those axioms) infers that an unexpected subject is a supplier rather than rejecting the record. **Closed-world validation** rejects records that lack required information. The example's `Validate` is that boundary; application code, database constraints, or SHACL, the W3C standard for checking graph structure, can enforce it.

Passing validation does not prove a contract is current, true, or authorized for this request. Giving a stale assertion more fields only makes it a better-described stale assertion.

I would make the lifecycle explicit: contract source → extraction → agreement records → retrieval. Assign an owner to that path, define its freshness requirement, and check how terminations reach the records used for decisions. A source reference alone does not establish freshness. The example stores effective dates but no record of when an update arrived; it cannot reconstruct what the assistant knew at an earlier moment.

Govern meaning changes too. Changing `supplies` from historical shipment to active contract changes the answers its consumers receive. Version, migrate, or deprecate that meaning, and test the queries and tools that depend on it.

## Guidelines

1. **Write the competency question first.** Turn its required distinctions into valid and invalid test cases.
2. **Choose the smallest representation that answers it.** Add structure when it changes retrieval, validation, authorization, or a decision.
3. **Resolve identity before adding relationships.** Reject ambiguous names and assign an owner to identifier mappings.
4. **Give qualified assertions an identity.** Preserve region, dates, and source when the decision needs them.
5. **Validate before supplying evidence.** Surface rejected records and define how conflicting matches are handled.
6. **Test freshness and authority.** Trace the assertion to its source and verify that source changes reach decision-time retrieval.
7. **Version relationship meanings.** Identify dependent queries and tools before migrating or deprecating a term.

An edge tells you two things are related. A decision needs to know how, where, when, and on whose authority. Preserve those distinctions so the system can check them before the model answers. Next in the [series](https://substack.com/@soypetetech), I'll take RDF, OWL, SHACL, and SPARQL—the graph query language—apart and assign each invariant, a rule the system must maintain, to the mechanism that actually enforces it.
