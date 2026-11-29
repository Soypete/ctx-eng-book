---
title: Your Most Popular Tool Might Be Your Worst Interface
module: ch05.04-tool-usage-pattern-detection
scheduled: 2026-12-02
mood: confused
---

Your customer-search tool is getting more calls than anything else. The dashboard looks like adoption. The actual runs show the assistant searching for the same customer again and again.

That is an invented example, not a production statistic. It illustrates a problem I have with tool-count dashboards: activity can look productive even when the system is stuck. Before making the popular sequence easier to repeat, I want to know whether it helped the task finish correctly.

The previous post in my [context engineering series](https://substack.com/@soypetetech) separated a committed transfer from a failed notification. This post asks what the resulting execution history can teach us about the interface. **A repeated sequence is evidence for a design investigation, not an instruction for future runs.**

## Count the run, not just the tool

A **tool** is an operation exposed by an application, such as searching customers. An **agent** is a model that proposes such operations in a loop. A **trace** records the steps of one execution: what was proposed, which checks passed, what executed, what came back, and how the task ended.

A tool count throws away most of that story. Three searches might be useful exploration across separate sources. They might also be the same ambiguous lookup repeated with slightly different spelling. Both produce three attractive bars on a dashboard.

The unit I care about is the **trajectory**: the ordered sequence of states, decisions, and results in one task attempt. It connects a tool call to the observation before it and the outcome after it.

For customer resolution, that might read: search, ambiguous result, search, ambiguous result, user clarification, resolved identity. Another run might read: search, unique result, completed. Compare those before deciding that more searching is a desirable behavior.

A proposal is a requested operation; validation checks its arguments; authorization checks permission; execution actually invokes it. Keep those events distinguishable. A rejected call should not look like a successful lookup. A retry should retain its relationship to the original operation. Otherwise, the dashboard can celebrate a policy boundary for being attacked repeatedly.

## Give the comparison a denominator

A **task slice** groups comparable runs, such as customer resolution under one tool-contract version. The **contract version** identifies the interface and behavior the caller was given. Those labels matter because changing traffic or changing the interface can change call counts without improving anything.

I would compare successful and unsuccessful runs within the same slice, then inspect examples from each group. Count runs with adjacent repeated searches, not just the total searches. Report the number of eligible runs alongside the count. If a run is still active or its outcome is missing, keep it out of a completed-task comparison and report that exclusion.

A smaller repeated-call rate could mean the interface improved. It could also mean the system gave up sooner, or chose the wrong customer confidently. Pair the measure with correct identity selection, task completion, attempts, latency, cost, and downstream effects. The question is whether the task improved under the same acceptance conditions.

This is an engineering hypothesis, not a causal claim. The trace shows that events occurred together. It does not tell us why the user acted, nor prove that changing the interface will produce a better result.

![Scoped traces become sequence measures and a hypothesis; evaluation gates any versioned interface change.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch05.04-tool-usage-pattern-detection/diagram-1.png)

*Notice the evaluation step between a recurring pattern and a shipped change.*

## A small query that keeps the run intact

The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch05.04-tool-usage-pattern-detection) uses SQLite, a local database, and invented trace events. It needs no model, external service, or third-party package. The SQL query below makes the comparison executable.

The fixture has separate runs and events. Events have an ordered sequence number within each run. Runs carry task, contract version, and terminal outcome. The query first finds neighboring tools inside each run, then summarizes repeated search behavior by run before grouping outcomes:

```sql
WITH ordered AS (
  SELECT run_id, tool,
         LAG(tool) OVER (PARTITION BY run_id ORDER BY seq) AS previous
  FROM events
), per_run AS (
  SELECT run_id, MAX(tool = 'search_customer'
    AND previous = 'search_customer') AS repeated
  FROM ordered GROUP BY run_id
)
SELECT r.task, r.contract_version, r.outcome,
       COUNT(*) AS runs, SUM(COALESCE(p.repeated, 0)) AS repeated_runs
FROM runs r LEFT JOIN per_run p ON p.run_id = r.id
WHERE r.outcome IN ('completed', 'failed')
GROUP BY r.task, r.contract_version, r.outcome;
```

The example checks that searches on opposite sides of a run boundary are never joined into a pattern. It also checks that versions stay separate and completed runs without tool events remain in the denominator. These are data-shaping properties. The fixture does not demonstrate that any real interface change improves performance.

The toy event table represents executed calls only. A production trace also needs validation and authorization outcomes, state transitions, source references, timestamps, and protected argument references. Do not infer those missing stages from the fact that an execution row exists.

## Change the contract, then test the hypothesis

Suppose inspected traces show that ambiguous customer results contain unstructured text and no stable candidate identifiers. A bounded change would return typed candidates and add a clarification state. The model can ask the user to choose among permitted candidates instead of searching until it feels confident.

Evaluate the change against the old contract on comparable tasks, including ambiguous names and cases with no authorized match. Check whether candidate coverage improved, false identity selections increased, or downstream actions changed. A cheaper run that acts on the wrong customer is not a win.

Version the tool and workflow so later traces identify which behavior ran. Define a rollback condition before rollout. Retain enough protected lineage to inspect failures, without copying names, credentials, or complete tool payloads into unrestricted analytics tables.

There is a useful representation analogy in [Ritter and colleagues' TwiCal work](https://homes.cs.washington.edu/~mausam/papers/kdd12.pdf): extracting events with entities, dates, and categories makes a noisy stream analyzable. TwiCal studied Twitter events, not agent-tool optimization. I am borrowing the idea of structured events, not claiming that its results validate this workflow-design method.

## Guidelines

1. **Keep events attached to ordered runs.** Test that sequence analysis cannot join the last call of one run to the first call of another.
2. **Separate proposals, denials, executions, and retries.** Verify that each dashboard measure names the stage it counts.
3. **Compare within task and contract versions.** Report eligible runs and excluded incomplete outcomes with every rate.
4. **Inspect successful and failed trajectories.** Check identity correctness and downstream effects before calling a lower call count an improvement.
5. **Turn patterns into bounded hypotheses.** Evaluate a candidate interface change before making it the default workflow.
6. **Version and monitor the change.** Define a rollback condition and keep sensitive payloads out of general analytics.

A trace can point to a contract that needs work. It cannot grant authority or tell you what the user must have meant. Next in the [series](https://substack.com/@soypetetech), I'll follow these records into the system we casually call “memory,” where the first debugging step is naming which state actually persisted.
