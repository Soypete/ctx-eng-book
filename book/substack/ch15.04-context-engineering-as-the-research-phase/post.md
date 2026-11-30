---
title: Your Diagnosis Should Outlive the Model
subtitle: Keep the evidence behind a fix so the next model inherits the contract, not the same debugging session.
module: ch15.04-context-engineering-as-the-research-phase
mood: professor
scheduled: 2027-04-12
---

A team fine-tunes its support model—trains it further on its own examples—because it keeps quoting the wrong refund window. The answers improve. Then the team replaces the model, and the wrong window comes back.

That story is invented. But it names the failure I care about: nobody can explain why the fix worked because the diagnosis never made it out of the training run. Congratulations, you get to debug it again.

I treat **context engineering**, the work of controlling and checking the information, rules, and tools a model receives, as the research phase for model work. Its durable output is a diagnosis backed by evidence. That evidence should still be useful when you replace the model.

The previous post in my [context engineering series](https://substack.com/@soypetetech) compared distilled models (smaller models trained to imitate a larger one) and specialized models against the same production contract. This one covers the work before and after any of those choices.

## Start with the refund, not the training job

Before changing anything, define the task and the person acting: is this a support worker answering a policy question, or a system issuing a refund? Record the consequence of a wrong answer, the current failure rate, and the threshold the system must meet. Quoting a policy and moving money need different contracts.

Then check the **evaluator**, the human or automated grader deciding whether an answer is correct. Compare its judgments with human or authoritative judgments. For the refund task, that means checking answers against the authoritative policy, not treating another generated answer as the answer key. Resolve disagreements before using that grader to choose a fix.

I can't give you a universal agreement threshold from this framework. The evaluator check is a prerequisite, not a statistical recipe. An unchecked grader doesn't become trustworthy because the experiment produces a tidy number.

Now inspect the places where application code controls what the model receives or may do. I'll call those **boundaries**:

- **Sources:** which policy is authoritative, whether it is fresh, whether it is eligible for this request, and where it came from—its **provenance**.
- **Schema and meaning:** whether the refund window is an explicit field, which customer identifiers apply, and whether definitions agree.
- **Purpose and permissions:** whether the system may answer, offer a refund, or execute one, and what output is allowed.
- **Workflow:** which state the request is in and how the code assembles its context.

These are testable explanations for the same wrong answer. Training before separating them leaves you guessing about what the training compensated for.

## Write down what the experiment taught you

An **ablation** is a controlled experiment that changes an input while holding the rest fixed. Evaluate it on **held-out cases**, cases you did not use to tune the change. Record the result in an **evidence packet**: what changed, what you expected to move, what actually moved, and what remains uncertain.

Here's a hypothetical refund diagnosis. These are illustrative observations, not measured results or the output of the example program below.

| Changed | Expected | Observed | Still uncertain |
|---|---|---|---|
| Pin the authoritative refund policy as the only eligible source | Stale-policy answers stop | Stale-policy answers stop; some window errors remain | Whether the remaining errors concern meaning or permissions |
| Make `refund_window_days` an explicit field | Window misreads stop | Window answers become correct; unauthorized offers remain | Whether the action contract is enforced |
| Require a typed refund tool with an authorization check | Unauthorized execution is blocked | Unauthorized execution is blocked | Whether the response still makes an unauthorized offer |

A **typed tool** is an application operation the model can request through a defined input structure. Its authorization check controls execution. That does not, by itself, establish that the model's answer obeys the output contract. The last row deliberately leaves that question open.

The first row also isn't permission to declare victory. A partial improvement tells me to keep debugging that boundary, then evaluate the remaining failures after the fix. It doesn't prove that the model has no capability gap. Each loop needs its own baseline and uncertainty record.

To make the source experiment reproducible, keep the run's source versions and provenance with the assembled context and outcome. A **run manifest** is a record of what a run used. It lets you inspect which policy actually reached the model instead of guessing that retrieval returned something stale.

Keep the packet with versioned data and evaluation artifacts in the repository that runs the experiments. The storage format matters less than being able to recover the evidence behind the decision. A policy change calls for another evaluation loop; the old result describes the old evidence.

![A verified evaluator and reproduced failure lead to controlled boundary experiments; both a boundary fix and a model intervention produce an evidence packet before release.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.04-context-engineering-as-the-research-phase/diagram-1.png)

*Notice that both routes preserve the diagnosis before release; a model intervention is only one exit from the investigation.*

This diagram is a decision gate, not a mandatory construction order. Test the relevant hypotheses before concluding that the model is the problem. Order experiments by reversibility, what they can teach you, the consequence of failure, and the cost of maintaining the fix. A narrow classifier or a model switch may be the smallest useful intervention.

## Give the diagnosis a shape in code

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.04-context-engineering-as-the-research-phase) contains a small decision function and tests. Its `Boundary` type names the sources, meaning, permissions, or workflow area under test (`Lexicon`, `Semantics`, `Pragmatics`, and `Orchestration` in the code). A **slice** is a subset of evaluation cases, such as one customer tier. The record is the useful starting point:

```go
// Experiment is one entry in the evidence packet: one controlled change,
// what it was expected to move, and what it actually moved on held-out cases.
type Experiment struct {
	Boundary    Boundary
	Changed     string
	Expected    string
	BaselineErr float64 // failure rate on the held-out slice before the change
	AfterErr    float64 // failure rate after the change, everything else fixed
	Uncertain   string
}
```

The example uses invented failure rates and runs no model. Its gate blocks a model conclusion when the evaluator is unverified, a boundary still needs debugging, or a required boundary is untested.

The function's `tol` argument is a supplied tolerance: it counts an improvement only when the before-minus-after failure rate exceeds that value. It does not estimate measurement uncertainty. The record also lacks sample sizes and links to data versions. Treat this as executable decision logic, not a complete evaluation system or evidence that an intervention works. The packet around it must preserve the run and evaluation artifacts.

## Make the next model inherit the contract

Suppose the remaining failures persist with authoritative sources, explicit meaning, authorized interfaces, valid workflow state, and a verified evaluator. A model intervention is now credible. Choose the smallest change that addresses that diagnosis, evaluate held-out slices and deliberately injected failures, then release with versioning, rollback, and monitoring for changing performance.

When the next model arrives, reuse the packet's cases and contracts. For our refund example, check source eligibility, field interpretation, unauthorized offers, and unauthorized execution again. Compare outcomes under the recorded conditions and investigate what changed. The packet has become the basis of a **regression suite**, checks that catch the return of previously diagnosed failures.

Training may improve how often a model proposes a valid action. It doesn't grant that action authority. Keep authorization, fresh evidence, provenance, workflow controls, and evaluation around the replacement model.

That also explains where the refund policy belongs. Model **weights** are the learned parameters changed by training. Don't make them the primary store for changing prices, permissions, customer records, policy versions, or facts requiring citation and deletion. Those belong in governed state: stored data whose freshness and provenance the system controls. Training is better suited to stable behavior or bounded task patterns with demonstrated improvement.

## Guidelines

1. **Define the task, actor, consequence, baseline, and acceptance threshold before experimenting.** Verify the evaluator against human or authoritative judgments.
2. **Record changed, expected, observed, and uncertain for each experiment.** Preserve the source versions, provenance, and evaluation artifacts behind the result.
3. **Retest remaining failures after a boundary fix.** Don't turn a partial improvement into a complete diagnosis.
4. **Test relevant source, meaning, permission, and workflow hypotheses before blaming the model.** Choose experiment order by reversibility, information gained, consequence, and maintenance cost.
5. **Run each replacement model through the preserved contracts and evaluation cases.** Include held-out slices, injected failures, versioning, rollback, and ongoing monitoring.
6. **Keep changing, governed facts in governed state as their primary store.** Require demonstrated improvement before choosing training for stable behavior.

Your diagnosis should survive the model that motivated it. Preserve what failed, what you changed, and what the evidence justified, and the next replacement starts with a specification instead of another guess. Next in the [context engineering series](https://substack.com/@soypetetech): tracing context assembly from source to outcome so you can see where a failure crossed a boundary.
