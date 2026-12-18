---
title: An Ontology Is Not a Validator
subtitle: Validate incoming facts before inference turns a bad reference into an apparently valid Product.
module: ch08.02-rdf-owl-and-sparql
mood: professor
scheduled: 2026-12-30
---

I told my graph that suppliers supply Products, then loaded `vendor-42 supplies prodcut-17`: a typo for `product-17`. My reasoner, the software that derives facts from declared rules, didn't reject it. It concluded that `prodcut-17` must be a Product.

This is an invented example. Picture that record coming from a large language model (LLM) extracting relationships from text. A foreign key checked against an existing product table would reject the bad reference. The ontology rule gives it a type. Congratulations to my typo on its promotion.

An **ontology** defines classes, relationships, and rules about what follows from them. Those rules aren't new. The operational problem is putting model-generated records through them and mistaking inference for acceptance.

This is part of my [context engineering series](https://substack.com/@soypetetech), about building the information a model sees. The previous post separated schemas, taxonomies, and ontologies and argued that you should model from the questions your system must answer. Here, the question is narrower: what actually stops a bad record before it becomes context?

## The rule adds a fact

A **knowledge graph** stores entities and typed relationships between them. **RDF** represents its statements as subject–predicate–object **triples**: vendor, supplies, product. **IRIs** are globally usable, web-style identifiers; assigning a name doesn't establish that the named thing is legitimate ([RDF 1.1 Concepts](https://www.w3.org/TR/rdf11-concepts/)).

**RDF Schema (RDFS)** adds classes, subclasses, and property rules. A property's **domain** identifies the class of its subject; its **range** identifies the class of its object. These are implications. If `supplies` has domain `Vendor` and range `Product`, using that relationship lets a reasoner infer those types. It doesn't demand that the types already exist.

That is **entailment**: deriving what follows from asserted statements. The **asserted graph** contains the statements supplied as input; the entailed graph also contains their logical consequences. In the typo example, `prodcut-17` gets its Product type from the very relationship I wanted checked.

**OWL** adds more expressive ontology rules, including equivalent classes, disjoint classes, and restrictions on how many relationships an entity has. A reasoner can detect logical inconsistency within the chosen **OWL profile**, a supported subset of the language. That still isn't ordinary record validation ([OWL 2 Overview](https://www.w3.org/TR/owl2-overview/)).

RDFS and OWL reasoning use the **open-world assumption**: missing information is unknown, rather than false. If the graph doesn't say what a vendor supplies, that doesn't prove it supplies nothing. An OWL restriction requiring a product doesn't turn a missing product statement into a missing-field error.

That makes sense when integrating incomplete knowledge. It doesn't enforce “this active vendor must include an approved product before publication.” I need a separate acceptance check.

## Put the check where records enter

**SHACL** (Shapes Constraint Language) validates RDF graphs against **shapes**, declared structural expectations. A shape can require an active vendor to have exactly one tenant identifier and at least one supplied Product. This is a closed-world acceptance check: required values missing from the graph being checked are violations ([SHACL](https://www.w3.org/TR/shacl/)).

SHACL produces a validation report. The application refuses the record. I would put that decision in the ingest worker or API handler, before it writes accepted records to the graph store. That's the **ingestion boundary**: where proposed data becomes accepted data.

The order matters. Validate the asserted graph before applying the domain/range inference that could manufacture the evidence needed to pass.

My [runnable Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.02-rdf-owl-and-sparql) uses a toy triple graph, not a production RDF library. `incoming` contains the typo and an explicitly typed, correctly spelled Product. `schema` declares the domain and range of `supplies`. `activeVendor` requires a tenant identifier and a supplied Product. The `ex:` prefix abbreviates the example's identifiers; `RDFType` names the type relationship.

This test is copied directly from the example:

```go
// Validating after rdfs:range entailment hides the same typo: the reasoner
// has already concluded the typo is a Product. The entailment regime is part
// of what "valid" means.
func TestRangeEntailmentHidesTypo(t *testing.T) {
	entailed := Entail(incoming, schema)
	if !entailed.Has(Triple{"ex:prodcut-17", RDFType, "ex:Product"}) {
		t.Fatal("expected rdfs:range to type the typo as ex:Product")
	}
	if report := Validate(entailed, activeVendor); len(report) != 0 {
		t.Fatalf("want an empty report on the entailed graph, got %v", report)
	}
}
```

“Entailment regime” here means which inference rules run. The companion test, `TestShapeRejectsTypoOnAssertedGraph`, checks the opposite outcome before inference. Its report identifies `ex:vendor-42`, the `ex:supplies` property, and the message `ex:prodcut-17 is not a ex:Product`. Same input, same shape, opposite answers. The order is part of the contract.

That contract must also admit good records. In this toy checker, the legitimate product needs an explicit Product type in the validation input. A product typed only as Laptop will fail its exact-type check. For a real validator, specify which trusted type and subclass statements are available, which nodes the shape targets, and which inference rules run. Test legitimate references as well as typos. Don't let the incoming `supplies` edge certify its own object.

And don't confuse structural conformity with approval or truth. A Product type alone doesn't establish that a product is approved, current, or from an authoritative source.

## Keep the rejection path visible

Before reading the flow below, meet the retrieval step: **SPARQL** matches patterns in an RDF graph and returns matching values as result rows ([SPARQL 1.1 Query](https://www.w3.org/TR/sparql11-query/)). Those rows can become the information supplied to the model.

![Asserted triples pass through SHACL validation before storage and inference; violations produce a rejection report, while bounded SPARQL results reach the model.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.02-rdf-owl-and-sparql/diagram-1.png)

*Notice that validation precedes inference, and rejection has its own report instead of silently disappearing.*

“Quarantine” needs an operational meaning. I would retain the proposed record with its report outside the accepted graph, assign someone to resolve it, and send the corrected proposal through validation again. The report above gives that person a record, a property, and a reason to investigate.

An accepted triple still needs **provenance**, meaning where it came from, plus effective time, source authority, and authorization scope. For this supplier relationship, I want to know which source asserted it, when it applies, and who may use it. Passing the shape answers none of those questions.

The same applies to freshness. Record which dataset version a query used, meaning the particular state of the data against which it ran, along with its inference setting. Treat a change to shapes or inference rules as a change to the acceptance contract: rerun the rejection and legitimate-reference cases before trusting the new behavior. “Valid” without those choices is an incomplete claim.

## Bound the query too

The typo can survive inference and still disappear during retrieval. In the Go example, the misspelled Product has no electronics category, so the query for electronics suppliers returns no matching vendor. An empty answer doesn't expose the earlier acceptance mistake.

Generated SPARQL introduces another failure: a syntactically valid query can walk a relationship backward. For our model, the intended path is Vendor → supplies → Product. A generated Product → supplies → Vendor pattern needs checking against that intended model before execution. Domain and range are useful evidence for that check, not a replacement for application acceptance rules.

Allemang and Sequeda evaluated ontology-based checking of generated SPARQL paths, followed by model repair, on a specific enterprise question-answering benchmark ([2024 paper](https://arxiv.org/abs/2405.11706)). That's a concrete checking mechanism to evaluate in your pipeline, not a guarantee that an ontology makes answers correct.

Every query also needs tenant scoping, authorization, a result limit, a timeout, and an identified dataset version. A `LIMIT` bounds returned rows; it doesn't establish permission or freshness. Test missing and duplicate paths. Keep a rejected query distinguishable from an executed query with no matches.

I still start with the smallest mechanism that enforces the requirement. If a foreign key and a parameterized join answer the question, use them. Add RDF for shared interchange, reasoning when logical consequences matter, and shapes when RDF ingestion needs an acceptance boundary.

## Guidelines

1. **Name the enforcing mechanism for each rule.** Separate logical implications from acceptance checks.
2. **Validate asserted data at ingestion before domain/range inference.** Keep tests showing that inference can hide the typo.
3. **Test legitimate references alongside malformed ones.** Specify available type information, shape targets, inference settings, and handling of violations.
4. **Retain rejected proposals with their reports.** Route corrections back through validation before acceptance.
5. **Record provenance, effective time, authority, and dataset version.** Recheck the acceptance contract when shapes or inference rules change.
6. **Bound and authorize every SPARQL query.** Set limits and timeouts, check generated paths against the intended model, and test empty and duplicate results.

An ontology tells a reasoner what follows. A validator gives your application grounds to refuse a record. I want both decisions visible before either reaches the model. Next in the [series](https://substack.com/@soypetetech): entity resolution—deciding which records describe the same entity—and keeping graph traversal within what the user is allowed to see.
