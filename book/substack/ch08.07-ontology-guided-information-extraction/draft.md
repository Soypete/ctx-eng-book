---
title: Your Ontology Is Not a Prompt
module: ch08.07-ontology-guided-information-extraction
scheduled: 2027-01-11
mood: professor
---

The meeting note says, "Priya is no longer reporting to Sam." The extraction model reads it and writes `reports_to(Priya, Sam)` into the company's graph of who works with whom. Every type is valid, the direction is right, and the fact is the opposite of what the note says.

The same note mentions that Priya is mentoring two interns. There is no `mentors` relationship in the graph's schema, so that sentence either vanishes or, depending on how loosely the prompt was written, turns into a brand-new relationship type nobody approved. (The note and the people are invented.)

The fix people reach for is to paste the whole ontology, the formal schema behind the graph, into the prompt and tell the model to follow it. My argument is that this gets the job backwards. The ontology should be compiled into a small extraction contract, the model's output should be treated as a proposal, and deterministic code plus review should decide what becomes graph state.

This is part of my [context engineering series](https://substack.com/@soypetetech). The last post asked whether a graph has the properties a task actually needs. This one moves upstream, to the moment text becomes a fact in the graph.

## A few terms first

A **knowledge graph** stores facts as typed entities connected by typed relationships: `Priya —works_on→ Atlas`. An **ontology** is the schema behind it: the entity types, the relationships allowed between them, and what each one means. **Information extraction** is the step that reads unstructured text, like a meeting note or a contract, and proposes facts in that shape.

Each relationship in an ontology has a direction. `reports_to` goes from a Person to a Person. The allowed subject type is called the relationship's **domain**, and the allowed object type is its **range**. Hold onto those two words; they matter in a minute.

## Constrain the proposals, don't pretend they're facts

An ontology can help a model extract better structure. Telling it which entity types and relationships exist narrows the space of things it might propose. That's the useful part. Everything the model emits is still a **candidate**: a proposed fact that hasn't been stored yet.

The trap is treating "the model followed the ontology" as "the fact is true." In the opening example, `reports_to(Priya, Sam)` follows the ontology perfectly. Domain: Person. Range: Person. The schema has no opinion about the word "no longer."

There's a second trap in the other direction. A closed list of allowed relationships improves consistency, but it can erase the new information you most need to notice. If the mentoring sentence is silently dropped, nobody ever learns the schema is missing something. If the model invents `mentors` on the fly, the schema changes because a model was creative on a Tuesday. Neither is a decision anyone made.

## Compile a contract, don't paste the ontology

A real ontology is big. It covers concepts that will never appear in a meeting note, and dumping all of it into a prompt gives the model more ways to be wrong and gives you nothing to test.

Instead, compile an **extraction contract**: the subset of the ontology one kind of document and one task actually need, plus the rules every proposed fact must meet. For meeting notes about who works where, that might be:

- the allowed entity and relationship types, with their domain and range;
- required qualifiers, like time ("in March") and negation ("no longer");
- a requirement that every fact carries the exact **source span**, the text it came from;
- explicit `unknown`, `ambiguous`, and `out_of_scope` outcomes, so the model is allowed to say "I can't tell";
- a version, tied to the ontology version it came from.

The contract is small enough to test and versioned so you can tell which rules produced which facts. The ontology stays the source of meaning; the contract is the interface for one job.

## Guidance is not validation

Once the model proposes candidates, code checks them. In the [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.07-ontology-guided-information-extraction), a tiny invented ontology compiles into a meeting-note contract that keeps three of its four relationships. Hard-coded candidates stand in for model output; there's no model call. Each candidate gets one of three outcomes, which I call the **promotion decision** because it decides whether a proposal is promoted toward the graph: **accept** (passed the checks), **review** (a person should look), or **quarantine** (rejected, with the reason kept for debugging). This is the core of `Decide`, where `c` is the contract and `x` is one candidate:

```go
// No span in the document means nothing to verify: reject it.
if x.Span == "" || !strings.Contains(source, x.Span) {
	return Decision{Quarantine, "no source span found in the document"}
}
// Novelty goes to a person. Decide never adds a relationship type.
r, ok := c.Relations[x.Predicate]
if !ok {
	return Decision{Review, "outside contract " + c.Task}
}
// Domain and range catch direction errors, not false statements.
if x.SubjectType != r.Domain || x.ObjectType != r.Range {
	return Decision{Quarantine, "wrong direction for " + r.Name}
}
```

After that, a cheap keyword check sends a positive fact with "no longer" in its span to review. That catches Priya and Sam. It's a tripwire, not proof of what the sentence means.

The tests cover the cases from the opening: the denied relationship goes to review, `mentors` goes to review, a relationship from the ontology that isn't in this contract goes to review, `reports_to` pointing at a project is quarantined, and a fact whose span isn't in the document is quarantined. One test proposes `mentors` five times and asserts that neither the contract nor the ontology gained a relationship.

Be careful with what "accept" means there: valid shape, with a span that exists in the source. It doesn't mean true. Two checks still sit between accept and the graph. **Entity resolution** decides whether "Priya" in this note is the same Priya already in the graph. **Source entailment** asks whether the span actually asserts the fact, which is the question the "no longer" example fails. The example leaves both out on purpose, and that limit is the lesson: domain and range checks can tell you a relationship is pointing the wrong way. They can't tell you the source said it.

![The ontology compiles into a task contract; model candidates pass deterministic checks, then a promotion decision routes each one to quarantine, a review queue, or identity and entailment review on the way to the graph.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.07-ontology-guided-information-extraction/diagram-1.png)

*Notice that the model's arrow ends at the checks, not at the graph, and that novel concepts become a change proposal instead of a schema edit.*

## Treat novelty as a signal, not a schema change

When the extraction model keeps proposing `mentors`, that's useful information. Collect the source passages, then decide whether the ontology is missing something. If it is, the new relationship gets a definition, an owner, a trusted source, a migration plan, and tests: the questions the graph should be able to answer once the new relationship exists.

What you don't want is the model's output creating relationship types on its own. That turns the model's variability into schema drift, and you'll find out about it when queries for `mentors`, `mentor_of`, and `is_mentoring` return three different answers.

## Prove it beat something simpler

Ontology guidance costs prompt space, contract maintenance, and review time. It should earn that against a baseline. A good experiment: run a conventional language-processing library such as [spaCy](https://spacy.io/), a hand-written ontology-guided extractor, and a language model over the same pages, then compare the schemas and errors they produce.

Track the rate of invalid types and directions, how often candidates fall outside the contract, entailment errors, unresolved identities, how much of the review queue turns out to matter, and whether the downstream task got better, all by contract version. If guidance doesn't reduce the errors that matter without dropping relevant information, it isn't paying for itself.

## Guidelines

1. **Compile a task contract instead of pasting the ontology.** Version it, and record which contract version produced each fact.
2. **Require a source span on every candidate.** Quarantine any fact whose span isn't in the document.
3. **Check domain and range in code, then still review entailment.** A correctly typed relationship can still be false.
4. **Give the model `unknown`, `ambiguous`, and `out_of_scope` outcomes.** Test that a negated sentence never becomes a positive edge without review.
5. **Route out-of-contract concepts to review, never to the schema.** Test that repeated novel proposals don't add a relationship type.
6. **Measure guided extraction against a simpler baseline.** Keep the guidance only if it reduces the errors your task cares about.

The ontology defines what the graph can mean. The contract brings that meaning to the point where text turns into facts. Validation and review, not the model's obedience to a prompt, decide what gets in. Next in the [series](https://substack.com/@soypetetech), I'll look at which extraction method should produce those candidates in the first place, field by field, and why that choice is an experiment rather than a default.
