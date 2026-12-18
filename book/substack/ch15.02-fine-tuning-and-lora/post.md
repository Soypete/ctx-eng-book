---
title: A LoRA Adapter Is a Release, Not a Shortcut
subtitle: Treat model adaptation as a versioned change with traceable data, clean evaluation, and a route back to the base model.
module: ch15.02-fine-tuning-and-lora
mood: professor
scheduled: 2027-04-07
---

Imagine a model trained on your support tickets beating the original on a test set. Everyone celebrates until someone notices the same customers appear in both training and testing. The score is now a question about what the model remembered, not evidence that it handles unfamiliar customers better.

That's an invented scenario, but it's the failure I'd investigate first in a fine-tuning win. **Fine-tuning** changes a model's parameters—the learned numbers inside it—using training examples. The training run is the easy part to talk about. What went into it, whether the evaluation deserves trust, and how you undo the change are the release questions.

The [previous post](https://substack.com/@soypetetech) was about proving a failure belongs to the model before you reach for training. This one picks up after that proof. My argument is simple: train only when the behavior is stable, the examples represent it, and the measured benefit justifies training and maintenance. A smaller update doesn't make those obligations smaller.

## What you're actually releasing

Full fine-tuning updates model parameters directly. **LoRA**, short for low-rank adaptation, freezes the pretrained parameters and trains small additional matrices in selected layers. Those matrices form an **adapter**; the original model underneath is the **base model**.

In [Hu et al., 2021](https://arxiv.org/abs/2106.09685), LoRA substantially reduced trainable parameters and training memory while matching or exceeding selected full-fine-tuning baselines. Those results belong to the evaluated models, optimizers, and tasks. They aren't a deployment guarantee.

The exact configuration matters: the base model, training data, training settings, and **quantization**, which stores weights at lower numerical precision. Serving compatibility and managing adapter versions remain work. I would measure latency and cost in the system I plan to serve before treating a smaller training update as an operational win.

No training is also a candidate. It offers the simplest provenance—the record of where an artifact came from—and fastest rollback, though you may keep paying for repeated instructions or leave a capability gap unresolved.

I treat each candidate as a **versioned route**: a named path a request takes through a particular model configuration. The base route and the base-plus-adapter route are separate release choices. The operational question is concrete: which version receives this request, and how will you send requests back to the base version if it regresses?

Retrieval, authorization, validation, and workflow controls still belong in the surrounding software. Fine-tuning can reduce invalid proposals. It can't enforce a spending limit. Your middleware still has a job.

## Give the release a data contract

Start with a **versioned task specification**: a written contract describing the desired behavior, output format, policy boundaries, and cases where the model should decline. That specification connects the training examples to the behavior you'll evaluate.

There is no universal number of examples that makes adaptation worthwhile. The requirement depends on task diversity, the base model's capability, the output contract, and acceptable error. Collect examples whose provenance and rights permit training. Include negative cases, refusals or abstentions when information is missing, policy boundaries, uncommon cases, and adversarial inputs. Record how synthetic examples were generated and reviewed.

Then separate training, development, and **held-out test data**, meaning examples reserved for evaluation rather than training. Split by the **leakage unit**: the customer, document family, template, or time period whose information could otherwise appear on both sides. Randomly separating rows doesn't necessarily separate the information they contain.

For the support-ticket scenario, the check is straightforward: no customer represented in training should also appear in the held-out test set. Deduplicate against evaluation data too. Ask whether your check catches only identical records or also tickets that reuse a template with different names. The grouping choice is part of the evaluation's validity.

Freshness and governance belong in this conversation before training. Does the evaluation represent today's traffic? Who owns refreshing it? If a source record is deleted or its permitted use changes, which releases used it, and what action will you take? Those are questions your release process needs answers to, not details a good score settles.

A **release record** ties together the adapter, base model, training data fingerprint, optimizer configuration, prompt or tool contract, and evaluation set. A **training data fingerprint** identifies the data used for that run; the optimizer configuration records the settings used to update the trained parameters.

Make that record reviewable. Can someone recover the exact training examples it identifies? What does the fingerprint cover: file bytes, record contents, or a versioned source snapshot? I wouldn't call “the latest ticket export” adequate provenance. The point is to connect an artifact to its data and measurements, not merely give it a memorable name.

## Make the evaluation a release decision

Compare the adapted and base systems under identical context and tool policies. Measure target-task outcomes, appropriate abstention, invalid tool proposals, safety and authorization violations, latency, cost, and regressions in capabilities the application still needs.

Report results by **slice**, a named subset of cases such as refund requests or requests with missing account information. An average improvement isn't enough to establish that those behaviors still work. Public benchmarks provide context; they don't replace evaluation against the traffic your application handles.

This comparison becomes a **release gate**: the checks a candidate must pass before receiving real traffic. Specify what improvement is worth shipping and what regression is unacceptable. That is the release decision the diagram makes explicit.

![Training choices converge on system evaluation, with a base route retained when evaluation or rollout reveals regressions.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.02-fine-tuning-and-lora/diagram-1.png)

*Notice that no training goes through the same evaluation, and a regression leads back to the base route.*

Passing the gate earns a controlled rollout. **Shadow traffic** runs the candidate on real requests without showing its answers to users. A bounded **canary** gives it a limited share of real traffic. Keep the base route available for **rollback**, returning requests to the earlier behavior. A training win that disappears after retrieval, quantization, or serving changes isn't a production win.

## Put the decision boundary in code

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.02-fine-tuning-and-lora) demonstrates splitting and release decisions. It trains nothing, calls no model, and uses invented scores. Its row-based split lets customers appear in training and testing; its customer-based split keeps them separate. The README includes commands to run the program and its tests.

In its `Decide` function, `e` contains the system evaluation. Earlier checks return `InvalidEval` for leaked groups and `RetainBase` for authorization violations or missing slice results. Here, `tolerance` is the permitted score drop within a slice, and `minGain` is the required average improvement. `Canary` means the candidate earns limited traffic, not full promotion:

```go
	var gain float64
	for _, s := range e.Slices {
		if s.Adapted < s.Base-tolerance {
			return RetainBase // a better mean never excuses a slice regression
		}
		gain += s.Adapted - s.Base
	}
	if gain/float64(len(e.Slices)) < minGain {
		return RetainBase // not worth a harder-to-inspect artifact
	}
	return Canary
```

This is a decision-boundary example, not a complete evaluation or routing service. It averages slice gains equally and takes the supplied scores at face value. It doesn't compute scores, estimate uncertainty, or check sample sizes. Before using that gate with real measurements, ask: how were scores produced? Is each slice large enough to support its decision? Should slices carry equal weight? What evidence justifies the tolerance and minimum gain?

The useful part to carry into your service is the ordering: invalidate leaked evidence first, check violations and regressions next, and only then consider the gain. The tests exercise those decisions, including a better average that still loses because a slice regresses beyond tolerance.

## Guidelines

1. **Version the task specification before training.** State the target behavior, output contract, and policy boundaries.
2. **Record provenance and training rights for the examples.** Record synthetic-data generation and review too.
3. **Split by the leakage unit and check for overlap.** Deduplicate against evaluation data before trusting scores.
4. **Evaluate base and adapted systems under identical context and tool policies.** Report slice results, violations, latency, and cost.
5. **Keep the adapter, base, data fingerprint, training settings, contract, and evaluation set in one release record.** Benchmark the exact configuration you intend to serve.
6. **Use shadow traffic or a bounded canary before promotion.** Keep the base route available and return to it when regressions breach the gate.

I think of context engineering as specifying what the model sees and what the surrounding software enforces. That work becomes the training and evaluation contract when you adapt the model. The adapter is another release to justify and operate. Next in the [series](https://substack.com/@soypetetech): distillation and specialized models, with model size treated as a deployment property rather than a verdict on quality.
