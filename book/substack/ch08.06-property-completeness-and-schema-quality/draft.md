---
title: Missing Is Not One State
module: ch08.06-property-completeness-and-schema-quality
scheduled: 2027-01-08
mood: confused
---

The data quality dashboard says the employee graph, the store of people, managers, and reporting lines that feeds the company's internal AI assistant, is 38% complete. Someone sets a goal of 90% by the end of the quarter. A sprint later the dashboard is green, and the graph is worse than it was.

Here's how that happens. (The scenario is invented; each step is an easy one for a well-meaning cleanup job to take.) A backfill writes today's date into every blank `end_date`, which quietly terminates every active employee on paper. An extraction prompt asks a model to "fill in missing middle names," and it obliges. Salary keeps showing up as missing, so someone grants the loading job read access to compensation data and the field turns green. Now salary can flow into an AI assistant's answers for people who were never allowed to see it.

Nothing in that sprint was malicious. The metric asked for values, and the team produced values.

This is the next post in my [context engineering series](https://substack.com/@soypetetech). Last time I argued that a graph should be judged by whether it holds the records and relationships its questions need, not by how many records it holds. This post goes one level down, from the records to the facts stored on each one. My argument: **a property is only "missing" relative to a task, and "missing" is not one state.** Collapse it into one bucket and your cleanup jobs and your models will start inventing data to make the number go up.

## What a fill rate actually measures

A **knowledge graph** stores entities (an employee, an assignment) and the relationships between them. Each entity carries **properties**: an employee has a department, a manager, an end date. The **ontology** is the schema that says which kinds of entities exist and which properties each kind is allowed to have.

A **fill rate** divides the properties that have a value by every property the ontology permits. It is easy to compute and easy to put on a dashboard. It also answers a question nobody asked.

An `Assignment` with no due date is useless for "What homework is due tomorrow?" An employee with no middle name is entirely complete for an access review. Same metric, opposite consequences. The ontology's list of permitted properties is not a list of requirements. It is a list of things you could record.

The fix is to change the denominator. Start from a **competency question**: a specific question the graph is supposed to answer, such as "Does this person still need access to the finance systems?" That question, for this kind of entity, in this lifecycle state (active, on leave, terminated), under this version of the schema, defines which properties are applicable. Then:

```text
property completeness = present applicable properties / applicable properties
```

Report the pair, not just the percentage. `3/4 (schema employee-v3)` is something a person can audit. `75%` is something a person argues about after the schema changes and the number moves for reasons nobody can reconstruct.

## Seven kinds of "not there"

Once you are counting against a task, the next problem is that an empty field can mean very different things. These are the states I keep separate:

- **present**: the value exists and passed validation.
- **absent**: the source that should supply it didn't.
- **unknown**: the source explicitly says the value is not known.
- **not applicable**: the property doesn't apply to this entity.
- **withheld**: the value exists, but the person or program asking isn't authorized to receive it.
- **stale**: a value exists but is too old for this task's freshness rule.
- **invalid**: a value exists but failed a structural or semantic check.

Each one calls for a different response. Absent, stale, and invalid are defects: go fix the source or the loading job. Unknown can be correct; an active employee *should* have an unknown end date. Not applicable leaves the denominator entirely. Withheld is not a data problem at all. It is an access decision working as designed, and "fixing" it by widening access is how the salary leak in my opening happened.

Go back to the green dashboard. The backfilled end dates turned *unknown* into a fabricated *present*. The invented middle names turned *not applicable* into a fabricated *present*. The salary grant turned *withheld* into a disclosure. All three raised the fill rate. None of them made the graph more useful.

![A task's requirements set the denominator; each property is classified into one of seven states, and only absent, stale, and invalid are data defects.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.06-property-completeness-and-schema-quality/diagram-1.png)

*Notice that "withheld" and "not applicable" never reach the defect box, so nothing downstream is asked to fill them in.*

## The scorer is a switch statement

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.06-property-completeness-and-schema-quality) scores one invented employee record two ways. The record has eight properties; only three are present. The fill rate comes out at 38%. Scored against an access review that requires ID, department, manager, and end date, the same record is 3/4 and ready: the end date is an unknown the task accepts, and the missing middle name, the withheld salary, the stale office number, and the absent badge photo were never part of the question.

The core is a loop over the task's requirements, not the entity's fields. In this excerpt, `req` is one requirement, `s` is the property's state, and `r` is the report:

```go
if s == NotApplicable {
	continue // leaves the denominator; not a failure
}
r.Applicable++
switch {
case s == Present:
	r.Present++
case s == Withheld:
	r.Withheld = append(r.Withheld, req.Property) // access, not data
case accepts(req, s):
	r.Accepted = append(r.Accepted, req.Property+":"+string(s))
default: // absent, stale, invalid, or an unknown the task can't use
	r.Defects = append(r.Defects, req.Property+":"+string(s))
}
```

The tests check what the post claims: a low fill rate can still be ready for its task, an unknown manager blocks an access review because that task doesn't accept it, a withheld salary blocks the caller without being reported as a defect, a not-applicable property leaves the denominator, and absent, stale, and invalid values all land in the defect list.

The example takes states as input. A real system derives them from source records, validators, freshness rules, and the caller's permissions, which is where most of the work lives. Once you have those states, never flatten them back into "missing."

## A full graph can still be a bad model

A perfect completeness report can't rescue a bad schema. A high fill rate can hide terms nobody defined precisely, units that don't match what the application assumes, properties no authoritative source can actually supply, and deprecated fields with no migration path.

The tempting fix for an unhelpful graph is more detail. Split `Professor` into `ResearchProfessor` and `AdjunctProfessor`, add twenty properties, and surely the graph can answer more questions. Sometimes it can. But a distinction is worth modeling only if it changes a query, a policy, or a decision, and only if your data can actually populate it. Every new property is another thing that can be missing, ambiguous, stale, or disclosed to the wrong caller.

The same caution applies when you combine schemas. An employment model and an academic model may both describe "professor" while disagreeing about who owns the record and when it took effect. A shared label is not shared identity. Before you join them, decide which identifier links them, which system owns each property, and which one wins when they conflict.

So measure the schema by its questions. For each competency question, list the required properties and which absence states are acceptable. Track completeness per entity type, source, task, and schema version. Then track the thing you actually care about: how many wrong or blocked answers trace back to a missing or invalid property. Don't assume that higher completeness predicts better answers; check it.

And test the path into the model, not just the graph. The **context serializer**, the code that turns graph results into the text the model reads, is where a withheld property leaks if nobody checked it there. A complete graph can still leak a field during retrieval. A sparse graph can still be reliable for the narrow task it was built to serve.

## Guidelines

1. **Define completeness per competency question.** Every completeness number names its task, lifecycle state, and schema version; a test fails if a report lacks them.
2. **Report the numerator and denominator.** Publish `3/4 (schema employee-v3)`, never a bare percentage.
3. **Store absence as a state, not a blank.** Keep absent, unknown, not applicable, withheld, stale, and invalid distinct in storage and in the serializer.
4. **Never widen access to raise a score.** Count withheld properties separately from data defects, and alert if a backfill changes a withheld field to present.
5. **Forbid fabricated backfills.** Reject any job or model output that writes a value without a source record behind it.
6. **Add a property only when it changes a decision.** Name the query, policy, or decision it serves and the source that will populate it.
7. **Test the serializer with an unauthorized field.** Assert that a withheld property never appears in the model's context.

Property completeness is a diagnostic, not a target. The goal is the smallest set of well-defined, source-backed properties that supports the decision you actually have to make, without hiding what you don't know. Next in the [series](https://substack.com/@soypetetech), I'll take these schema decisions upstream to extraction: how an ontology can constrain what a model is allowed to pull out of a document without pretending the model's guess is validated knowledge.
