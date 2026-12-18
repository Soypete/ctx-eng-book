---
title: Every Call Succeeded. The Context Didn't.
subtitle: Count the context that passes the task's contract before you let the request proceed.
module: ch07.04-hydration-coverage-and-retrieval-success
mood: confused
scheduled: 2027-01-11
---

Every retrieval call succeeded. The policy service even returned well-formed JSON. It just didn't contain a current refund rule, so the refund assistant has zero basis for authorizing a refund. Green dashboard. Wrong question.

In *Fast Is Not Fresh*, the last post in my [context engineering series](https://substack.com/@soypetetech), we made billing time out while a profile cache happily supplied the wrong plan. We knew which lookup to investigate. Try finding the failed call in this refund example. I'll wait.

**Retrieval** is how the application fetches data for a request. **Context** is what it actually puts in front of the model, including the user's message, instructions and the data it selected. Between those steps, somebody has to check whether that JSON contains a rule we can apply.

I want to measure that gap. If I can tell you every dependency answered but I can't tell you whether we're allowed to decide the refund, my dashboard is missing the part I need.

## Declare the task before counting results

I start with a **slot**, a named, typed piece of context the task expects. Each slot is required or optional and names its **authority**, the source allowed to supply that kind of information.

| Slot | Requirement | Authority |
|---|---|---|
| `identity.customer` | Required | Identity |
| `order.current_state` | Required | Fulfillment |
| `policy.refund_rule` | Required | Policy |
| `support.related_cases` | Optional | Evidence |

This is the task's requirements plan. A **plan version** identifies which list of requirements a request was measured against. Declare that list before retrieval. Otherwise, whatever happened to come back can quietly become your definition of success.

Each slot has a **contract**, the conditions a result has to meet to be useful. I count the slot as **hydrated** when the result meets those conditions and survives assembly into the model's input.

Here's how I'd check the refund rule. First, is the result in scope for this customer? Can I tell where it came from (its **provenance**), and does that source have authority to supply policy? A ticket mentioning refunds can have impeccable provenance. It's still a ticket.

Next, check the **schema**, the expected fields and types. Check freshness against the allowed age or version lag for this task. Finally, can I identify a current rule in the response that actually serves the purpose of this slot? That's the meaning check, or **semantic validation**. It's where our perfectly readable policy response fails.

I call the comparison between declared slots and usable results **hydration coverage**. This is a proposed engineering metric in my book on context engineering, not an established industry standard. Its useful unit is a request with declared requirements. The worked example here is a fixed refund workflow; it doesn't establish how to derive requirements when a model chooses its own retrieval steps.

## Keep required and optional separate

For this refund, identity and current order state are usable. The rule is missing. Related cases came through just fine. I'd put **`2/3 required, 1/1 optional`** on the dashboard. Each pair tells me how many slots made it through out of how many I asked for.

Consider a different request with `2/2 required, 0/3 optional`. Roll those up and you get `40%`. Sounds awful. Every required slot is there. I'd much rather have that conversation than explain how we approved a refund based on a very impressive collection of support tickets.

Then a **policy gate**, application code that decides whether execution is permitted, reads those results. A missing required slot stops the request. A missing optional slot lets it **degrade** and continue within the permitted task while acknowledging the missing context. Complete coverage permits it to proceed.

![Declared slots are fetched and checked against their contracts; required and optional coverage feed a policy gate that stops, degrades, or proceeds.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.04-hydration-coverage-and-retrieval-success/diagram-1.png)

*Notice that the gate reads coverage of declared slots, not the count of calls that returned.*

## Preserve why a slot is empty

An unhydrated slot needs a typed outcome, meaning a named reason your code and dashboards can distinguish. Here's the vocabulary I use for the whole request.

| Outcome | What happened |
|---|---|
| `satisfied` | a valid result met the contract. |
| `empty` | a valid query established that no matching data exists. |
| `not_found` | an expected record was absent. |
| `denied` | the current user or service lacked access. |
| `stale` | the result exceeded the allowed age or version lag. |
| `timeout` or `error` | the dependency didn't produce a usable result. |
| `invalid` | schema or semantic validation failed. |
| `excluded` | a usable candidate lost a ranking decision or was dropped to fit the **context budget**, the cap on what you send the model. |

Whether `empty` hydrates a slot depends on the contract. “No prior tickets” can be a complete answer. “No current policy record” is a blocking integrity problem. Don't turn every blank response into a claim that no data exists. `empty` means a valid query established absence.

## Count from the assembly record

An **assembly manifest** is the per-request record of planned slots, their outcomes, and final inclusion decisions. Compute coverage from that record, alongside the input being assembled for the model. Keep access denials separate from search quality failures.

Here's the part of the refund manifest I'd want in front of me during debugging.

| Planned slot | Requirement | Final outcome | Included? |
|---|---|---|---|
| `identity.customer` | Required | `satisfied` | Yes |
| `order.current_state` | Required | `satisfied` | Yes |
| `policy.refund_rule` | Required | `invalid` | No |
| `support.related_cases` | Optional | `satisfied` | Yes |

Keep the plan version with those rows. Now change the failure. Say we found the right policy but cut it for space. Same coverage, same stop, different fix. With `excluded` in that row I'd look at the budget. With `invalid` I'd look at what the policy service returned.

The [full runnable Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.04-hydration-coverage-and-retrieval-success) represents each slot with its name, required flag, typed outcome, and whether a valid empty result is acceptable. Its `hydrated` property counts `satisfied`, or `empty` when the contract permits it. Watch where the gate returns.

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

Run the refund example and `decide` returns `stop` before it even asks about optional slots. The program can still report both pairs. That early return is a decision about permission. All the lookup outcomes are already there.

The code takes `invalid` as input. Your application still has to perform the checks that put it there. I'd test that handoff by returning a well-formed response with no current rule and checking both the manifest row and the decision. Then supply the rule and deny access to optional history. Now I expect `degrade`.

## Make the measurement actionable

Trace plan version, slot outcomes, source latency, retrieval count, validation failures, budget exclusions, and the gate's decision. Inspect coverage by task class and source. An overall average can hide a workflow consistently missing its policy slot. When the plan changes, label the version boundary so dashboards don't silently compare different denominators.

Alert on consequences. A request proceeding without required authorization context is an integrity incident.

For degraded requests, tell the model what it can use. If optional support history is unavailable, prohibit claims based on that history. If required order state is missing, the application can ask the user to retry. Don't ask the model to override the gate. A general explanation may remain permitted while a personalized refund determination is withheld.

Coverage still doesn't prove answer quality. A search slot can pass its contract while missing the document needed to answer. Measure how many returned documents were relevant and how many relevant documents the search found. Then check whether the model used relevant context correctly and whether the task succeeded. Coverage diagnoses missing context. It doesn't certify the final action.

## Guidelines

1. **Declare required and optional slots before retrieval.** Record each slot's authority and the plan version.
2. **Validate the whole contract before counting a slot.** Reject results that fail scope, schema, freshness, provenance, authority, or semantic-role checks.
3. **Preserve a typed outcome for every slot.** Distinguish valid absence, access denial, stale data, validation failures, and exclusions.
4. **Compute required and optional pairs from the assembly manifest.** Use final inclusion decisions and retain each denominator.
5. **Enforce the gate in application code.** Test that missing required policy stops execution and missing optional history restricts claims.
6. **Label plan-version changes in dashboards.** Keep incompatible requirement lists from silently sharing a comparison.

If that refund goes through, I want to know whether the application counted a bad rule, cut a good one or ignored its own stop decision. The manifest lets me ask those questions while the network dashboard stays green.

Next in the [series](https://substack.com/@soypetetech), *An Extracted Fact Is Only a Proposal* follows a record upstream. How did “may acquire” become a completed acquisition before we ever ran a query?
