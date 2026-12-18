---
title: Your Most Popular Tool Might Be Your Worst Interface
subtitle: Repeated tool calls are a reason to investigate the interface, not a reason to automate the sequence.
module: ch05.04-tool-usage-pattern-detection
mood: confused
scheduled: 2026-12-02
---

Your customer-search tool is getting more calls than anything else. The dashboard looks like adoption. The actual runs show the assistant searching for the same customer again and again.

That is an invented example, not a production statistic. It illustrates my problem with tool-count dashboards: activity can look productive even when the system is stuck. Before making the popular sequence easier to repeat, I want to know whether it helped the task finish correctly.

The previous post in my [context engineering series](https://substack.com/@soypetetech) separated a committed transfer from a failed notification. This post asks what the resulting execution history can teach us about the interface. **A repeated sequence is evidence for a design investigation, not an instruction for future runs.**

## Keep the task attached to the calls

A **tool** is an operation exposed by an application, such as searching customers. An **agent** is a model that proposes such operations in a loop. A **trace** records one task attempt, or run: what was proposed, which checks passed, what executed, what came back, and how the task ended.

The ordered states, decisions, and results form its **trajectory**. That is the unit I want to inspect. Search, ambiguous result, search, ambiguous result, user clarification, resolved identity tells me something a search counter cannot. So does search, unique result, completed. I need both before deciding whether more searching is useful.

A proposal requests an operation; validation checks its arguments; authorization checks permission; execution invokes it. Keep those stages distinguishable. A denied proposal is not a completed lookup. Otherwise, the dashboard can celebrate a policy boundary for being attacked repeatedly.

The trace also needs the resolved identity, permission scope, and source behind a result, including whether that source was authoritative and fresh enough for the task. Preserve sensitive arguments and results through protected references. I want to investigate a wrong customer selection without copying customer records or credentials into general analytics.

## Make comparable runs comparable

A **contract version** identifies the tool interface and behavior the caller received. A **task slice** groups comparable runs, such as customer resolution under the same contract version. Compare successful and failed trajectories within that slice, retaining workflow versions and failure classes too. Different traffic can make a tool look better without anything improving.

For repeated searches, count affected runs and report the eligible-run count beside them. That count is the denominator for the repeated-call rate. Include eligible runs with no tool calls. Keep active runs and runs with unknown outcomes outside the finished-run comparison, and report those exclusions.

I would fix an observation cutoff for each comparison and record when events occurred versus when they arrived in analytics. Late events or corrected outcomes should produce an explicitly revised comparison. Otherwise, the populations can change underneath the result.

Event identity matters here. I would require a stable event identifier and a unique sequence position within each run, remove duplicate deliveries before sequence analysis, and check for missing events. A genuine operation retry remains a distinct attempt. Receiving the same telemetry twice does not make it a retry.

This is still an engineering hypothesis. A trace shows events occurring together; it does not establish why the user acted or prove that changing the interface will improve the task.

![Protected traces become sequence measures and a design hypothesis, then trajectory comparison gates a versioned change.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch05.04-tool-usage-pattern-detection/diagram-1.png)

*Notice the evaluation step between a recurring pattern and a shipped change.*

## Start with a narrow query

The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch05.04-tool-usage-pattern-detection) is a runnable program using SQLite, a local database, and invented trace events. It needs no model, external service, or third-party package.

Its `runs` table holds task, contract version, and outcome. Its `events` table holds **executed calls only**, ordered by `seq` within `run_id`. In production, select executed-call events before the `LAG` operation below, which looks at the preceding row in each run. Including validation events between executions would change what “adjacent” means.

This excerpt comes verbatim from `example.py`. It marks whether each run contains adjacent customer searches, then groups eligible runs by task, version, and outcome:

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

The `LEFT JOIN` retains eligible runs without events; `COALESCE` gives those runs no repeated searches. The tests check run boundaries, version separation, that denominator behavior, and ordering by sequence rather than insertion order.

The measure is deliberately narrow. It flags `search_customer → search_customer`, even if the searches usefully explore different sources. It misses `search_customer → read_customer → search_customer`, even if that sequence loops unproductively. A flag tells me where to read the trajectory, not whether the behavior was wrong.

The full program separately prints an excluded-incomplete-run count. The excerpt alone does not. That companion query handles the fixture's explicit outcome strings; a production report must also count missing outcomes and apply the same task, version, and observation cutoff to exclusions. The fixture enforces unique run/sequence pairs, but it does not test duplicate delivery under different sequence positions or late arrivals. Those checks belong before this query.

Most importantly, `completed` is a terminal status, not proof that the correct customer was selected. This example tests how records are grouped. It contains no adjudicated identity labels and cannot demonstrate an interface improvement.

## Turn the flag into an experiment

Suppose inspected traces show that ambiguous customer results contain unstructured text and no stable candidate identifiers. My bounded hypothesis would be: returning candidates with explicit fields and stable identifiers, then adding a clarification state where the user can choose, will improve identity resolution.

That state needs an authorized choice, not merely a confident model. Include ambiguous names and cases with no authorized match in the evaluation. A sequence that repeatedly chooses a customer does not acquire permission through repetition.

For this experiment, I would have a reviewer establish the expected identity—or that no authorized match exists—from the permitted source records before comparing contracts. I would judge clarification by whether it resolves the ambiguity before an action, not simply whether the agent asked a question. A run marked complete after selecting the wrong customer fails that acceptance check.

Run the old and proposed contracts against the same task cases, keeping model and prompt settings fixed or reporting their changes. Inspect whole trajectories across repeated attempts. Check whether the correct customer appeared among the returned candidates, whether the system selected a wrong identity, and what downstream actions followed. Compare attempts, latency, and cost alongside those outcomes.

A lower repeated-call rate could mean better results. It could also mean the agent gave up sooner or confidently acted on the wrong customer. I would record eligible and excluded runs, repeated searches, clarifications, and correctly resolved cases together. Until those correctness checks exist, the dashboard has no basis for declaring a win.

Define the rollback condition before rollout. For this customer-resolution change, mine would be a regression in wrong-customer actions against the matched baseline, even if calls and cost fall. Version the tool contract and workflow, then monitor new traces against that condition. Keep protected source references available for investigating failures.

## Guidelines

1. **Attach events to ordered runs.** Check event identity, sequence uniqueness, and duplicate delivery before measuring adjacent calls.
2. **Name the stage you count.** Select executed calls before this query; retain proposals, validation, authorization, and retries for investigation.
3. **Publish the comparison population.** Report eligible and excluded runs by task and version, with an observation cutoff and explicit revisions for late data.
4. **Read flagged and unflagged trajectories.** Check useful successive searches and loops this measure misses before proposing a change.
5. **Evaluate identity correctness before rewarding fewer calls.** Compare matched tasks against reviewed expected outcomes, including ambiguity and no authorized match.
6. **Version the change and enforce a rollback condition.** Monitor wrong-customer actions and retain protected references to the sources used.

A trace can point to a contract that needs work. It cannot grant authority or tell you what the user must have meant. I want evidence that the redesign helps the task finish correctly before making a sequence easier to repeat. Next in the [series](https://substack.com/@soypetetech), I'll follow these records into the system we casually call “memory,” where the first debugging step is naming which state actually persisted.
