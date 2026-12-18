---
title: Fast Is Not Fresh
subtitle: The application must decide whether evidence is usable before it becomes context for the model.
module: ch07.03-freshness-consistency-and-partial-failure
mood: confused
scheduled: 2026-12-16
---

A customer upgrades to Premium, but the support assistant reads `Basic` from a profile cache and tells them to upgrade. Billing already says `Premium`. The lookup succeeded; the answer is still wrong.

In this invented scenario, billing is the **authority** for entitlements: the system whose state governs that field. The cache has not caught up. I don't want a better explanation of `Basic`. I want the application to stop treating that copy as current truth.

In the previous post in my [context engineering series](https://substack.com/@soypetetech), I described a **context assembly pipeline**: application code that collects evidence for a model request. It follows a **retrieval plan**, a list of needed lookups, and produces **context**, the material the model sees, plus a **manifest**, a machine-readable record of what arrived, what failed, and why it continued.

Here is the next decision: is that evidence usable? Freshness, consistency, and **partial failure**—some lookups worked, some didn't—are application policies. The application applies them before it serializes evidence into prompt text. Asking the model to sort them out is too late.

## Fresh enough for which task?

A fast read tells you when data arrived. It doesn't tell you which state of the world it describes.

Start with **effective time**, when a value became valid in its domain, and **retrieval time**, when your application obtained it. Those answer different questions. A value can have an old effective date and still be current authoritative state. Age alone does not establish that a copy has fallen behind.

Keep the other evidence a source can defend: **event time**, when the underlying event happened; **source version or snapshot**, which state was read; and **indexed or transformed time**, when a derived copy was built. The cache's build time matters because a copy built before an upgrade cannot establish the entitlement after it. Retrieval time cannot fill that gap.

A **freshness policy** states how old or how far behind this task permits each input to be. Check the relevant times and version relationship against that policy. A recommendation may tolerate a slightly stale catalog description. An account charge cannot tolerate a revoked entitlement just because a cache has not converged.

This asks something concrete of the data source: expose the temporal metadata your consumer needs. When that metadata is missing, the application cannot assert freshness it cannot establish. Read the authority, refresh the evidence, or stop if the task requires a guarantee the source cannot provide.

Mark an input **required** when the task cannot proceed without usable evidence from it. Mark it **optional** only when the application has a predefined reduced behavior for its absence. Choosing that reduced behavior is **degrading**. Give the whole assembly one **deadline**, the time limit shared by its lookups and retries.

![A planned input is read from its authority and checked for task-specific freshness and consistency, then included, retried, degraded, or stopped.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.03-freshness-consistency-and-partial-failure/diagram-1.png)

*Notice that a required input that remains unusable leads to stop; the model does not get to waive the requirement.*

## Consistency has to survive the action

Independent services may not share a transaction or even the same definition of version. Reading them in parallel does not create a coherent snapshot. Once their answers become prompt text, a warning that they may disagree cannot make an unsafe action safe.

For fields that gate actions, read the authority. In the opening case, that means billing supplies the entitlement; the profile cache does not decide it. That read belongs inside the assembly's deadline. If it cannot finish, calling the cache “good enough” changes the correctness policy to meet a latency target.

The requirement also survives the gap between approval and action. A **version token** identifies the state that was approved. A conditional write can require that version still to hold when committing the action. Effective times can also help detect changes; related fields should come from one snapshot where the database supports it. If the required consistency cannot be established, stop or request clarification.

I want that decision in application code. A sentence telling the model “this might be stale” is disclosure, not enforcement.

## Give failure a useful name

The plan needs more than a retrieval-success boolean. Classify each lookup so the application can choose the allowed response:

| Outcome | Meaning | Response under the task's policy |
|---|---|---|
| `empty` | Successful query found nothing | Proceed if absence is valid evidence |
| `denied` | Caller lacks permission | Stop, narrow the task, or request authorized escalation |
| `stale` | Evidence violates the freshness policy | Refresh, read the authority, or stop |
| `timeout` | Result is unknown within the deadline | Retry within budget; degrade if optional, stop if required |
| `invalid` | Response violates its schema or contract | Quarantine it and surface an integration failure |
| `conflict` | Disagreement remains unresolved by the authority rule | Preserve attribution; stop when resolution is required |

A cache losing to billing is a resolved disagreement. Two human-authored incident reports with incompatible start times may have no governing authority. Preserve both claims with their sources, label the uncertainty, and promote neither to fact.

Degrading must change what the application permits the answer to do. An order assistant can return a tracking link when optional support history is unavailable. It cannot assert refund eligibility when the required policy source failed. Failed evidence must not become usable prompt material merely because other lookups succeeded.

The user-facing response should explain the missing capability—such as being unable to establish refund eligibility—without exposing internal source names or topology. The manifest keeps the precise failure for operators. An invalid response stays quarantined; the model doesn't repair it into permission to proceed.

## Spend retries from one budget

Retry only failures classified as transient. Reads are often safe to retry, but attempts consume latency, rate limits, money, and capacity. They may also return a newer version midway through assembly.

Use backoff, add jitter when contention is possible, and respect provider retry guidance. Keep every attempt inside the shared deadline. Denials, schema failures, and valid empty results are not retry candidates.

Sending a read to multiple replicas and accepting whichever finishes first still needs an authority rule: they can return different versions. “First response wins” is a latency policy, not a correctness policy.

## Make billing win in code

If you paste `Basic` and `Premium` into the prompt and let the model choose based on prose, you've made the model the authority for entitlements.

The [full companion Go program and tests](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.03-freshness-consistency-and-partial-failure) demonstrate the application decision with fake sources and no model. Each planned `Input` names the field, whether it is required, its age limit, and its sources in authority-first order. A `Result` is its manifest entry: outcome, selected value and source, diagnostic readings, and attempt count.

Inside the source loop, `i == 0` identifies the authority, `err` is its read failure, `src` names it, and `res` is the result being built:

```go
			if i == 0 {
				// The authority failed; a secondary source cannot stand in for it.
				res.Outcome = classify(err)
				res.Source = src
				return res
			}
```

That branch closes the opening bug's escape hatch: a failed billing read never promotes the cache. When billing succeeds, its value wins; the losing cache reading remains diagnostic evidence.

The example's freshness check has a narrower scope: it compares effective age with `MaxAge`. That demonstrates enforcing an explicit age policy, not detecting replication lag or proving a long-lived entitlement is obsolete. It does not implement snapshots or conditional writes. Its tests also cover required versus optional timeouts, non-retried denials and invalid responses, the shared deadline, and competing claims.

Test the application decision alongside the assembled context. Plant an outdated cache or contradictory reports and repeat the task. Count **incorrect proceed decisions**: cases where the pipeline continued despite insufficient evidence under its policy. These tests establish expected outcomes for planted faults; they do not supply ground truth for every production request. Track stale results, conflicts, required-source failures, degradation, and deadline exhaustion as operational signals too.

## Guidelines

1. **Specify freshness per input.** Test the required age or version relationship; never treat retrieval time as proof of currency.
2. **Name the authority for every action-gating field.** Verify that its failure cannot promote a secondary source.
3. **Preserve distinct lookup outcomes.** Assert that absence, denial, invalid data, and unknown results remain distinguishable in the manifest.
4. **Enforce one assembly deadline.** Retry only transient failures within it.
5. **Define reduced behavior before optional inputs fail.** Stop when required evidence is unusable, and explain the missing capability to the user.
6. **Test contradictions and incorrect proceeds.** Check both the selected evidence and the application's decision.

I want context assembly to end with an explicit decision about usable evidence, not a pile of text and a hopeful prompt. Next in the [series](https://substack.com/@soypetetech), I'll turn to hydration coverage, a metric I'm proposing for the gap between the context a task required and the context that actually arrived usable.
