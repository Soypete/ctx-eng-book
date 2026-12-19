---
title: Your Ontology Is Not a Prompt
subtitle: Compile the ontology into a task contract, then make every proposed fact earn its place in the graph.
module: ch08.07-ontology-guided-information-extraction
mood: professor
scheduled: 2027-01-15
---

“Priya is no longer reporting to Sam.”

The software that pulls relationships out of meeting notes gives me `reports_to(Priya, Sam)`. Both people are there, the relationship is spelled correctly and I now have a very efficient way to look up the wrong manager.

In *An Extracted Fact Is Only a Proposal*, the last post in my [context engineering series](https://substack.com/@soypetetech), we kept “may acquire” from turning into a completed acquisition. Here we lost “no longer.” So let's give the extraction model a list of the relationships we'll allow and see how far that gets us.

There's a catch. The same invented note says Priya is mentoring interns. My list includes `reports_to` and leaves out `mentors`. The model can get the first statement wrong using a perfectly legal relationship and get the second one right using a relationship I can't store.

## Define what the model may propose

A **knowledge graph** stores facts as typed entities connected by typed relationships, like `Priya —works_on→ Atlas`. **Information extraction** reads unstructured text and proposes facts in that shape. I'll call each proposed fact a **candidate** until it has passed the checks required for storage.

The **schema** sets the rules for which types and relationships the graph allows. An **ontology** defines what those types and relationships mean, including the roles each participant can play. I want to take the part that applies to meeting notes and turn it into rules I can test in code.

A relationship has a direction. Its **domain** is the allowed subject type. Its **range** is the allowed object type. For `reports_to`, both are Person. For `works_on`, the example uses Person and Project.

Those constraints help catch a person reporting to a project. They cannot catch the opening mistake. Priya and Sam are both people. The schema has no opinion about the words "no longer."

Closing the list of relationships creates another problem. Silently dropping the mentoring sentence hides information the schema might need. Automatically adding `mentors` lets the model change the schema because it was creative on a Tuesday. I want that sentence preserved for a deliberate decision.

## Make the contract inspectable

An **extraction contract** is the ontology subset and output requirements for one task and document class. Here, the task is extracting work relationships from meeting notes. The ontology remains the source of meaning. The contract specifies what this extraction step may produce.

In the [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.07-ontology-guided-information-extraction), `Compile` takes the ontology and copies the relationships I name into a Go value called `Contract`. Ask for a name the ontology doesn't define and compilation fails.

Here's the complete relationship list for the `meeting-notes/v1` contract compiled from `org-v3`.

| Relationship | Domain | Range |
|---|---|---|
| `reports_to` | Person | Person |
| `works_on` | Person | Project |
| `member_of` | Person | Team |

The ontology defines `hired_by`. I left it out of this task. It doesn't matter how many times I paste the entire ontology into a prompt. I still need a way to express that choice.

In production I'd give the model the permitted subset and check its output against that same version of the contract. Here's what I'd include.

- Allowed entity and event types, relationships, directions, and participant roles.
- An output schema, controlled identifiers, and examples with counterexamples.
- Required qualifiers such as time, attribution, negation, and units where relevant.
- A **source span**, the exact passage supporting a candidate, plus **provenance**, the information needed to trace it back to its source and extraction contract.
- Explicit `unknown`, `ambiguous`, and `out_of_scope` outcomes for missing information, competing interpretations, or information this task cannot represent.

The Go example implements the table, a `Negated` flag and a span. It leaves out time qualifiers, full provenance and the explicit uncertainty outcomes.

## Put code between proposals and storage

The example uses hard-coded candidates instead of calling a model. Its `Decide` method returns **accept** for candidates that pass its checks, **review** for candidates needing a person, or **quarantine** for rejected candidates with a reason retained. This routing is the diagram's **promotion decision** about whether a candidate can advance toward storage.

Read these checks in order. Here `c` is the contract, `x` the candidate and `source` the meeting note. `x.Predicate` names the proposed relationship.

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

Run `go run .` in the example directory. Watch what happens to the proposals that use the very same quote, “Priya works on Atlas.” The `works_on` proposal passes. The one that says Priya reports to Atlas goes to quarantine. Atlas is a project.

The proposal about Sam gets past every line above. A later check sees “no longer” in the quote while `Negated` is false and sends it to review. That keyword check is about as sophisticated as it sounds.

There's a similar limit to `strings.Contains`. It finds a matching phrase anywhere in the document. It can't identify which occurrence supplied the evidence. Keep the source and contract version with the candidate.

## Finish the check the schema cannot do

**Entity resolution** asks whether Priya in this note is the same Priya already in the graph. **Source entailment** asks whether the passage actually asserts the proposed relationship. Both checks still sit between this example's `accept` and a graph write. Neither is implemented in the example.

For the opening case, show a reviewer the retained passage and candidate together. Does "Priya is no longer reporting to Sam" support a current positive `reports_to` relationship? No. Keep that candidate out of the graph. If identity or meaning remains unclear, leave it in review.

The sentence also signals a change over time. Retain its negation and temporal context for review. This example cannot end-date an existing relationship or establish when it stopped. Passing a type check must not silently turn historical information into a current fact.

![A versioned ontology compiles into a task contract; model candidates pass deterministic checks and a promotion decision before identity and entailment review, with separate review and quarantine routes.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.07-ontology-guided-information-extraction/diagram-1.png)

*The model's arrow ends at checks. Passing those checks still leaves identity and entailment review before the graph.*

## Let review inform an owned change

The mentoring quote is in the note, so it gets past the first check. The lookup in `c.Relations` fails. Off to review it goes. Run `go test .` and you'll find a test that repeats that proposal and checks that the contract and ontology stay put.

Repeated `mentors` proposals are a signal to collect source passages and ask whether the ontology is missing something. An approved addition needs a definition, an owner, source authority, a migration plan, and tests of the questions the graph should answer afterward.

Keep the decision to change the schema separate from the decision about Priya. Preserve the passage and its time qualifiers so a reviewer can tell when the statement applied.

## Make guidance earn its cost

I expect guidance to cost prompt space, contract maintenance, and review time. Here's the comparison I'd run to find out whether it's worth it. The routing tests alone can't tell us.

Compare a conventional language-processing library, a hand-written ontology-guided extractor, and a language model on the same pages. Measure invalid types and relationship paths, out-of-contract frequency, source-entailment errors, unresolved identities, review yield, and downstream task outcomes by contract version. Review yield means how much useful information the queue produces. For entailment errors, use the passage-versus-candidate judgment described above, not schema acceptance as the answer key.

Keep guidance only if it reduces consequential errors without unacceptable loss of relevant information. A quieter review queue isn't success if the mentoring sentence vanished.

## Guidelines

1. **Compile and version a task contract.** Inspect its allowed relationships, qualifiers, output schema, and uncertainty outcomes.
2. **Retain source evidence and provenance.** Keep each candidate traceable to its source and contract version and quarantine missing spans.
3. **Check types and direction in code.** Test that an allowed relationship with the wrong participant types fails.
4. **Require identity and entailment checks before storage.** Test that the opening negation cannot become a current positive relationship just by passing schema checks.
5. **Route novelty to owned review.** Test that repeated novel proposals never extend the schema automatically.
6. **Compare guidance against a simpler baseline.** Measure errors and lost information by contract version before claiming improvement.

My test for this contract is whether I can keep the wrong manager out of the graph and still find the mentoring sentence when it's time to review the schema. I need both outcomes from the same note.

Next in the [series](https://substack.com/@soypetetech), *Pick an Extractor per Field, Not per Fashion* asks which parts of an incident ticket need a language model and which a simple rule can handle.
