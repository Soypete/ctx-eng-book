---
title: The Model Proposes. The Harness Commits.
module: ch13.02-harnesses-and-state-machines
scheduled: 2027-03-10
mood: professor
---

The fetch step failed. Two turns later, the research agent wrote "Evidence verified, ready to publish," and the run published.

That failure is invented, but every piece of it is ordinary. A source timed out. The model kept going, because continuing the conversation is what models do. And nothing between the model's sentence and the publish button checked whether the sentence was true.

Last time in my [context engineering series](https://substack.com/@soypetetech), I argued that ReAct-style agents (a model alternating between reasoning about a task and calling tools) and their plans work best when you treat each model output as a proposal and keep the plan as state outside the model. This post is about the code that does the treating. My argument: the model may propose, but trusted software must enforce whatever has to stay true when the proposal is wrong.

## Name the code around the model

An **agent** here is a model that proposes actions, sees the results, and continues in a loop. The **harness** is the ordinary software around that loop. It owns execution state, assembles the context the model sees, validates what the model proposes, calls tools, records what happened, and enforces limits on time, money, and authority.

It is tempting to think of the harness as packaging around the intelligence. I think that gets it backwards. The harness is the control plane. It is what lets a probabilistic proposal participate in a deterministic system without becoming one.

The same role shows up when there is no agent at all. An extraction worker that asks a model for fields and a moderation workflow that asks for a label both need a trusted boundary between "the model said so" and "the system did it."

## Put enforcement outside the model

A useful test for what belongs in the harness: what must remain true when the model is wrong? That list is software's job:

- which states exist and which transitions between them are allowed;
- authorization and credential use;
- input and output schema validation;
- deadlines, iteration limits, and budgets;
- tool timeouts, retry rules, and idempotency (making a repeated request safe);
- checkpoints, concurrency control, and recovery;
- audit records, metrics, and escalation to a human.

The model can propose a tool and its arguments, a plan revision, a reading of the evidence, or a final answer. All of those are inputs to trusted code. Telling the model "remember your budget" or "only publish verified claims" may improve its behavior. It does not enforce either rule. A prompt is a request, not an invariant.

## Make workflow state explicit

You can model an agent as a **state machine** once its operational modes and the allowed moves between them are written down: a finite set of named states, plus code that decides which **transitions** are legal. That does not mean the model's behavior is finite or deterministic. It means the system wraps that behavior in a small number of states it understands.

Take the research workflow from the opening: search, fetch, extract, synthesize. Collapse it to five states. `READY` before work starts. `EXECUTING` while tools run. `VALIDATING` while the harness checks the results. `COMPLETE` and `FAILED` are **terminal states**: once a run lands there, nothing restarts it automatically.

![A research run moves from READY through EXECUTING to VALIDATING; the model's completion proposal goes into the transition check, which rejects it unless evidence is verified and approved.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch13.02-harnesses-and-state-machines/diagram-1.png)

*Notice the dotted line: the model's proposal feeds the check, and only the check has an arrow into COMPLETE.*

The important part is who moves the run between states. A transition should be a command checked by software, not a label chosen by the model. The model can say `complete`. The harness decides whether that is allowed.

## Make the check executable

The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch13.02-harnesses-and-state-machines) is small on purpose. A `Run` record holds the current state, a version number, and two flags that only trusted code sets: `evidence_verified` (set by the validator) and `approved` (set from an approval record). `Phase` is the five states as an enum, and `ALLOWED` is a table mapping each state to the states it may move to. This function is the only code that changes a run's state:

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

Three boundaries live in those lines. Invalid transitions fail closed: the run stays where it was. Terminal states stay terminal. And the version check is **optimistic concurrency**: a worker can only commit if the run is still at the version it read, so two workers can't both commit incompatible updates.

Run `python3 harness.py` and you get the opening scene with a different ending. The model proposes `complete` with "Evidence verified" in its note. The harness rejects it because no validator ever verified anything, and the run goes back to `EXECUTING` to refetch. The tests also check that a proposal can't sneak in `evidence_verified: true` as an extra field, and that an unknown state name like `published` is rejected instead of guessed at.

What the example doesn't do: persist anything. A real system would write the transition and an outbox event in one database transaction, so the state change and the notice that it happened can't drift apart. It would also check authorization and domain-specific conditions. But the core rule holds at any size. The model may suggest a transition is ready. It cannot commit the transition, grant authorization, or turn an unverified result into a completed one.

## Design from the failure paths

The happy path for research (search, fetch, extract, synthesize) hides the decisions that make it reliable:

- What happens when search returns no eligible sources?
- Is a failed fetch retryable, skippable, or required?
- Which extraction result is good enough to proceed?
- Can synthesis complete when a required claim has no evidence?
- Who can approve publication, and does that approval survive a revision?

Every answer belongs somewhere concrete: in state, in the transition check, or in a rule for how the run ends. The model can help interpret an ambiguous source. It should not turn `fetch_failed` into `evidence_verified` just by continuing the conversation.

State machines have costs. Pick bad states and you get transition sprawl, and not every reasoning step deserves to be persisted. Model the states that change authority, recovery behavior, user-visible progress, resource ownership, or what later operations mean. Leave the rest in traces.

Then measure whether the harness is containing failures or just renaming them: invalid-transition attempts, stale-write conflicts, time spent in each state, how runs end, and how often a human had to step in.

## Guidelines

1. **Route every state change through one transition function.** Model output names a target; it never assigns state directly.
2. **Make terminal states terminal in code.** Test that `COMPLETE` and `FAILED` reject every outgoing transition.
3. **Set evidence and approval flags only from trusted code.** Test that a proposal containing those fields cannot complete a run.
4. **Version every run and reject stale writes.** Two workers holding the same version must not both commit.
5. **Write down the failure path for each step before you ship the happy path.** No eligible sources, failed fetch, missing evidence, and stale approval each get a state or a check.
6. **Persist only states that change authority, recovery, progress, ownership, or meaning.** Keep transient generation detail in traces.
7. **Alert on invalid-transition attempts and stale-write conflicts.** Those counts show whether the harness is working.

A harness doesn't make the model smarter. It makes the model's mistakes survivable, because the only path to an outcome runs through code you can read and test. Once transitions are explicit, the next problem is keeping them true across crashes and duplicate deliveries. That's the next post in the [series](https://substack.com/@soypetetech): durable, event-driven execution.
