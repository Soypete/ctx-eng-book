---
title: Concatenation Is Not a Pipeline
subtitle: Make retrieval decisions explicit, then emit both bounded context and a record of how it was built.
module: ch07.02-context-assembly-pipelines
mood: happy
scheduled: 2027-01-06
---

The refund policy was in the index. It just lost to six old support tickets.

Here's the invented setup. A customer asks for a refund. The context builder searches past tickets, fetches the refund policy, appends both above the question, and cuts the result to fit the **token budget**, the space set aside for retrieved material in the model's input. The tickets came first. The cut dropped the policy.

Nobody wrote “tickets matter more than policy.” Result order and string length made that decision. Very efficient. No meeting required.

In *Your Accuracy Score Speaks One Language*, the last post in my [context engineering series](https://substack.com/@soypetetech), I asked whether we could trust the amount we pulled out of a multilingual refund ticket. Say we got it exactly right. How much good does that do us if the model never gets the refund policy?

I want to be able to ask the application, “Did you send the policy?” and get a better answer than “We fetched it.”

A **context assembly pipeline** is the code that decides what goes into the model's input. It starts with a **retrieval plan** that says which sources the task needs and under what conditions. It produces two things I can inspect separately. The **context** is the material the model gets within its budget. The **manifest** is the record of how the application built it, including what got left out.

## Plan before you retrieve

Start with the task. A refund action requires current policy, order eligibility, and authorization. Prior support cases are optional evidence. The example below isolates the policy and ticket lookups.

The application writes the plan from its policy and validated task fields. Here's what I put in each entry.

- Source and operation, user identity, tenant (the customer organization or workspace), and purpose.
- Required, conditional, or optional status.
- Timeout, freshness limit, and maximum records and tokens.
- Authority, conflict rules, and what happens on failure.

Here's the part of the plan that makes the policy mandatory. `{"source": "refund_policy", "required": true, "on_failure": "stop"}`.

A model may suggest extra sources. The application enforces permissions, required lookups and one deadline across all reads and retries.

## Keep absence and failure distinct

Every source returns a **typed outcome**, a labeled result such as `ok`, `empty`, `denied`, `stale`, `timeout`, `invalid`, or `error`. Empty support history is information. A failed support query isn't.

If the required policy times out, return `stop` and no context. Wait for recovery or ask for clarification. If only optional history fails, return `degrade` and tell the model that history was unavailable. If the search simply found no tickets, `proceed`. We know the answer to that lookup.

Freshness needs evidence too. Normalize timestamps and source versions, retain effective and retrieval times, and make the timestamp used by the freshness rule explicit. A `current` label alone cannot explain why a policy qualified. The task determines what “fresh enough” means.

The pipeline now knows which sources answered. It still has to decide how much space each gets.

![Task and identity scope feed a retrieval plan; typed outcomes pass through role budgets into bounded context, while outcomes, budgets, and context feed a manifest.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.02-context-assembly-pipelines/diagram-1.png)

*Notice that the manifest receives outcomes and budget decisions, so it can explain missing and excluded material as well as included text.*

## How much room did you save for policy?

I reserve space for the user's question, tool definitions and the answer. Within the retrieval budget, I protect room for required policy and cap the space available to optional tickets. That way the ticket search can come back first all it wants.

You might already limit each search to its **top-k**, the k highest-scoring results. Try making those tickets longer. Same count. Same scores. There goes your refund policy again.

The order of operations matters here. Enforce permissions before fetching candidates. Check where each record came from and whether it's current. Remove duplicates and decide which source governs when records disagree. Only then do I let the **ranker**, the code that orders results by relevance, sort the eligible tickets within their share of the budget. Record its inputs, version, cutoff and rule for ties.

The [companion Python program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.02-context-assembly-pipelines) demonstrates this with invented data and no model. Its budgeting loop runs once per source. `res` is the source outcome, `spec` is its plan entry and `entry` is its manifest row. `spent` counts this source's usage, `used` counts total usage, and `limit` is the total retrieval budget. `rec` is a candidate record and `i` its position in the returned list. `parts` holds accepted context blocks. `serialize` labels a record and `tokens` estimates its size.

```python
for i, rec in sorted(enumerate(res.records), key=lambda p: -p[1].score):
    block = serialize(res.name, rec)  # labeled, delimited data
    cost = tokens(block)
    # A source can only spend its own reservation, never the policy's.
    if spent + cost > spec.token_budget or used + cost > limit:
        entry["excluded"].append({"index": i, "reason": "budget", "score": round(rec.score, 3)})
        continue
    parts.append(block)
    spent += cost
    used += cost
    entry["included"] += 1
```

Follow a ticket through that loop. Even the best match has to fit both limits. If it doesn't, the manifest gets a reason and the loop tries the next ticket. In the tests, the same search that crowded out the policy under concatenation now leaves the policy intact.

Now make the *policy* too long. See that `continue`? It skips any oversized record, even one from a required source. The example decides whether to stop before this loop. In production I'd check that the required passage actually survived before sending anything. Retrieve a smaller, meaningful passage if you can. If the rule still won't fit, stop.

The program counts words as a stand-in for tokens and leaves authentication, deadlines and retries to the application. The tests do cover required timeouts, denials and stale policy. Each produces a stop with empty context.

## Serialize retrieved text as data

Before appending a block, the serializer wraps it in delimiters and labels its source, authority, and freshness. This makes a historical ticket distinguishable from current policy.

Those labels do not enforce security. **Prompt injection** is retrieved text trying to act as an instruction. The application must prevent it from changing tool permissions or system policy. The example's test proves that an embedded instruction remains inside labeled data. It does not prove the model will ignore it.

I keep raw ranking scores in the manifest. A relevance score isn't a probability that a record is true. Give the model defensible categorical labels instead. Use an allowlist—an explicit list of permitted fields—for serialization. Never ask the model to enforce a record's access list. By then, disclosure has already happened.

## Keep the receipt

Model-facing context should communicate meaningful gaps without raw infrastructure errors. The machine-facing manifest records the assembly decision and its evidence. Here's what I want to see when I investigate that refund.

| Record | What it explains |
|---|---|
| Source status and inclusion or exclusion reason | What was missing, selected, or cut |
| Full source identifiers, record IDs, and source versions | Which evidence the decision concerned |
| Timestamps and freshness status | Why evidence qualified for this task |
| Assembly-policy version, ranking and transformation details | Which rules produced the selection |
| Token allocations and final context hash | What fit and whether rebuilt context matches |

That `index` in the loop only tells me where a ticket sat in this particular list. If I'm going to find it again, I need the ticket's ID and version for exclusions too.

A hash detects changes. Replay also needs the original candidates and selection rules.

A trace of the calls can tell me the policy lookup succeeded. Add the manifest to that trace and I can tell whether the policy made it past the budget check. Redact secrets and avoid logging unrestricted sensitive payloads. The teaching example records only a subset of this production evidence.

Use fixed inputs to test selection and ordering without a model. Then vary the reservations and measure answer quality, calls, evidence read and latency.

## Guidelines

1. **Write the plan before querying.** Test that optional suggestions cannot widen scope or demote required sources.
2. **Preserve typed outcomes.** Assert that an optional timeout and an empty result produce different decisions.
3. **Budget required context explicitly.** Test oversized optional results and required records against the total limit.
4. **Record traceable exclusions.** Retain record IDs, source versions, and reasons beyond result-list positions.
5. **Allowlist model-facing fields.** Test that authority labels survive while access lists and raw scores do not.
6. **Test decisions before evaluating answers.** Inject required failures, verify `stop`, and evaluate budget choices separately for answer quality.

The first thing I'd check on that refund is the policy's entry in the manifest. If the lookup succeeded and the budget cut the rule, I can fix the assembly code and reproduce the fix without ever calling a model.

Next in the [series](https://substack.com/@soypetetech), *Fast Is Not Fresh* asks what to do when the lookup succeeds, the record fits, and the customer has already upgraded while the cache still says `Basic`.
