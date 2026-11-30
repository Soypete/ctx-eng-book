---
title: The Model Proposes. The Harness Commits.
subtitle: Put workflow state, evidence checks, and approval in software that can reject the model's next move.
module: ch13.02-harnesses-and-state-machines
mood: professor
scheduled: 2027-03-10
---

Imagine a research assistant whose fetch step fails. The model writes “Evidence verified, ready to publish,” and the application publishes. Nobody checked whether the sentence was true.

That is the failure I want to design around. Adding “only publish verified claims” to the prompt leaves the same hole: the application still treats a sentence as permission to act. The previous post in this series treated the model's next move as a proposal; this one builds the software that decides whether to accept it.

An **agent** is a model that proposes actions, receives their results, and continues in a loop. The **harness** is the software around that loop: it owns execution state, prepares the model's context, checks proposals, calls tools, and records outcomes. My rule is simple. The model proposes. The harness commits.

## Put the rule where it can stop execution

I start with a question: what must remain true when the model is wrong?

Those requirements belong in software. Authorization, input validation, tool timeouts, retry rules, deadlines, and spending limits cannot depend on the model remembering an instruction. Neither can idempotency: making a repeated request safe.

The model can suggest a tool, supply arguments, interpret a source, or propose a final answer. The harness checks each proposal before allowing the corresponding action. This boundary also belongs around a model that extracts fields or assigns moderation labels, even without an agent loop.

A requirement that must always hold is an **invariant**. “Completion requires verified evidence” is one. A prompt is a request, not an invariant.

For the research assistant, I want a failed fetch to remain a failed fetch until software records a different result. Continuing the conversation does not count as recovery. Very confident punctuation does not count either.

## Give the harness states it can enforce

A **state machine** names the operational states a run can occupy and the **transitions**, or moves, allowed between them. This does not make the model deterministic. It gives the harness a finite set of conditions it can check around unpredictable proposals.

The small research workflow here searches, fetches sources, extracts information, and synthesizes an answer. Its operational states are `READY` before work starts, `EXECUTING` while tools run, and `VALIDATING` while results are checked. `COMPLETE` and `FAILED` are **terminal states** in this example: neither permits an automatic restart.

Here is the allowed-transition table used by the code:

| Current state | Allowed next states |
| --- | --- |
| `READY` | `EXECUTING`, `FAILED` |
| `EXECUTING` | `VALIDATING`, `FAILED` |
| `VALIDATING` | `COMPLETE`, `EXECUTING`, `FAILED` |
| `COMPLETE` | None |
| `FAILED` | None |

Being in `VALIDATING` makes completion a possible move, not an authorized one. A **transition check** is the function that checks both the allowed move and its requirements before changing state.

![The model proposes completion to a transition check; only verified evidence and approval allow COMPLETE, while rejection leaves the run in VALIDATING and refetch returns it to EXECUTING.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch13.02-harnesses-and-state-machines/diagram-1.png)
*Notice the dotted proposal arrow: only the transition check can move the run into COMPLETE.*

The refetch arrow matters. Rejecting completion leaves the run in `VALIDATING`; returning to `EXECUTING` requires another checked transition. Rejection itself does not retry anything.

## Follow the proposal into code

The [full Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch13.02-harnesses-and-state-machines) demonstrates this boundary with invented data and in-memory state. `Run` holds the current phase, a version number, and the flags `evidence_verified` and `approved`. `Phase` is an enum, a fixed set of named state values. `ALLOWED` implements the table above. `StaleUpdate` is the error for an outdated version, and `replace` returns an updated copy of the run.

The proposal handler, `apply_proposal`, reads `next_phase` from a dictionary and converts it to a `Phase`. An unknown name such as `published` returns a rejection. A recognized name reaches this function:

```python
def transition(run: Run, target: Phase, expected_version: int) -> Run:
    # Another writer committed first: reload and decide again.
    if run.version != expected_version:
        raise StaleUpdate("stale workflow update")
    # Terminal states map to an empty set, so they cannot restart.
    if target not in ALLOWED[run.phase]:
        raise ValueError(f"invalid transition: {run.phase.value} -> {target.value}")
    # The model's confidence is not evidence; these flags come from trusted code.
    if target is Phase.COMPLETE and not run.evidence_verified:
        raise PermissionError("completion requires verified evidence")
    if target is Phase.COMPLETE and not run.approved:
        raise PermissionError("completion requires approval")
    return replace(run, phase=target, version=run.version + 1)
```

The version comparison expresses **optimistic concurrency**: accept a change only if the run still has the version the caller read. This in-memory function does not make concurrent writes safe. In a database, the comparison and write must be atomic—one indivisible operation—or competing workers can both pass the check before either writes.

The handler catches invalid moves, missing permission, and stale-version errors, returning the unchanged run with a rejection message. It reads only the proposed phase; extra fields cannot set the trusted flags. That is narrower than a complete input schema, which would also validate the proposal's structure and field types.

Run `python3 harness.py` from the example directory. Completion is rejected because evidence was never verified. The next explicit request sends the run back to execution to refetch. The tests exercise missing evidence, missing approval, illegal moves, terminal states, outdated versions, unknown names, and attempts to supply trusted flags through the proposal. These are boundary tests, not measured failure rates for deployed agents.

## Make “verified” answerable

The flags make the check easy to see. They do not implement a validator or an approval service. I would not ship them as the entire evidence record.

The research workflow still needs concrete answers: did the required fetch succeed, was the extraction sufficient, and does every required claim have evidence? Software can enforce recorded tool outcomes and required records. Whether an ambiguous source supports a claim requires a domain-specific validation decision. Asking another model to say “verified” does not, by itself, enforce that decision.

For provenance—the record of where evidence came from—I want the validation decision tied to the fetched material it checked. For freshness, I want the completion check to ask whether that validation still applies to the current result. Otherwise “verified” tells me nothing about what I am publishing.

Approval has the same problem. An authorized approver must supply an approval record through a path where the harness checks their authority. The model cannot grant it. After a revision, the harness must check whether that approval still applies before permitting completion.

The example does not implement these lifecycle checks: `replace` carries both flags forward. It proves that a proposal cannot set them, not that they remain valid after changes. A production implementation needs those domain-specific checks at the same completion boundary.

## Give rejection somewhere to go

For each failed step, decide whether to retry, skip an optional result, fail the run, or escalate to a human. A required missing source cannot become optional because the model wants to finish. Repeated rejection also needs a stopping rule enforced through deadlines, iteration limits, or budgets; the example has no retry loop implementing those limits.

The product should show the recorded state and rejection reason. In this example, “completion rejected; evidence missing” describes the outcome. “Complete” does not. A subsequent refetch should appear as execution because that transition actually occurred.

Persistence makes the same boundary survive beyond a function call. Write the accepted transition and an **outbox event**—a saved notice for downstream processing—in one database transaction, so they succeed or fail together. Keep an audit record of attempted transitions and their outcomes, including rejected attempts that never change state.

Use those records to measure invalid-transition attempts, stale-write conflicts, time in each state, terminal outcomes, and human interventions. I want to know whether the harness contains failures or merely gives them better names.

Keep the state set small. Persist states that change authority, recovery, user-visible progress, resource ownership, or the meaning of later operations. Leave transient generation details in traces, the diagnostic record of execution, unless recovery needs them.

## Guidelines

1. **Route every state change through a transition check.** Test unknown targets, illegal moves, and attempts to restart terminal states.
2. **Keep evidence and approval outside the proposal's control.** Test that supplied flags cannot authorize completion.
3. **Recheck validation and approval after revisions.** Require records that apply to the result being completed.
4. **Make version comparison and persistence atomic.** Test that competing updates from the same version cannot both commit.
5. **Give every rejection a bounded next action.** Specify retry, skip, failure, or human escalation, and enforce a stopping limit.
6. **Record transitions and rejections for audit and measurement.** Persist accepted changes with their outbox notices in one transaction.

A harness does not make the model smarter. It gives its mistakes a boundary you can inspect and test: a completion proposal becomes an outcome only when software accepts it. The next post in my [context engineering series](https://substack.com/@soypetetech) follows that boundary through crashes and duplicate delivery, where durable execution has to preserve the decision.
