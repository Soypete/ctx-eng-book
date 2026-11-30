---
title: Allowed Is Not the Same as Needed
subtitle: Measure what a task needs separately from what an agent is allowed to read.
module: ch11.05-authorization-coverage-and-necessary-access
mood: professor
scheduled: 2027-02-24
---

A support assistant may be authorized to read a thousand customer records while the task requires three. If it retrieves the whole set, the permission check still passes. That is the failure I want to catch: everything was allowed, and most of it had no business being there.

I call **context** everything we put in front of a model so it can do a job. This is part of my [context engineering series](https://substack.com/@soypetetech), but the argument stands on its own: permission to read something does not make it useful for the current request. The last post separated permission to read from permission to act; this one stays on the read side and asks how much of what we were allowed to read we had any business including.

An **agent** is a model that proposes tool calls in a loop. The **host** is the application code around it that decides what runs and what reaches the model. I want the host to enforce the distinction between allowed and needed, then measure whether it worked.

## Permission is only the first question

**Authorization** asks whether retrieval is permitted for this actor, purpose, resource, action, and time. **Least privilege** controls what the system may access.

**Data minimization** asks whether this task needed the fields and records actually retrieved. Necessary access is the task-level choice of what to include from the allowed set.

These checks have different jobs. A narrow query interface reduces accidental breadth. Resource policy prevents disallowed breadth. Giving an agent a smaller tool does not replace authorization; passing authorization does not justify a broad query.

The practical question is not just “can our support role read this table?” It is “what does this particular request require from that table?”

## Put the task's needs somewhere testable

A **task plan** is a reviewed, versioned statement of what a task type needs. Its **required slots** are the pieces of evidence needed to complete the task. A **field projection** is the explicit list of fields retrieval should return.

The plan can declare required slots, eligible sources, field projections, row or path limits, time windows, and escalation conditions. Those declarations turn “retrieve less” into something the tool can enforce.

For a bounded customer-record request, I would make the plan answer:

- Which records and fields fill the required slots?
- Which sources are eligible, and what time window applies?
- What limits stop retrieval, and what discovery requires clarification?

That is where I would make provenance and freshness requirements concrete: declare the eligible sources and time windows before retrieval. A count of included items cannot substitute for those requirements.

In the Go example below, the plan is a struct with a version string and a map of required item identities. It is deliberately smaller than the full task-template design. It does not implement source eligibility, time windows, or escalation conditions.

## Measure the overlap without hiding a leak

The book this series comes from calls the overlap **necessary-access precision**. This is proposed terminology, not an established authorization standard.

First, define an **item**, the unit being counted. It might be a field, row, passage, graph path, or context block. The Go example uses a field of a particular row: a cell, not just a column name. That identity matters. The right field from the wrong record does not fill the required slot.

**Necessary-access precision = authorized and task-necessary included items / included items.**

Label necessity against the versioned task plan. Do not ask the model to grade its own restraint.

**Report unauthorized inclusion separately.** An access-control incident must not disappear into an average with unnecessary-but-authorized data. The precision score evaluates the included set; it does not grant permission.

The **policy gate** is the host check that rejects items the policy does not allow. It must reject them even when the task plan says they would be useful. “But I needed it” is not an access policy.

Minimization also needs a companion measure: **required-slot coverage**, the share of the plan's required slots present in context. A retrieval can include only necessary items and still leave the task without enough evidence. Pair precision with coverage before celebrating a smaller prompt.

![The policy gate blocks disallowed items separately; task-plan projection narrows allowed items before context reaches the model and evaluation.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.05-authorization-coverage-and-necessary-access/diagram-1.png)

*Notice the separate blocked-item branch: task necessity never overrides policy, and security reporting stays separate from precision and coverage.*

The diagram shows the logical checks. A blocked attempt is distinct from an unauthorized item actually reaching context; keep that distinction when evaluating the included set.

## Make the tool enforce the plan

The cheapest place to bound retrieval is before it happens. Give the query an explicit field projection and row limit. A task-specific interface should expose the scope the task needs, with resource policy still controlling what is allowed.

I would start at the tool implementation: find where it builds the query, then apply the plan's declared fields and limits there. A reasoning trace saying “I only need these records” is not enforcement. The tool has to make the narrower request.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.05-authorization-coverage-and-necessary-access) is a runnable demonstration of the checks and evaluation. Here is its task-plan structure and projection function. `Item` identifies a field of a particular row; `candidates` is the list being narrowed.

```go
type TaskPlan struct {
	Version  string
	Required map[Item]bool
}

// Project keeps only the items the task plan declares.
func Project(plan TaskPlan, candidates []Item) []Item {
	var out []Item
	for _, it := range candidates {
		if plan.Required[it] {
			out = append(out, it)
		}
	}
	return out
}
```

The example's bounded path applies `Gate` to the candidates, then `Project`, then `Evaluate` to the resulting context. The gate enforces permission; projection keeps the plan's required items; evaluation measures what survived.

It uses an invented in-memory dataset, with no database, policy engine, or model. Filtering an already-fetched list demonstrates context minimization, not a narrower database read. In the actual tool, push the projection and limits into retrieval.

The example compares these outcomes:

| Retrieval | Necessary-access precision | Required-slot coverage |
| --- | --- | --- |
| Broad `SELECT *` | Includes unnecessary items | Complete |
| Bounded by the plan | Includes only necessary items | Complete |
| Starved | Includes only necessary items | Incomplete |

All of these runs are authorized. That is why permission alone cannot distinguish the useful retrieval from either failure.

A separate test deliberately passes a forbidden payroll item directly to `Evaluate`, bypassing the gate. The evaluator reports it as unauthorized and does not credit it as necessary, even though the plan requests it. The test then checks the gate separately to verify that it removes the item. Those are different assertions, not a claim that a dropped item somehow remained in context.

## Let evidence expand scope deliberately

Some tasks cannot declare every required item at the start. Retrieve progressively when later evidence is conditional: fetch the declared evidence, then expand when the result calls for the next step. Put escalation conditions in the plan and ask for clarification when scope changes materially.

Test that boundary alongside broad queries, excessive pagination, and optional prefetch. Also test a task whose required evidence expands after the initial result. These are concrete ways retrieval can exceed the job or stop too early.

For evaluation, measure included fields and records, necessary items, unauthorized items, bytes and tokens as cost measures, clarification rate, required-slot satisfaction, and the downstream outcome. Pair precision and coverage with retrieval recall—whether retrieval found the required evidence—task success, and **safe abstention**, declining to answer when evidence is insufficient.

Use reviewed task fixtures: test cases whose expected needs have been checked. For open-ended work, “necessary” is not generally knowable. I would not turn an uncertain task definition into a confident score.

## Guidelines

1. **Version the task plan.** Declare required slots, eligible sources, projections, limits, time windows, and escalation conditions before scoring retrieval.
2. **Define the counted item.** Bind required fields to the intended records and use that same unit throughout evaluation.
3. **Enforce policy before inclusion.** Test that a required but forbidden item is rejected, and report unauthorized inclusion separately.
4. **Push projections and limits into retrieval.** Check the tool's query, not just the model's reasoning or the final prompt.
5. **Evaluate sufficiency alongside minimization.** Test broad, bounded, and starved retrievals against required-slot coverage and task outcomes.
6. **Test scope expansion.** Exercise pagination, prefetch, conditional evidence, and the point where the tool must ask for clarification.

I want both questions answered in code outside the model: may this system read it, and does this task need it? A passing permission check answers only the first. Next in the [series](https://substack.com/@soypetetech), I'll look at UNIX-inspired isolation and workspaces as ways to make these boundaries concrete.
