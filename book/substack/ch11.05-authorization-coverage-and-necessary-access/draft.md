---
title: Allowed Is Not the Same as Needed
module: ch11.05-authorization-coverage-and-necessary-access
scheduled: 2027-02-24
mood: professor
---

A customer asks the support assistant whether her last three orders qualify for a refund. The assistant runs `SELECT *` on her order history and puts 50 orders into the prompt: totals, statuses, shipping addresses, the last four digits of each card. Every one of those fields was authorized. The task needed three numbers.

Nothing in that story trips an alarm. No policy was violated, no secret leaked across a tenant boundary, and the answer was probably right. That is exactly why I want to talk about it. Our access-control checks answer "may this actor read this?" and stop. Nobody is asking "did this task need it?"

This is part of my [context engineering series](https://substack.com/@soypetetech), where context means everything we put in front of a model so it can do one job. The last post separated permission to read from permission to act: retrieving a payment record does not authorize refunding it. This one stays on the read side and asks a narrower question: of everything we were allowed to read, how much did we have any business including?

## Two questions, two answers

An **agent** here is a model that proposes tool calls, such as a database query, in a loop. The **host** is the application code around it that decides what actually runs and what goes into the prompt.

The host has to answer two different questions before context reaches the model.

**Authorization** asks whether retrieval is permitted for this actor, purpose, resource, action, and time. It is a yes or no from a policy, and least privilege is the practice of keeping that "yes" as small as the role allows.

**Data minimization** asks whether the task needed the fields and records actually retrieved. It is a question about this request, not about the role.

A support role may be authorized to read a thousand customer records while a single refund check requires three. Least privilege controls what the system may access. Necessary access controls what it chooses to include for this task. You can get the first one perfect and still ship 197 fields of exposure per request.

## Give the gap a number

I need something I can put in a test, so the book this series comes from uses a term for the overlap. It is my proposed terminology, not an established authorization standard:

```text
necessary-access precision = authorized and task-necessary included items
                             / included items
```

An **item** is whatever unit you choose to count: a field, a row, a passage, a graph path, a context block. Pick one and keep it.

"Task-necessary" has to come from somewhere, and it cannot be the model's opinion. It comes from a **task plan**: a reviewed, versioned statement of what a task type needs. A refund check might declare required slots (the totals of the three orders in question), eligible sources, a field projection, a row limit, and a time window. The plan says "these three totals." The policy says "you may read all of this." The metric measures how close the included set came to the plan.

One rule matters more than the formula. **Report unauthorized inclusion separately.** If a forbidden item gets into context, that is an access-control incident, not a slightly lower precision score. A blended number would let one leaked salary field average out behind a lot of correctly scoped order totals.

And the metric is an evaluation, not a decision. The decision belongs to the **policy gate**: the host check that drops any item the policy does not allow before it can reach the prompt. That gate still rejects an unauthorized item even when the task plan says the task would benefit from it.

![Policy and task plan feed two separate checks: the gate blocks what is not allowed, and the projection keeps only what the plan requires before anything reaches the model.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.05-authorization-coverage-and-necessary-access/diagram-1.png)

*Notice that "not allowed" exits to its own incident box. It never reaches the scoring step as a fraction.*

## Bound necessity before you retrieve

The cheapest place to minimize is the query itself. If the task plan declares a field projection and a row limit, the tool the agent calls can enforce them, and `SELECT *` never becomes an option.

Tool design and authorization work together here. A narrow query interface reduces accidental breadth: `order_totals(customer, last_n)` cannot wander into card digits. Resource policy prevents disallowed breadth: even a sloppy query cannot read what the role is not granted. You want both, because each one fails differently.

Some tasks cannot know their full scope up front. A refund check might discover that one order was split across two shipments. Retrieve progressively: fetch the declared slots first, and expand only when the earlier result says the plan's next step is needed. When the scope changes materially, such as from "three orders" to "every order since 2023," ask the user before widening it.

What I would not rely on is the model narrating its own restraint. A reasoning trace that says "I only need the last three orders" is not an enforcement mechanism. The projection in the tool is.

## Minimization alone starves the task

Optimizing only for small context is its own failure. The tightest possible retrieval is no retrieval, and its precision is meaningless because nothing got answered.

So pair necessary-access precision with **coverage**: the share of the plan's required slots that actually made it into context. Add retrieval recall, task success, and safe abstention (the assistant saying "I don't have enough to answer" instead of guessing) when you evaluate the whole system.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.05-authorization-coverage-and-necessary-access) scores three retrievals against an invented table of 50 orders, four fields each, all readable by the support role. The task plan needs three totals.

```text
select-star    included=200 precision=0.015 coverage=1.00 unauthorized=0
plan-bounded   included=  3 precision=1.000 coverage=1.00 unauthorized=0
starved        included=  1 precision=1.000 coverage=0.33 unauthorized=0
```

`SELECT *` is fully authorized and complete, and 197 of its 200 items had no business in the prompt. The starved run is perfectly minimal and useless. Only the plan-bounded run is both. Inside the scorer, `p` is the policy, `plan` is the task plan, and `r` is the report. The core loop is short, and the order of the cases is the point:

```go
for _, it := range included {
	present[it] = true
	switch {
	case !p.Allowed[it]: // forbidden: an incident, never "necessary"
		r.Unauthorized = append(r.Unauthorized, it)
	case plan.Required[it]: // allowed and in the reviewed plan
		r.NecessaryAuthorized++
	}
}
```

The tests check all three runs, plus a case where the task plan requires a payroll field the policy forbids. The gate drops it, and the scorer lists it as unauthorized instead of crediting it as necessary.

The example is deliberately small. It simulates projection on an in-memory list rather than in a real query, and it has no policy engine or model. That is fine for the claim it tests. It does not tell you what "necessary" means for an open-ended research task, and neither can I. The denominator only exists for tasks someone has reviewed, which is why the plan is versioned and the fixtures are reviewed by a person.

## What to measure in practice

For each task type with a reviewed plan, I would log included fields and records, necessary items, unauthorized items, bytes and tokens (as cost, not as quality), clarification rate, required-slot satisfaction, and the downstream outcome.

Then write fixtures for the shapes that go wrong: a broad `SELECT *`, pagination that keeps fetching past the row limit, an optional prefetch that runs on every request, a clarification boundary, and a task whose required evidence expands after the first result. Each one is a place where context can quietly get wider than the job.

## Guidelines

1. **Declare required slots, projections, and row limits in a versioned task plan.** Review it like code, and score retrieval against it rather than against the model's opinion.
2. **Report unauthorized inclusion as its own count.** Fail the test on any nonzero value instead of folding it into a precision score.
3. **Enforce projection in the tool, not in the prompt.** Make `SELECT *` impossible for task types that declare fields.
4. **Pair necessary-access precision with required-slot coverage.** Reject a change that raises one by dropping the other below its threshold.
5. **Expand scope progressively and ask before widening it materially.** Test that a split shipment fetches one more record, not the whole history.
6. **Keep the policy gate ahead of task necessity.** Test that an item the plan wants but the policy forbids never reaches context.

Least privilege decides what a system may touch. Necessary access decides what it actually puts in front of the model for this task. Reliable systems need both, and both belong in code you can test, outside the model. Next in the [series](https://substack.com/@soypetetech), I'll step back to old UNIX ideas: small, composable components whose boundaries line up with the ones we have been drawing, and what that buys you when one of them fails.
