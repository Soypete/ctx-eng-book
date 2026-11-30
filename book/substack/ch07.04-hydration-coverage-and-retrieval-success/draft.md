---
title: Every Call Succeeded. The Context Didn't.
module: ch07.04-hydration-coverage-and-retrieval-success
scheduled: 2026-12-18
mood: confused
---

Four retrieval calls. Four responses. The dashboard shows 100% retrieval success, and the refund assistant approves a refund it had no basis to approve.

This is an invented failure, but it's an easy one to build. The policy service returned well-formed JSON with no current refund rule in it. Every call worked. The context the model needed was never there.

The previous post in my [context engineering series](https://substack.com/@soypetetech) was about deciding whether stale, conflicting, or unavailable state should stop a request. This post is about measuring it. **A network success rate tells you your dependencies are up. It doesn't tell you the task is ready.**

## Availability is not readiness

A language model answers from its **context**: everything the application puts in front of it for one request, such as instructions, the user's message, and retrieved data. **Retrieval** is the part of the application that fetches that data from your services, databases, and search indexes.

Most retrieval monitoring counts calls. Did the CRM respond? Did search return results? Did the policy service return 200? That's dependency availability, and it's worth tracking. It answers a different question than the one your task is asking.

A search can return ten irrelevant documents. An API can return a stale copy of an order. A required field can be missing from an otherwise valid response. Each of those counts as a success on the call dashboard. And going the other way, an optional source can fail without hurting the answer at all.

Even a smarter ratio misleads. Say the refund workflow gets customer identity and order state but not the refund policy. Two of three sources, 67%. That reads like a mostly-working request. In practice the assistant has zero basis for authorizing a refund. Not 67% of a basis. Zero.

## Declare what the task needs before you fetch it

The fix is to write down what the task requires before retrieval runs, then measure against that list. I call each entry a **slot**: a named, typed piece of context the task expects, marked required or optional, with the **authority** (the system of record) that's allowed to fill it.

```text
identity.customer       required   authority=identity
order.current_state     required   authority=fulfillment
policy.refund_rule      required   authority=policy
support.related_cases   optional   authority=evidence
```

That list belongs to a **plan version**, so when you add a slot next quarter, you know which requests were measured against which list.

A slot is **hydrated**, meaning actually filled, only when a result meets its contract: the right customer, the expected schema, fresh enough, with a known source, from the authority the slot names. A response that merely arrived doesn't count.

**Hydration coverage** is the share of declared slots that were hydrated. To be clear about its status: this is a metric I'm proposing in my book on context engineering, not an industry standard. Treat it as something to evaluate on your own traffic, not a benchmark to quote.

Report it as two pairs, never one blended percentage:

```text
required_coverage = hydrated_required / required    # 2/3
optional_coverage = hydrated_optional / optional    # 1/1
```

Keep the numerator and denominator next to each other. "2/2 required, 0/3 optional" tells an operator something. "40%" tells them to go look.

Then a **policy gate**, a few lines of application code, reads those pairs and makes the call. A missing required slot stops the request. A missing optional slot lets it **degrade**: continue without that context and say so. Full coverage proceeds.

![A versioned plan declares typed slots; each fetched result either meets its contract or records a typed outcome; required and optional coverage feed a policy gate that stops, degrades, or proceeds.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.04-hydration-coverage-and-retrieval-success/diagram-1.png)

*Notice that the gate reads coverage of the declared slots, not the count of calls that returned.*

## Keep the reason a slot is empty

A missing slot isn't one condition. Record why, for every slot:

- `satisfied`: a valid result met the contract.
- `empty`: a valid query established that no matching data exists.
- `not_found`: an expected record was absent.
- `denied`: the current user or service wasn't allowed to read it.
- `stale`: the result was older than the slot allows.
- `timeout` or `error`: the dependency didn't produce a usable result.
- `invalid`: the result failed schema or semantic validation.
- `excluded`: a usable result was dropped to fit the context budget (the cap on how much you send the model) or lost a ranking decision.

Whether `empty` satisfies a slot depends on the slot. "No prior support tickets" is a complete answer. "No current refund policy" is a blocking integrity problem. And a `denied` policy slot isn't a retrieval-quality bug, but the task still can't use it. Your dashboards should keep those apart.

## Compute it from what reached the model

Coverage should come from the **assembly manifest**: a record, built alongside the model's input, of each planned slot, what each source returned, and what was included or dropped. If you count successful network calls instead, you're back to the 100% dashboard.

The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.04-hydration-coverage-and-retrieval-success) uses only the standard library. It builds the refund plan from the opening, where every call returns but the policy slot is `invalid`, and checks the gate:

```python
def coverage(slots: list[Slot], required: bool) -> tuple[int, int]:
    # (hydrated, expected): keep both numbers, not a percentage
    selected = [s for s in slots if s.required is required]
    return sum(s.hydrated for s in selected), len(selected)


def decide(slots: list[Slot]) -> str:
    # Policy decides. A missing required slot stops the request.
    req_hit, req_total = coverage(slots, required=True)
    if req_hit < req_total:
        return "stop"
    opt_hit, opt_total = coverage(slots, required=False)
    return "degrade" if opt_hit < opt_total else "proceed"
```

On that plan, call success is 4/4, required coverage is 2/3, and the decision is `stop`. The tests inject the other failures: a denied optional source degrades, a timed-out policy stops, an empty-but-valid history still counts, and stale or budget-excluded policy results stay unhydrated.

In production, I'd trace the plan version, each slot outcome, source latency, validation failures, budget exclusions, and the final proceed, degrade, or stop decision. Aggregate by task type and source. A healthy overall average can hide one safety-critical workflow that's missing its policy slot every time.

Alert on consequences. A drop in optional coverage may mean worse answers. A single request that proceeds with an unsatisfied required slot is an incident.

## Tell the model only what it can use

The model doesn't need your infrastructure diagnostics. It needs to know what it can and can't rely on. If optional support history failed, the context can say "related cases are unavailable; don't make claims about past tickets." If current order state is missing, the **host**, meaning the application code that calls the model and decides what runs, can ask the user to retry instead of inviting the model to guess the status.

Don't ask the model whether it wants to proceed when policy already says a required slot is missing. Give it discretion only inside a choice the application permits, like answering a general question about refund rules while withholding a decision about this customer's refund.

## What coverage doesn't tell you

Hydration coverage answers one narrow question: did retrieval supply the context this task declared? A search slot can be hydrated and still miss the document that matters, so pair coverage with retrieval relevance and recall estimates. A relevant slot the model misreads is a generation failure, not a retrieval one. Neither tells you the final action was safe.

The denominators also move. When the plan version changes, old dashboards are comparing different lists. Label the change, or split the chart at the version boundary.

Its value is diagnostic. It separates "the context was missing" from every failure that happens after, and it makes silent incompleteness loud.

## Guidelines

1. **Declare slots before retrieval.** Each plan version lists its required and optional slots and the authority allowed to fill each one.
2. **Count a slot only when its contract passes.** Test that a 200 response with a missing or invalid field leaves the slot unhydrated.
3. **Record a typed outcome for every slot.** Keep `empty`, `denied`, `stale`, `timeout`, `invalid`, and `excluded` distinct in logs and dashboards.
4. **Report coverage as pairs, split by required and optional.** Show `2/3 required, 1/1 optional`, never a single blended percentage.
5. **Stop on a missing required slot in code.** Assert that no request proceeds with required coverage below its denominator.
6. **Tell the model what's missing, not why the network failed.** Test that a degraded request carries a note that prohibits claims from the missing source.
7. **Version the plan with the metric.** Don't compare coverage across plan versions without labeling the change.

A green retrieval dashboard says your services answered. Coverage says whether the task got what it asked for, and those are different questions. Next in the [series](https://substack.com/@soypetetech), I'll take the inventory outside your own systems, to Wikipedia and the open web, where a search result's rank tells you even less about whether you can trust it.
