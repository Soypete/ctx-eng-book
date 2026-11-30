---
title: Every Call Succeeded. The Context Didn't.
subtitle: Count the context that passes the task's contract before you let the request proceed.
module: ch07.04-hydration-coverage-and-retrieval-success
mood: confused
scheduled: 2026-12-18
---

Every retrieval call succeeded. The policy service even returned well-formed JSON. It just didn't contain a current refund rule, so the refund assistant has zero basis for authorizing a refund. Green dashboard. Wrong question.

A language model's **context** is everything your application puts in front of it for a request: instructions, the user's message, and retrieved data. **Retrieval** fetches that data from services, databases, and search indexes. Counting successful calls tells you whether those dependencies answered. It doesn't tell you whether the task is ready.

This is part of my [context engineering series](https://substack.com/@soypetetech). Last time I argued that the application, not the model, decides whether stale or conflicting evidence is usable. This post asks the next question: did the request get all the usable context it needed?

That's the distinction I want in my monitoring. A search can return irrelevant documents. An API can return stale order state. A required field can be absent from an otherwise valid response. Meanwhile, an optional source can fail without preventing a useful answer.

Even counting sources is misleading. The refund workflow can retrieve CRM data and support history but miss the current refund policy. Two of three sources succeeded, and the assistant still can't authorize anything. You cannot average your way into permission.

## Declare the task before counting results

I start with a **slot**: a named, typed piece of context the task expects. Each slot is required or optional and names its **authority**, the source allowed to supply that kind of information.

| Slot | Requirement | Authority |
|---|---|---|
| `identity.customer` | Required | Identity |
| `order.current_state` | Required | Fulfillment |
| `policy.refund_rule` | Required | Policy |
| `support.related_cases` | Optional | Evidence |

This is the task's requirements plan. A **plan version** identifies which list of requirements a request was measured against. Declare that list before retrieval; otherwise, whatever happened to come back can quietly become your definition of success.

A slot is **hydrated** only when its result passes a **contract**: the conditions that make the result usable for this task. Check identity scope, schema, freshness, provenance, authority, and semantic role. In plain language: does this concern the right customer, have the expected shape, meet the allowed age or version lag, identify where it came from, come from an allowed source, and serve the role this slot requires?

For `policy.refund_rule`, a response can pass schema validation and still fail to supply a current refund rule. That is a semantic validation failure. Supporting evidence also doesn't become policy just because it mentions refunds. The slot names the role the data must fill.

Freshness belongs in that contract. A response arriving now doesn't establish that its contents are current; stale copies still fail the allowed age or version-lag constraint. Provenance means knowing where the result came from, while authority determines whether that source may fill this slot. Keep both checks visible.

I call the comparison between declared slots and usable results **hydration coverage**. This is a proposed engineering metric in my book on context engineering, not an established industry standard. Its useful unit is a request with declared requirements. The worked example here is a fixed refund workflow; it doesn't establish how to derive requirements when a model chooses its own retrieval steps.

## Keep required and optional separate

Report coverage as pairs: hydrated required slots over declared required slots, and hydrated optional slots over declared optional slots. Keep both numbers. The refund plan has `2/3 required` and `1/1 optional`. An unrelated optional success cannot fill the missing policy slot.

Then a **policy gate**, application code that decides whether execution is permitted, reads those results. A missing required slot stops the request. A missing optional slot lets it **degrade**: continue within the permitted task while acknowledging the missing context. Complete coverage permits it to proceed.

![Declared slots are fetched and checked against their contracts; required and optional coverage feed a policy gate that stops, degrades, or proceeds.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.04-hydration-coverage-and-retrieval-success/diagram-1.png)

*Notice that the gate reads coverage of declared slots, not the count of calls that returned.*

The application declares requirements, retrieves data, validates results, decides what fits into the model's input, and runs the gate before allowing the model to perform the task. Retrieval alone is too early to count success: a usable result can still be dropped during assembly.

## Preserve why a slot is empty

An unhydrated slot needs a typed outcome, meaning a named reason your code and dashboards can distinguish. Record outcomes for satisfied slots too:

- `satisfied`: a valid result met the contract.
- `empty`: a valid query established that no matching data exists.
- `not_found`: an expected record was absent.
- `denied`: the current user or service lacked access.
- `stale`: the result exceeded the allowed age or version lag.
- `timeout` or `error`: the dependency didn't produce a usable result.
- `invalid`: schema or semantic validation failed.
- `excluded`: a usable candidate lost a ranking decision or was dropped to fit the **context budget**, the cap on what you send the model.

Whether `empty` hydrates a slot depends on the contract. “No prior tickets” can be a complete answer. “No current policy record” is a blocking integrity problem. Don't turn every blank response into a claim that no data exists: `empty` means a valid query established absence.

Likewise, `denied` records an access restriction, not a relevance problem. The task still cannot use that context. Keep the reason distinct so the person investigating knows which problem they have.

## Count from the assembly record

An **assembly manifest** is the per-request record of planned slots, their outcomes, and final inclusion decisions. Compute coverage from that record, alongside the input being assembled for the model. Counting successful network calls would put us right back at the green dashboard.

Here is the refund plan's slot-level accounting:

| Planned slot | Requirement | Contract satisfied and included? |
|---|---|---|
| `identity.customer` | Required | Yes |
| `order.current_state` | Required | Yes |
| `policy.refund_rule` | Required | No |
| `support.related_cases` | Optional | Yes |

The record must also preserve each outcome and the plan version. If a result was usable but excluded during assembly, count that final exclusion. Retrieved context that never enters the input cannot satisfy the request's requirement.

The [full runnable Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.04-hydration-coverage-and-retrieval-success) represents each slot with its name, required flag, typed outcome, and whether a valid empty result is acceptable. Its `hydrated` property counts `satisfied`, or `empty` when the contract permits it. These are the coverage and gate functions:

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

This example consumes validation outcomes. It does **not** implement the source-specific checks that produce them. Your application must establish scope, schema, freshness, provenance, authority, and semantic validity before assigning `satisfied`. The short gate is useful; it isn't a substitute for that work.

Test behavior as well as arithmetic: deny optional support data and expect degradation; time out required policy and expect `stop`; return valid empty history and expect coverage; mark a result stale or excluded and expect it to remain unhydrated. These failures should change what the application permits, not just a chart.

## Make the measurement actionable

Trace plan version, slot outcomes, source latency, retrieval count, validation failures, budget exclusions, and the gate's decision. Inspect coverage by task class and source. An overall average can hide a workflow consistently missing its policy slot. When the plan changes, label the version boundary so dashboards don't silently compare different denominators.

Alert on consequences. A request proceeding without required authorization context is an integrity incident: the application's permitted behavior and actual behavior have diverged.

For degraded requests, tell the model what it can use. If optional support history is unavailable, prohibit claims based on that history. If required order state is missing, the application can ask the user to retry. Don't ask the model to override the gate. A general explanation may remain permitted while a personalized refund determination is withheld.

Coverage still doesn't prove answer quality. A search slot can pass its contract while missing the document needed to answer. Measure retrieval relevance and recall separately; then check whether the model used relevant context correctly and whether the task succeeded. Coverage diagnoses missing context. It doesn't certify the final action.

## Guidelines

1. **Declare required and optional slots before retrieval.** Record each slot's authority and the plan version.
2. **Validate the whole contract before counting a slot.** Reject results that fail scope, schema, freshness, provenance, authority, or semantic-role checks.
3. **Preserve a typed outcome for every slot.** Distinguish valid absence, access denial, stale data, validation failures, and exclusions.
4. **Compute required and optional pairs from the assembly manifest.** Use final inclusion decisions and retain each denominator.
5. **Enforce the gate in application code.** Test that missing required policy stops execution and missing optional history restricts claims.
6. **Label plan-version changes in dashboards.** Keep incompatible requirement lists from silently sharing a comparison.

I want a green dashboard to mean something I can act on. Call success says the dependencies answered; hydration coverage says whether the assembled context met the declared requirements. Keep that distinction all the way to the gate. Next in the [context engineering series](https://substack.com/@soypetetech), I'll go outside our own systems, to Wikipedia and the open web, where a search result is not the same thing as a source.
