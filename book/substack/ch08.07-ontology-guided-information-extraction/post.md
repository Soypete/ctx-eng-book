---
title: Your Ontology Is Not a Prompt
subtitle: Compile the ontology into a task contract, then make every proposed fact earn its place in the graph.
module: ch08.07-ontology-guided-information-extraction
mood: professor
scheduled: 2027-01-11
---

The meeting note says, "Priya is no longer reporting to Sam." The extraction model reads it and writes `reports_to(Priya, Sam)` into the company's graph of who works with whom. Every type is valid, the direction is right, and the fact is the opposite of what the note says.

The same note says Priya is mentoring interns. The graph's schema, its rules for permitted types and relationships, has no `mentors` relationship. That sentence either disappears or becomes a new relationship type nobody approved. The note and people are invented; the failures are what I want the boundary checks to catch.

Pasting the entire **ontology**, the formal schema defining those types, relationships, and meanings, into a prompt doesn't settle either problem. My argument: compile it into a small extraction contract, treat the model's output as proposals, and let validation and review decide what becomes graph state.

This is part of my [context engineering series](https://substack.com/@soypetetech). The previous post asked whether a graph contains the properties a task needs. Here, I'm moving upstream: how does text earn a place in that graph?

## Define what the model may propose

A **knowledge graph** stores facts as typed entities connected by typed relationships: `Priya —works_on→ Atlas`. **Information extraction** reads unstructured text and proposes facts in that shape. I'll call each proposed fact a **candidate** until it has passed the checks required for storage.

A relationship has a direction. Its **domain** is the allowed subject type; its **range** is the allowed object type. For `reports_to`, both are Person. For `works_on`, the example uses Person and Project.

Those constraints help catch a person reporting to a project. They cannot catch the opening mistake: Priya and Sam are both people. The schema has no opinion about the words "no longer."

Closing the list of relationships creates another problem. Silently dropping the mentoring sentence hides information the schema might need. Automatically adding `mentors` lets the model change the schema because it was creative on a Tuesday. I want that sentence preserved for a deliberate decision.

## Make the contract inspectable

An **extraction contract** is the ontology subset and output requirements for one task and document class. Here, the task is extracting work relationships from meeting notes. The ontology remains the source of meaning; the contract specifies what this extraction step may produce.

"Compile" has a concrete meaning in the [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.07-ontology-guided-information-extraction): `Compile` copies named relationships into a `Contract` struct. That struct holds `OntologyVersion`, `Task`, and a `Relations` map. Each relationship has a name, domain, and range. An unknown relationship name makes compilation fail.

The resulting artifact is a Go value, not a model call. `reports_to` permits Person → Person; `works_on` permits Person → Project. A relationship can exist in the ontology and still be excluded from this task's contract.

For the full extraction boundary, I want the contract to specify:

- Allowed entity and event types, relationships, directions, and participant roles.
- An output schema, controlled identifiers, and examples with counterexamples.
- Required qualifiers: time, attribution, negation, and units where relevant.
- A **source span**, the exact passage supporting a candidate, plus **provenance**, the information needed to trace it back to its source and extraction contract.
- Explicit `unknown`, `ambiguous`, and `out_of_scope` outcomes: missing information, competing interpretations, or information this task cannot represent.

Keep that contract versioned. Output shape is one part of it; source support is another. The teaching example implements only a subset: it has a `Negated` flag and a span, but no time qualifiers, full provenance record, or explicit uncertainty outcomes. Don't mistake the small struct for the complete interface above.

## Put code between proposals and storage

The example uses hard-coded candidates instead of calling a model. Its `Decide` method returns **accept** for candidates that pass its checks, **review** for candidates needing a person, or **quarantine** for rejected candidates with a reason retained. This routing is the diagram's **promotion decision**: whether a candidate can advance toward storage.

Here is the boundary check, with `c` as the contract and `x` as the candidate:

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

The [full program and tests](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.07-ontology-guided-information-extraction) run with `go run .` and `go test .` from that directory. They exercise the opening negation, novel relationships, relationships excluded from the task, wrong types, and missing spans. Repeated `mentors` proposals never modify the contract or ontology.

After this excerpt, a keyword check routes a positive candidate whose span contains "no longer" to review. It is a tripwire. The `Negated` flag doesn't prove the model read the sentence correctly, and the example does not enforce temporal meaning.

Likewise, `strings.Contains` proves only that the supplied text occurs somewhere in the supplied document. It doesn't locate a particular occurrence, tolerate altered whitespace, or establish provenance. Preserve the source and contract version alongside the candidate; a copied phrase alone is not a traceable extraction record.

## Finish the check the schema cannot do

**Entity resolution** asks whether Priya in this note is the same Priya already in the graph. **Source entailment** asks whether the passage actually asserts the proposed relationship. Both checks still sit between this example's `accept` and a graph write. Neither is implemented in the example.

For the opening case, make the entailment review concrete: show a reviewer the retained passage and candidate together. Does "Priya is no longer reporting to Sam" support a current positive `reports_to` relationship? No. Keep that candidate out of the graph. If identity or meaning remains unclear, leave it in review.

The sentence also signals a change over time. Retain its negation and temporal context for review; this example cannot end-date an existing relationship or establish when it stopped. Passing a type check must not silently turn historical information into a current fact.

![A versioned ontology compiles into a task contract; model candidates pass deterministic checks and a promotion decision before identity and entailment review, with separate review and quarantine routes.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.07-ontology-guided-information-extraction/diagram-1.png)

*The model's arrow ends at checks; passing those checks still leaves identity and entailment review before the graph.*

## Let review inform an owned change

Repeated `mentors` proposals are a signal to collect source passages and ask whether the ontology is missing something. An approved addition needs a definition, an owner, source authority, a migration plan, and tests of the questions the graph should answer afterward.

Keep those schema decisions separate from individual candidate decisions. A new contract version should remain distinguishable from the version that produced existing candidates. Migration belongs in the owned change; this example provides no automatic revalidation or backfill policy.

The same limit applies to freshness: the code has no persistent review queue or policy for aging candidates. Routing something to review does not establish that it will still describe current state when someone reads it. Preserve its source and temporal context so that decision remains possible.

## Make guidance earn its cost

I expect guidance to cost prompt space, contract maintenance, and review time. That's an engineering argument, not a measured result here. The example tests routing behavior; it does not demonstrate improved extraction accuracy or report review costs.

Compare a conventional language-processing library, a hand-written ontology-guided extractor, and a language model on the same pages. Measure invalid types and relationship paths, out-of-contract frequency, source-entailment errors, unresolved identities, review yield, and downstream task outcomes by contract version. Review yield means how much useful information the queue produces. For entailment errors, use the passage-versus-candidate judgment described above, not schema acceptance as the answer key.

Keep guidance only if it reduces consequential errors without unacceptable loss of relevant information. A quieter review queue isn't success if the mentoring sentence vanished.

## Guidelines

1. **Compile and version a task contract.** Inspect its allowed relationships, qualifiers, output schema, and uncertainty outcomes.
2. **Retain source evidence and provenance.** Keep each candidate traceable to its source and contract version; quarantine missing spans.
3. **Check types and direction in code.** Test that an allowed relationship with the wrong participant types fails.
4. **Require identity and entailment checks before storage.** Test that the opening negation cannot become a current positive relationship just by passing schema checks.
5. **Route novelty to owned review.** Test that repeated novel proposals never extend the schema automatically.
6. **Compare guidance against a simpler baseline.** Measure errors and lost information by contract version before claiming improvement.

The ontology defines what the graph can mean. The contract makes those constraints inspectable where text enters the system, and validation and review determine what gets stored. Next in the [series](https://substack.com/@soypetetech), I'll look at choosing the extraction method that produces those candidates, field by field, as an experiment rather than a default.
