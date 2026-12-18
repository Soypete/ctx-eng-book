---
title: An Empty Result Is Not a Failed Query
subtitle: Every source contributing to context needs a contract for authority, scope, time, and failure.
module: ch07.01-sources-of-context
mood: professor
scheduled: 2026-12-11
---

The order service times out. The application assembling the model's input converts the error into an empty list. The assistant confidently tells the customer there are no orders.

This is an invented failure, but the false claim was manufactured before the model answered. The application erased the distinction between “the query found nothing” and “the query did not finish.” Polite prompt wording cannot recover evidence the pipeline discarded.

The previous post in my [context engineering series](https://substack.com/@soypetetech) gave retained state an owner and a lifetime; this one follows that state, and everything else, to the model. I want the distinction between empty and failed settled before anything reaches the model. **Every source contributing to context needs a contract for authority, scope, time, and failure.** Adding another connector without that contract gives us more text, not necessarily a better answer.

## Context is a working view

**Invocation context** is the bounded input supplied to one model call. It can include the user request, application policy, workflow progress, database results, documents, and tool observations. A **tool observation** is the result of an application operation, such as an order lookup.

That context is a task-specific view assembled from sources. The application selects fields, filters records, transforms results, and cuts material to fit its budget. It is not the underlying database, and it is not necessarily a consistent snapshot across services.

Some inputs arrive without a remote query. A user message still has an identity and an authority level. Static application policy is another source. A generated summary is a transformation of source material, not a fresh independent authority.

An old support ticket can support a claim about a past case. It cannot become today's account policy because it ranked highly in a search. Keep policy and retrieved evidence distinguishable in the assembled input; relevance does not grant permission to instruct the application.

## Write the contract before adding the connector

A **source contract** states what a contributor can support and the conditions under which the application may use it. A **tenant** is the active organization or workspace boundary. **Provenance** identifies the source records and transformations behind a supplied value.

Time needs its own vocabulary. **Effective time** says when a value applies; retrieval time says when we fetched it. A freshness target defines how old the evidence may be for this task. Fetching a stale value now does not make it current.

For an order-status task, I would start with this inventory:

| Source | Authority and scope | Time and budget | Failure decision |
|---|---|---|---|
| Order database | Operational records for the authenticated tenant and user | Preserve snapshot or version and status-update time; select ID, status, and status-update time; limit to 5 recent orders | Required: distinguish valid empty results from denial or failure |
| Fulfillment service | Shipment state for the resolved order under service policy | Preserve retrieval and effective times; define freshness and latency limits | Preserve timeout or stale status; decide whether the task can proceed |
| Prior support cases | Historical evidence within permitted account scope | Preserve source timestamps; bound returned evidence | Optional: make unavailability visible |
| User message | Request and assertions for this interaction | Direct input within the invocation budget | Clarify ambiguous order references |

The order limit comes from a [bounded SQL lookup](https://github.com/Soypete/ctx-eng-book/blob/main/book/chapters/ch07-context-is-a-query/modules/ch07.01-sources-of-context.md) filtered by tenant and user. It selects recent orders; it does not prove that those are all the account's orders.

Before implementing that row, fill in the task's freshness target, expiration, latency allowance, and context allocation. Record the source identifiers, version, and transformations needed to explain what reached the model. There is no universal freshness tolerance, and I would not invent one for your order service.

Bind authenticated tenant and user scope in the application before selection. A model-supplied identifier must not broaden access. Validate the returned fields against the expected response structure, or **schema**, before treating them as evidence. Contract tests and versioning should make a provider's field change visible as malformed input instead of silently changing what “status” means.

![Source contracts govern bounded selection, preserve distinct outcomes, and feed a task-specific assembly decision.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.01-sources-of-context/diagram-1.png)

*Notice that successful empty results and unavailable sources reach the assembly decision as different outcomes.*

Here, “successful empty” requires a valid, completed lookup within its declared scope. A successful network response alone proves neither validity nor completeness. If pagination stops early or a budget removes evidence, do not turn the remaining subset into a complete inventory claim.

## Make the outcome control the answer

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.01-sources-of-context) uses fake **source adapters**: functions standing in for integrations that fetch and validate responses. It contacts no database, model, or remote service.

Its `fetch` wrapper returns a source name, status, and rows. It maps permission errors to `denied`, deadline errors to `timeout`, other errors to `error`, successful zero-row results to `empty`, and successful nonempty results to `ok`.

Those labels matter because the assembly function uses them to decide whether an answer is allowed. In this excerpt, `s.Required` marks a required source, `r` holds its result, and `decision` starts as `answer`:

```go
// A required failure must outweigh an optional failure.
if r.Status != "ok" && r.Status != "empty" {
	if s.Required {
		decision = "stop"
	} else if decision != "stop" {
		decision = "limited_answer"
	}
}
```

The calling application should skip the model call on `stop`. On `limited_answer`, it can supply available evidence together with the explicit missing-source status. On `answer`, a valid empty lookup still supports only “no matching orders within this query's scope.”

For required orders unavailable, the application should report that it could not retrieve the orders. It has no evidence for “you have no orders.” When orders are available but optional history times out, it may answer from the order records while disclosing that history was unavailable. Missing history cannot support a claim that no prior cases exist.

The example returns the decision and source results; it does not implement that caller or prove that a model follows the limitation. Its tests verify required/optional decisions, failure precedence, and that internal error details do not enter the returned results. They also check that rows returned alongside an error are discarded. That is a conservative failure policy, not support for partially complete answers.

The production contract is richer than this teaching example. It distinguishes stale, malformed, and unavailable results; the wrapper has only the generic `error` category for failures other than denial and timeout. Adapters must detect freshness and schema failures and return errors for that policy to work. The example does not enforce authentication, real deadlines, freshness, or completeness, and its result structure carries no scope, version, or truncation metadata.

I would test real integrations with wrong-tenant IDs, superseded records, pagination boundaries, and concurrent changes. When a paginated lookup fails after returning records, refuse a complete-inventory claim. A neat status field cannot repair a query against the wrong account or recover evidence cut from the result.

## Let the source determine the contract

Different sources need different evidence attached to their results. A database snapshot describes consistency within that database's guarantees. Combining it with a fulfillment response does not create a shared snapshot.

Search indexes are derived representations. Preserve the path back to canonical content, source timestamps, and authorization scope; validate the authoritative record when the decision requires it. Ranking finds candidates. It does not establish their authority or sufficiency.

Event streams describe changes. A **projection** computes a current view from those changes, with defined ordering, duplicate handling, and replay behavior. Preserve event times and projection versions instead of assuming recent messages describe current shipment state.

Analytical stores may be intentionally delayed. Their aggregates need a definition, population, time window, data cutoff, and version. That cutoff belongs in the source contract because it determines which claims the result can support.

These are reasons to keep the inventory explicit, not reasons to collect every source. Each contributor has to earn a role in this task.

## Guidelines

1. **Inventory every contributor for one task.** Include direct inputs, policy, workflow state, and summaries alongside remote stores.
2. **Bind identity scope before selection.** Test that model-supplied identifiers cannot broaden tenant or user access.
3. **Preserve distinct outcomes.** Test empty, denied, timeout, malformed, and stale results; make required failures stop the answer path.
4. **Check completeness before claiming absence.** Test pagination and truncation boundaries; refuse complete-inventory claims from interrupted lookups.
5. **Declare authority, time, and budgets.** Separate historical evidence from policy and effective time from retrieval time; set field, result, latency, and context limits.
6. **Trace the supplied view.** Record source versions, transformations, exclusions, and missing inputs so the answer's evidence can be inspected.

Better contracts do not guarantee a correct model response. They make missing, stale, conflicting, and overly broad inputs detectable before those inputs shape the answer. I want the application to preserve what it knows—and what it could not find out. Next in my [context engineering series](https://substack.com/@soypetetech), I'll turn this inventory into an executable assembly pipeline that produces both the model's input and a record of how it was built.
