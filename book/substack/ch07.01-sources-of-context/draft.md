---
title: An Empty Result Is Not a Failed Query
module: ch07.01-sources-of-context
scheduled: 2026-12-11
mood: professor
---

The order service times out. The context builder converts the error into an empty list. The assistant confidently tells the customer there are no orders.

This is an invented failure, but the false claim was manufactured before the model answered. The application erased the distinction between “the query found nothing” and “the query did not finish.” No amount of polite prompt wording can recover evidence the pipeline discarded.

The previous post in my [context engineering series](https://substack.com/@soypetetech) separated the owners and lifetimes of retained state. This post follows that state to the model. **Every source contributing to context needs a contract for authority, scope, time, and failure.**

The practical question is not just where your context lives. It is which inputs became eligible for this task, why they were selected, and what their absence means.

## Context is a working view

**Invocation context** is the bounded input supplied to one model call. It can include the user request, application policy, workflow progress, database results, documents, and tool observations. A **tool observation** is the result returned from an application operation, such as an order lookup.

Think of that context as a task-specific view assembled from several sources. It is not the underlying database, and it is not necessarily a mutually consistent snapshot of every service. The application chooses fields, filters records, transforms results, and cuts material to fit its budget.

Some inputs arrive directly, without a remote query. A user message is still a source with an identity and an authority level. Static application policy is another. A generated summary is a transformation of source material, not a fresh independent authority.

I want the system to keep those differences visible. An old support ticket can be relevant evidence about a past case. It cannot become today's account policy simply by appearing near the top of a search result.

## Write the contract before adding the connector

A **source contract** states what a contributor can support and the conditions under which the application may use it. A tenant is the active organization or workspace boundary. For an order-status task, I would write a small inventory:

| Source | Permitted role | Selection and scope | Failure behavior |
|---|---|---|---|
| Order database | Account's order records | Bounded lookup for authenticated tenant and user | Distinguish empty, denied, and unavailable |
| Fulfillment service | Current shipment state | Lookup by resolved order ID under service policy | Preserve timeout and freshness status |
| Prior support cases | Historical evidence | Search within permitted account scope | Mark optional evidence unavailable |
| User message | Current request and assertions | Direct input for this interaction | Clarify ambiguous order references |

The model should not supply a new tenant identifier to broaden a query. The application binds the authenticated identity and permitted scope before retrieval.

Each inventory row also needs temporal meaning and a budget. **Provenance** identifies the source record and transformations behind the supplied value. **Effective time** tells us when the source says a value applies; retrieval time tells us when we fetched it. Those are different questions.

For budgets, name the result limit, selected fields, and allowed latency. For failure, distinguish empty, denied, stale, timed out, malformed, and unavailable. A task can tolerate some missing optional evidence while refusing to proceed without a required source. That choice belongs in application policy.

![A scoped task selects sources through contracts; typed success and failure outcomes remain visible when context is assembled.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.01-sources-of-context/diagram-1.png)

*Notice that an unavailable source produces an explicit outcome, not an empty successful result.*

## Preserve the outcome in code

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.01-sources-of-context) wraps fake source adapters, meaning functions that fetch and validate a source's response. It uses invented order data and does not contact a database, model, or remote service.

The adapter returns records or a typed error. The wrapper preserves the difference between a denied lookup, a timed-out lookup, another failure, and a successful empty result:

```go
switch {
case errors.Is(err, ErrDenied):
	return Result{Source: name, Status: "denied"}
case errors.Is(err, context.DeadlineExceeded):
	return Result{Source: name, Status: "timeout"}
case err != nil:
	return Result{Source: name, Status: "error"}
case len(rows) == 0:
	return Result{Source: name, Status: "empty"}
default:
	return Result{Source: name, Status: "ok", Rows: rows}
}
```

The example's order-status policy stops when the required order source fails and allows an explicitly limited answer when only optional history fails. It treats a successful empty order lookup as evidence of no matching orders within the query's scope—not as a statement about every order in the system.

Tests verify those distinctions and check that an unexpected error does not leak its details into model-visible context. The implementation demonstrates outcome handling, not authentication, real deadlines, or a complete freshness policy. The fake adapters stand in for source integrations that must enforce those properties.

I would test the actual integrations separately with wrong-tenant IDs, malformed responses, stale timestamps, pagination boundaries, and permission changes. A tidy result envelope cannot compensate for an adapter that queried the wrong account.

## Source types carry different meanings

Operational databases are useful when you know the record and fields you need. Select only eligible columns and rows. A transaction's consistency guarantees apply within its documented boundary; combining that result with a remote service does not create a global snapshot.

Search indexes are derived representations. They help discover candidates, but ranking is not authority. Preserve the path back to canonical content and validate current records when the decision requires it. Returning more similar documents does not establish that the required evidence was among them.

Event streams describe changes under particular ordering and delivery guarantees. A **projection** computes a current view from those events. If you need current shipment state, define how duplicate, late, or replayed events affect that projection instead of dumping recent messages into a prompt.

Analytical stores can supply useful aggregates with intentional delay. Include the population, time window, definition, and data cutoff. An average with no denominator or interval leaves the model to invent meaning that the data platform should have provided.

These differences are why I start with a source inventory. Adding another connector can increase the amount of available text while making the answer harder to trust. The inventory forces each contributor to earn a role in the task.

## Guidelines

1. **Inventory every contributor for one task.** Include direct inputs, static policy, workflow state, and generated summaries alongside remote stores.
2. **Bind identity scope before selection.** Test that a model-supplied identifier cannot broaden tenant or user access.
3. **Preserve typed absence and failure.** Assert that timeout, denial, and successful empty results remain distinguishable.
4. **Define authority and temporal meaning.** Keep retrieval time separate from effective time and historical evidence separate from current policy.
5. **Bound each source's contribution.** Test selected fields, record limits, and the response when required evidence exceeds the budget.
6. **Trace the supplied view.** Record source versions, transformations, exclusions, and missing inputs alongside the answer.

The model can only work with the distinctions the application preserves. Give every source a purpose, an authority, and an honest failure outcome. Next in the [series](https://substack.com/@soypetetech), I'll turn this inventory into an executable context-assembly pipeline that emits both the model's input and a record of how it was built.
