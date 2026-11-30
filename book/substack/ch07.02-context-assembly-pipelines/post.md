---
title: Concatenation Is Not a Pipeline
subtitle: Make retrieval decisions explicit, then emit both bounded context and a record of how it was built.
module: ch07.02-context-assembly-pipelines
mood: happy
scheduled: 2026-12-14
---

The refund policy was in the index. It just lost to six old support tickets.

Here's the invented setup. A customer asks for a refund. The context builder searches past tickets, fetches the refund policy, appends both above the question, and cuts the result to fit the **token budget**, the space set aside for retrieved material in the model's input. The tickets came first. The cut dropped the policy.

Nobody wrote “tickets matter more than policy.” Result order and string length made that decision. Very efficient. No meeting required.

I want that decision in code, where I can inspect it. **A context assembly pipeline turns a task into an explicit retrieval plan—a specification of which sources to request and under what constraints—and emits both bounded context and a manifest, the record of how that context was built.**

This is part of my [context engineering series](https://substack.com/@soypetetech). A source contract says what information may support and what its failure means. The pipeline puts those contracts to work.

## Plan before you retrieve

Concatenation hides more than budget decisions. Catch a timeout and return an empty list, and a failed lookup looks exactly like a lookup that found nothing. Append a document containing instructions aimed at the model, and you've also made a trust decision.

When the answer is wrong, you need to distinguish “never queried,” “no match,” “excluded,” and “shown to the model but used incorrectly.” Those are different bugs. A string join leaves lousy evidence.

Start with the task. A refund action requires current policy, order eligibility, and authorization. Prior support cases are optional evidence. The small example below isolates policy retrieval and optional ticket sources; it does not implement the whole refund action.

The application writes the plan from its policy and validated task fields. Each entry specifies:

- Source and operation, user identity, tenant (the customer organization or workspace), and purpose.
- Required, conditional, or optional status.
- Timeout, freshness limit, and maximum records and tokens.
- Authority, conflict rules, and what happens on failure.

For the policy source, the decision-bearing part is as concrete as `{"source": "refund_policy", "required": true, "on_failure": "stop"}`. That's a partial plan entry, not the entire source contract.

A model may suggest optional sources. It cannot widen its own access or demote required policy. Concurrent requests and retries around idempotent reads—reads safe to repeat—must also fit a deadline for the whole assembly. Independent timeouts cannot multiply into an unbounded wait.

## Keep absence and failure distinct

Every source returns a **typed outcome**: a labeled result such as `ok`, `empty`, `denied`, `stale`, `timeout`, `invalid`, or `error`. Empty support history is information. A failed support query isn't.

An unavailable required source means `stop`. An unavailable optional source means `degrade`: proceed with the gap made explicit. Otherwise, proceed. On `stop`, the caller gets the decision and no assembled context; the application must wait for recovery or seek clarification instead of asking the model to fill the hole.

Freshness needs evidence too. Normalize timestamps and source versions, retain effective and retrieval times, and make the timestamp used by the freshness rule explicit. A `current` label alone cannot explain why a policy qualified. The task determines what “fresh enough” means.

With outcomes classified, the pipeline can allocate space and record its decisions:

![Task and identity scope feed a retrieval plan; typed outcomes pass through role budgets into bounded context, while outcomes, budgets, and context feed a manifest.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.02-context-assembly-pipelines/diagram-1.png)

*Notice that the manifest receives outcomes and budget decisions, so it can explain missing and excluded material as well as included text.*

## Budget by role

Successful retrieval gives you candidates, not a prompt. Fixed **top-k** retrieval takes the highest-scoring k results from each source. That limits record counts; it doesn't reserve space for required policy.

Authorize before retrieval exposes records, then validate provenance—the record's origin and history—and freshness, resolve duplicates and authority conflicts, and rank eligible candidates for the task. The ranker orders those candidates by relevance; record its inputs, version, cutoff, and tie policy.

Reserve space by role and criticality, including room for policy, user input, tool definitions, and output. Rank within reservations. Cut at meaningful boundaries or retrieve smaller passages, and record exclusions.

The [companion Python program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.02-context-assembly-pipelines) demonstrates this with invented data and no model. Its budgeting loop runs once per source. `res` is the source outcome; `spec` is its plan entry; `entry` is its manifest row. `spent` counts this source's usage, `used` counts total usage, and `limit` is the total retrieval budget. `rec` is a candidate record and `i` its position in the returned list. `parts` holds accepted context blocks; `serialize` labels a record and `tokens` estimates its size.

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

The tests show tickets crowding out policy under concatenation, then policy surviving under the example's reservations. They also show required timeouts, denials, and stale policy stopping assembly. These reservations still need to fit the total budget; this loop does not guarantee that every required record fits under arbitrary settings.

The example approximates tokens as words and omits authentication, real deadlines, and retries. Its excluded-record index identifies a position in this result list, not a stable source ID. Keep that teaching shortcut out of a production audit contract.

## Serialize retrieved text as data

Before appending a block, the serializer wraps it in delimiters and labels its source, authority, and freshness. This makes a historical ticket distinguishable from current policy.

Those labels do not enforce security. **Prompt injection** is retrieved text trying to act as an instruction. The application must prevent it from changing tool permissions or system policy. The example's test proves that an embedded instruction remains inside labeled data; it does not prove the model will ignore it.

I keep raw ranking scores in the manifest. A relevance score isn't a probability that a record is true; this is a boundary rule, not a measured claim about answer quality. Give the model defensible categorical labels instead. Use an allowlist—an explicit list of permitted fields—for serialization. Never ask the model to enforce a record's access list: by then, disclosure has already happened.

The boundary also holds for an **agent**, a model that requests tools while working through a task. When it asks for another observation, the application still enforces bounded, task-specific access and adds that observation's lineage to the manifest.

## Keep the receipt

Model-facing context should communicate meaningful gaps without raw infrastructure errors. The machine-facing manifest records the assembly decision and its evidence. I want these details available:

| Record | What it explains |
|---|---|
| Source status and inclusion or exclusion reason | What was missing, selected, or cut |
| Full source identifiers, record IDs, and source versions | Which evidence the decision concerned |
| Timestamps and freshness status | Why evidence qualified for this task |
| Assembly-policy version, ranking and transformation details | Which rules produced the selection |
| Token allocations and final context hash | What fit and whether rebuilt context matches |

The assembly-policy version identifies the selection rules; the source version identifies the document or data. Don't conflate them. A context hash can detect changed output, but rebuilding it also requires the candidate snapshot and policy.

A trace records execution. The manifest makes selection inspectable: exclusions, reasons, versions, and the final context belong beside query parameters, latency, and result counts. Redact secrets and avoid logging unrestricted sensitive payloads. The teaching example records only a subset of this production evidence.

Test assembly independently of the model using fixed tasks and source results. Assert selection, ordering, budgets, and decisions; inject failures and check the manifest. Then evaluate answer quality alongside calls, evidence read, and latency. Passing assembly tests proves the rules ran, not that the chosen reservations produce good answers.

## Guidelines

1. **Write the plan before querying.** Test that optional suggestions cannot widen scope or demote required sources.
2. **Preserve typed outcomes.** Assert that an optional timeout and an empty result produce different decisions.
3. **Budget required context explicitly.** Test oversized optional results and required records against the total limit.
4. **Record traceable exclusions.** Retain record IDs, source versions, and reasons beyond result-list positions.
5. **Allowlist model-facing fields.** Test that authority labels survive while access lists and raw scores do not.
6. **Test decisions before evaluating answers.** Inject required failures, verify `stop`, and evaluate budget choices separately for answer quality.

I want a retrieval plan I can inspect, context that fits, and a receipt that explains what survived. That's how assembly decisions become debuggable instead of disappearing into a string. Next in the [series](https://substack.com/@soypetetech): how freshness, consistency, and partial failure change the decision to proceed.
