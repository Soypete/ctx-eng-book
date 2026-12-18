---
title: An Ontology Is Not a Validator
module: ch08.02-rdf-owl-and-sparql
scheduled: 2026-12-30
mood: professor
---

I declared that every supplier supplies a Product. Then I loaded a record where vendor 42 supplies `prodcut-17`, a typo for a product that doesn't exist. My reasoner, the software that derives new facts from declared rules, didn't reject it. It concluded that `prodcut-17` must be a Product.

The example is invented, but the behavior is the standard working as designed. The rule I wrote was an inference rule, and I was treating it like a validation rule. If an LLM application pulls its context from a **knowledge graph** (a store of entities and the typed relationships between them), that difference decides whether bad records get stopped at the door or quietly promoted into facts.

This is part of my [context engineering series](https://substack.com/@soypetetech): building the information an LLM sees so its answers are reliable. The previous post separated schemas, taxonomies, and ontologies and argued that you should model from the questions your system must answer. An **ontology** is the formal version of that model: the classes and relationships in a domain, plus rules about what follows from them. This one asks a narrower question. Once you write that model down in the W3C Semantic Web standards, which standard actually enforces which promise?

## Four standards, four jobs

People say "RDF/OWL/SPARQL" like it is one product called the knowledge graph stack. It's four (five, counting the one people forget), and each has different semantics:

- **RDF** is the data model. Every fact is a **triple**: subject, predicate, object. "vendor 42 supplies product 17" is one triple. Names are **IRIs**, web-style global identifiers ([RDF 1.1 Concepts](https://www.w3.org/TR/rdf11-concepts/)).
- **RDF Schema (RDFS)** adds vocabulary: classes, subclasses, and the **domain** and **range** of a property, meaning the class of its subject and the class of its object.
- **OWL** is a more expressive ontology language: equivalent and disjoint classes, property characteristics, cardinality restrictions ([OWL 2 Overview](https://www.w3.org/TR/owl2-overview/)).
- **SPARQL** is the query language. It matches graph patterns and returns bindings ([SPARQL 1.1 Query](https://www.w3.org/TR/sparql11-query/)).
- **SHACL** is the one people forget: a W3C recommendation for validating RDF graphs against **shapes**, declared expectations like "an active vendor has exactly one tenant ID" ([SHACL](https://www.w3.org/TR/shacl/)).

An identifier is not an agreement, either. Two systems using different IRIs for the same vendor don't become aligned automatically, and two systems reusing one IRI can still mean different things by it. A triple makes a claim addressable. It doesn't prove the claim is current, authorized, or true. Provenance, effective time, and source authority still need their own representation.

## Inference adds facts; it doesn't refuse them

RDFS and OWL are built for **entailment**: given what's asserted, what else follows? The **reasoner** from my typo story is the software that computes those consequences.

If `supplies` has domain `Vendor`, a reasoner that sees any subject using `supplies` infers that the subject is a Vendor. If `supplies` has range `Product`, it infers the object is a Product. It does not complain that the type was missing. That is exactly what happened to my typo ([RDF Schema 1.1](https://www.w3.org/TR/rdf-schema/)).

Behind this is the **open-world assumption**: a missing statement means "not known," not "false." If no triple says vendor 42 supplies anything, the reasoner doesn't conclude vendor 42 supplies nothing. An OWL cardinality restriction saying "at least one product" won't fire an error either; under open-world semantics the product may simply be undocumented.

This is a feature. Open-world reasoning is how you integrate incomplete knowledge from many sources without every gap becoming a crash. It is also a terrible way to enforce "an active vendor must have at least one approved product before we publish it." That's a transactional acceptance rule, and it needs a check whose failure behavior is explicit.

## Validation is a closed-world check at a boundary

SHACL is that check. A shape targets a class and states what its members must have (`ex:` and `sh:` are prefixes that abbreviate full IRIs):

```turtle
ex:ActiveVendorShape a sh:NodeShape ;
    sh:targetClass ex:ActiveVendor ;
    sh:property [ sh:path ex:tenantId ; sh:minCount 1 ; sh:maxCount 1 ] ;
    sh:property [ sh:path ex:supplies ; sh:minCount 1 ; sh:class ex:Product ] .
```

Validation produces a report. The application code that loads data into the graph, the **ingestion boundary**, can reject or quarantine the proposal based on that report. Missing values are violations here, not unknowns.

Shapes don't establish truth either. They establish that the data conforms to declared structure under the validator's rules. And those rules include a choice that bit me: which graph are you validating?

## Validate before you infer

I wrote a [small Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.02-rdf-owl-and-sparql) that models the typo case with a toy triple graph. It is not an RDF library; it implements just enough domain/range entailment and shape checking to show the interaction. Here `incoming` is the record with the typo, `activeVendor` is the shape above, and `schema` holds the domain and range rules:

```go
// The asserted graph: the typo is not a known Product.
Validate(incoming, activeVendor)
// → [{ex:vendor-42 ex:supplies ex:prodcut-17 is not a ex:Product}]

// After rdfs:range entailment the typo *is* a Product,
// so the same shape passes.
Validate(Entail(incoming, schema), activeVendor)
// → []
```

Same data, same shape, opposite answers. The reasoner ran first and manufactured the very fact the shape was checking for. Real SHACL validators let you choose whether to apply RDFS inference before validating, and that choice is part of what "valid" means in your application. The tests in the repo pin both outcomes so nobody flips the order by accident.

![Ingestion is checked against shapes on the asserted graph; only conforming data reaches the store, where entailment and bounded queries run before anything reaches the model.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.02-rdf-owl-and-sparql/diagram-1.png)

*Notice that the shape runs before entailment, and that rejection is its own path with a report, not a silent drop.*

## Queries are deterministic, not correct

SPARQL is where the graph meets the model's context. A bounded query for vendors that supply electronics:

```sparql
SELECT ?vendor ?product WHERE {
  ?vendor a ex:Vendor ; ex:supplies ?product .
  ?product ex:category ex:electronics .
} ORDER BY ?vendor ?product LIMIT 100
```

That query is deterministic relative to a particular dataset, inference setting, and engine. It is not automatically right. You still need tenant scoping, authorization, limits, timeouts, and a known dataset version. And a syntactically valid query can walk a property in the wrong direction and return a confident empty set.

That matters when an LLM writes the query. Allemang and Sequeda tested ontology-aware checking of LLM-generated SPARQL on one enterprise question-answering benchmark: they compared generated query paths against the ontology and fed detected errors back to the LLM for repair. They report 72% overall accuracy, 8% "I don't know," and a 20% error rate on that benchmark ([Allemang & Sequeda, 2024](https://arxiv.org/abs/2405.11706)). That's evidence that checking generated queries against the ontology can help one pipeline. It is not evidence that having an ontology makes answers correct.

## Pick the smallest stack that enforces the rule

RDF isn't the only option, and it isn't a syntax variant of the others. Property graphs let nodes and edges carry their own properties and come with operational traversal tooling. Relational schemas handle known relationships and transactional constraints well. Translating between them can lose edge identity, multiple identical edges, statement metadata, or inference semantics. A relational database storing nodes and edges is still a relational database, and installing a graph extension doesn't give you an ontology.

So start from the question your system has to answer and the failure you must prevent, then add only the mechanism that enforces it:

- A foreign key and a parameterized join answer it? Use them.
- Systems need to exchange data with shared identifiers? Adopt RDF.
- Logical entailment changes the answer? Pick and test an OWL profile.
- Ingestion must reject nonconforming data? Add shapes or equivalent application validation.
- Variable graph patterns dominate retrieval? Evaluate a graph query engine.

Each mechanism gets one named responsibility. Nobody assumes the ontology validates records, the database infers meaning, or the model repairs semantic errors after retrieval.

## Guidelines

1. **Name the enforcing mechanism for every data rule.** For each rule, write down whether entailment, validation, a database constraint, or a query enforces it.
2. **Put acceptance rules in a validator, not an ontology.** Test that a record missing a required value is rejected, not inferred.
3. **Validate the asserted graph before entailment.** Add a test where a typo'd reference passes only if inference runs first.
4. **Treat missing triples as unknown in reasoning and as violations at the boundary.** Don't mix the two in one check.
5. **Bound every graph query.** Scope by tenant, set a `LIMIT` and timeout, and pin the dataset version.
6. **Check generated SPARQL against the ontology before running it.** Reject queries that traverse a property in the wrong direction.

An ontology tells a reasoner what follows from your data. A validator tells your system what to refuse. Keep those jobs apart and you can say exactly which promise each part of the stack keeps. Next in the [series](https://substack.com/@soypetetech), I'll take on the problem none of these standards solves for you: deciding which records are the same entity, and keeping graph traversal from wandering past what the user is allowed to see.
