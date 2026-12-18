---
title: Fast Is Not Fresh
module: ch07.03-freshness-consistency-and-partial-failure
scheduled: 2026-12-16
mood: confused
---

A customer upgrades to Premium at 10:03. At 10:05 they ask the support assistant why a Premium feature is still locked. The assistant reads their profile, sees `Basic`, and politely explains that they need to upgrade.

Billing knew about the upgrade. Billing is the **authority** for entitlements: the one system that owns that fact. The profile cache the assistant read had not caught up. Both lookups finished in milliseconds, so every dashboard said retrieval was healthy. This is an invented example, but the shape is common: the prompt contained an answer from the past, and nothing in the system knew it.

This post is part of my [context engineering series](https://substack.com/@soypetetech). **Context** here means everything the application puts in front of the model for one request: the user's message, plus records it looked up from databases, APIs, and search indexes. In the previous post I described a **context assembly pipeline**: the application code that turns a task into a **retrieval plan** (a list of lookups, each marked required or optional), runs them, and emits two things — the text the model sees and a **manifest**, a machine-readable record of what was fetched, what failed, and why the pipeline decided to continue. This post is about the decision that record explains: was the evidence good enough to proceed?

My argument: freshness, consistency, and **partial failure** (some lookups worked, some didn't) are policy decisions the application makes *before* anything is serialized into the prompt. They are not things you can ask the model to sort out.

## A prompt can contain several different pasts

Context pulled from several systems has no automatic "now." A search index was built at 10:00, an account row read at 10:04, a fulfillment event took effect at 10:02. If the pipeline only records when it fetched each one, all three look equally current.

So track the times a source can actually defend:

- **event time**: when the underlying thing happened;
- **effective time**: when a value became true in its domain (the upgrade took effect at 10:03);
- **source version or snapshot**: which database state, API version, or derived view you read;
- **indexed or transformed time**: when a derived copy, such as a search index or cache, was built;
- **retrieval time**: when your pipeline got it.

Retrieval time is the one everybody logs, and the least useful of the five. A result does not become fresh because it arrived quickly. And a source that can't tell you when its value became true can't satisfy a task that needs to know.

Then write down a **freshness policy** for each input in the plan: how old, or how far behind, this task allows the value to be. The pipeline compares the source's times against that policy and decides. A **required** input is one the task can't run without; an **optional** one can be missing if the application has a reduced answer ready, which I'll call **degrading**.

![A planned input is read from its authority and checked against the task's freshness policy; failures retry, degrade, or stop depending on whether the input is required.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.03-freshness-consistency-and-partial-failure/diagram-1.png)

*Notice that "stop" is a normal exit, not an error path: a required input that can't be made fresh enough ends the request.*

## Consistency is a task requirement

Strong versus eventual consistency is not a setting you pick by waiting longer. Independent services don't share a transaction or even the same idea of a version. Querying five of them in parallel does not give you a coherent snapshot unless something in your architecture was built to provide one.

So start from what the task needs. A product recommendation can tolerate a catalog description that is an hour old. Charging an account can't tolerate a revoked entitlement just because a cache hasn't caught up. For any field that gates an action, read the authority, and use a version token or effective time to detect a change between approval and commit. Read related fields from one snapshot when the database supports it. Allow stale evidence only where the task's policy says so, and stop or ask the user when the consistency it needs can't be established.

Telling the model "this record may be stale" can improve how it phrases an answer. It cannot make an unsafe transaction safe. The application owns that decision.

## "Partial failure" is too coarse

A plan with five lookups can produce five different outcomes. Saying "partial failure" tells you nothing until you also know which lookups this task requires. The pipeline needs names for what happened:

| Outcome | Meaning | Typical response |
|---|---|---|
| `empty` | the query succeeded and found nothing | proceed if absence is valid evidence |
| `denied` | the caller lacks permission | stop, narrow the task, or escalate |
| `stale` | data violates this task's freshness policy | refresh, read the authority, or stop |
| `timeout` | the result is unknown within the deadline | retry within budget; degrade if optional, stop if required |
| `invalid` | the response broke its schema or contract | quarantine it and surface an integration failure |
| `conflict` | sources disagree under the authority rule | resolve deterministically or stop |

**Graceful degradation** is not "answer with whatever arrived." It is a reduced behavior you defined ahead of time. An order assistant can answer with a tracking link when optional support history is unavailable. It should not say an order is refundable when the refund-policy lookup failed.

## Retry under one deadline

Reads are usually safe to retry, but retries cost latency, rate limits, and money, and they can return a *newer* version partway through assembly. Give the whole assembly one deadline and let each lookup's retries draw from it. Retry only failures you've classified as transient, with backoff. Don't retry a permission denial, a schema failure, or a valid empty result; none of those get better on the second try. And if you send the same read to two replicas and take whichever answers first, you've written a latency policy, not a correctness policy. They can return different versions.

## Resolve contradictions before serialization

Back to the opening. The profile cache says `Basic`; billing says `Premium`. Labeling each value with its source helps a human understand the disagreement, but it isn't conflict resolution. If you paste both into the prompt and let the model pick based on prose, you've made the model the authority for entitlements.

The pipeline already knows billing is the authority. It can keep the cache's answer in the manifest as diagnostic evidence, but the value that reaches the prompt is billing's, and only if it is fresh enough.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.03-freshness-consistency-and-partial-failure) is a small assembler with fake sources and no model. Each planned input lists its sources with the authority first. `authority` is the authority's reading and `res` is the manifest entry for this input:

```go
if authority == nil {
	res.Outcome = Empty
	return res
}
res.Source, res.Value = authority.Source, authority.Value
// Freshness is judged on when the value became true, not when we fetched it.
if in.MaxAge > 0 && a.Now().Sub(authority.Effective) > in.MaxAge {
	res.Outcome = Stale
	return res
}
// The cache's disagreeing answer stays in res.Evidence for operators;
// the authority rule, not prose in the prompt, decides the value.
res.Outcome = OK
```

Earlier in the same function, if the authority itself fails, the input gets that failure's outcome. The cache does not get promoted to stand in for billing. The tests check that billing wins over an outdated cache, that a value fetched just now but effective two days ago is `stale`, that a required timeout stops while an optional one degrades, that denials are never retried, and that retries share one deadline.

Some disagreements have no authority. Two human-written incident reports might give different start times. Neither is state; both are claims. The example keeps both with their sources, marks the input `conflict`, and promotes neither to fact. The difference that matters is between conflicts an application rule settles and disagreements that legitimately need a person.

## Measure the wrong proceed

Freshness and consistency belong in the retrieval plan, not in prose added afterward. For each required input, define its authority, the version relationship or maximum age it needs, which failures are worth retrying, and what happens when the requirement can't be met.

Then measure it: stale-result rate, conflicts by source pair, required-source failures, how often you degrade, deadline exhaustion. One metric matters more than the rest: **incorrect proceed decisions**. Did the pipeline continue when its own policy said the evidence wasn't good enough? Low latency does not compensate for that. To test it, plant a stale cache or a conflicting record, run the same task repeatedly, and check both the assembled context and the decision.

## Guidelines

1. **Judge freshness on effective time, not retrieval time.** Test that a value fetched now but effective two days ago is rejected for a task with a one-day policy.
2. **Name one authority per gating field.** Assert that a stale cache never overrides it, and that its failure is not papered over by a secondary source.
3. **Classify every lookup outcome.** Keep `empty`, `denied`, `stale`, `timeout`, `invalid`, and `conflict` distinct in the manifest.
4. **Give the whole assembly one deadline.** Retry only transient failures, and never retry denials, schema failures, or valid empty results.
5. **Define degraded behavior before you need it.** An optional source may degrade the answer; a required one stops it.
6. **Track incorrect proceed decisions.** Plant stale and conflicting inputs and count how often the pipeline continued anyway.

A distributed context pipeline can't eliminate partial failure. It can keep partial failure from turning into confident wrong answers, by deciding freshness, authority, and outcome before anything reaches the prompt. Next in the [series](https://substack.com/@soypetetech), I'll turn the manifest into a number: hydration coverage, a metric I'm proposing for the gap between the context a task required and the context that actually arrived usable.
