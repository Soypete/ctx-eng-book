---
title: Missing Is Not One State
subtitle: Measure whether properties support a task without turning uncertainty or access restrictions into cleanup jobs.
module: ch08.06-property-completeness-and-schema-quality
mood: confused
scheduled: 2027-01-08
---

Imagine a cleanup job writing today's date into every blank employee `end_date`. The data quality dashboard improves. Every active employee is now terminated on paper.

In this invented scenario, the team keeps going. A model supplies missing middle names. Salary still looks incomplete, so someone grants the loading job access to compensation data. Now salary can reach an internal AI assistant's answers for people who were never allowed to see it.

Nothing here requires malicious intent. The metric asked for values, and the team produced values.

This is part of my [context engineering series](https://substack.com/@soypetetech). The previous post asked whether a graph contains the records and relationships its questions need. Here I'm asking whether those records contain the facts needed for a decision. **A property is only missing relative to a requirement, and missing is not one state.**

## Start with the question, then count

A **knowledge graph** stores entities, such as employees, and relationships, such as who manages whom. A **property** is a fact attached to an entity: department, manager, end date. The **schema** defines the entity types and properties the system can represent. The requirement problem applies to rows and JSON records too; a graph database isn't what makes a missing manager matter.

A **fill rate** counts populated properties against all the properties the schema permits. That is easy to compute. It also confuses what you *could* record with what you *need* to know.

An employee without a middle name can be complete for an access review. An employee without the manager needed to approve access cannot. Counting both blanks equally hides the difference that matters to the application.

I start with a **competency question**: a specific question the data must answer. For example, “Does this person still need access to the finance systems?” List the properties required to answer it, then apply the relevant entity type, jurisdiction, lifecycle state (active, on leave, terminated), source scope, and schema version. Those rules determine which properties are applicable.

Property completeness is **present applicable properties / applicable properties**. Report the pair alongside the percentage and schema version: `3/4 (75%, schema employee-v3)`. That makes the denominator inspectable when a schema change moves the score.

There is another decision to record: which absence states the task accepts. That is how a record can be ready for a task without every applicable property having a value.

## Give each blank a meaning

I keep these states separate:

- **Present:** the property has a usable, validated value.
- **Absent:** the expected source did not supply the property.
- **Unknown:** the source explicitly says the value is not known.
- **Not applicable:** the property does not apply to this entity.
- **Withheld:** the caller is not authorized to receive the property.
- **Stale:** a value exists but violates this task's time requirements.
- **Invalid:** a value failed structural or semantic validation.

These are decisions about evidence, applicability, time, and access. They are not interchangeable spellings of `NULL`.

If a source sends the same blank for “not supplied” and “explicitly unknown,” that blank alone cannot establish which happened. Preserve what the source actually says; don't promote ambiguity into an explicit unknown just to pass a check. An unknown end date for active employment *may* be correct. An unknown manager can still block the access review.

Also, don't store a caller's view as a permanent fact about the employee. Withheld depends on who is asking. Stale depends on the task's time requirements. A record can remain unchanged while either classification changes.

The implementation needs source evidence and validation results, plus the authority and time rules used to interpret them. Define what a date means before using it to judge freshness: when employment took effect and when a loading job copied the record are different facts. A recent copy does not, by itself, establish that the employment information is current.

Back to the cleanup job: a fabricated end date erases uncertainty, and an invented middle name supplies something the access review never required. Widening salary access turns a permission boundary into a disclosure. None of these operations establishes that the decision is better supported.

![Task requirements lead to property classification, with separate paths for present values, accepted unknowns, inapplicable properties, withheld properties, and defects.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.06-property-completeness-and-schema-quality/diagram-1.png)

*Notice that accepted unknowns, inapplicable properties, and access restrictions take different paths through the report.*

## The scorer loops over requirements

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.06-property-completeness-and-schema-quality) scores an invented employee record for an access review requiring employee ID, department, manager, and end date. It reports `3/4 (schema employee-v3)` and ready: the end date is an unknown that this example's task explicitly accepts. The task does not require salary, middle name, office number, or badge photo.

Here is the core excerpt. `req` is the current requirement, `s` its property's state, and `r` the report. `accepts(req, s)` checks whether the requirement's `AcceptAbsent` list permits that state.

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

Only present values enter the numerator. Not applicable leaves the denominator. An accepted unknown stays in the denominator without becoming a defect. A required withheld property also stays in the denominator and blocks readiness, but goes into the access list rather than the defect list.

**Ready means both lists—defects and withheld properties—are empty.** It means this example's requirements are satisfied, including permitted absence states. It does not mean the employee should retain access or that an AI answer is correct.

The tests cover accepted and unaccepted unknowns, withheld salary, inapplicable properties, and absent, stale, and invalid values. The scorer takes states as input; it does not implement source validation, authorization, freshness checks, or model evaluation. Its evidence is narrower and useful: those states produce different reports instead of disappearing into a fill rate.

## Carry the distinction into the answer

A completeness report also needs a sound schema behind it. Define each property's meaning, authoritative source, time semantics, and permitted disclosure. If sources disagree about an employee, specify the linking identifier, property ownership, and conflict rule. A shared name does not establish shared identity.

I would add an employee property only when it changes a query, policy, or decision and an authoritative source can supply it. More fields create more opportunities for ambiguity, stale values, and unauthorized disclosure. A populated field with the wrong meaning is still wrong.

Then check the **context serializer**, the code that turns retrieved records into text for the model. The state distinction has to survive that conversion. An accepted unknown end date must not emerge as a fabricated date. A salary withheld from this caller must not appear as a value in the model's context. Permitted disclosure governs the representation too; a withheld marker is not automatically appropriate for every caller.

Test the stored representation and the resulting context with a complete record, permitted absence states, contradictory sources, deprecated properties, unit mismatches, and unauthorized fields. A serializer assertion can establish that salary was excluded. It cannot establish that the model will never invent a salary.

For that, evaluate the answers as well. Keep a versioned set of competency questions and expected outcomes. Compare completeness by entity type, source, task, and schema version with downstream failures. For the access review, distinguish a blocked answer caused by an unknown manager from an answer that invents an end date despite receiving an explicit unknown. Those failures call for different fixes. A higher completeness score is a diagnostic to investigate, not evidence by itself that answers improved.

## Guidelines

1. **Define the denominator before reporting it.** Record the task, applicable scope, lifecycle state, and schema version; publish the numerator and denominator alongside the percentage.
2. **Require evidence for each state.** Preserve explicit source unknowns and validation results; evaluate withholding for the caller and freshness against the task's time rules.
3. **Specify permitted absence per requirement.** Test that an accepted unknown can pass while an unaccepted unknown blocks readiness.
4. **Keep access restrictions out of cleanup work.** Test that a required withheld property blocks the caller without becoming a data defect.
5. **Reject invented completeness.** Require an authoritative source for populated properties, including values proposed by a model or loading job.
6. **Test through to context and answers.** Assert that unauthorized values stay out of model context, then trace wrong or blocked answers back to their property states.

I want the smallest set of well-defined, source-backed properties that supports the decision without hiding uncertainty. A blank can be correct, and a populated field can be a bug. Next in the [series](https://substack.com/@soypetetech), I'll move these schema decisions into extraction: constraining what a model can pull from a document without treating its guess as validated knowledge.
