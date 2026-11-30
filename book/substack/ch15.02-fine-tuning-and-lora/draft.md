---
title: A LoRA Adapter Is a Release, Not a Shortcut
module: ch15.02-fine-tuning-and-lora
scheduled: 2027-04-07
mood: professor
---

The fine-tuned model beat the original on the test set. Everyone was happy for about a week. Then someone noticed that the same customers showed up in both the training data and the test data, so the "held-out" score measured how well the model remembered those customers' tickets.

That's an invented story, but it's the failure I'd look for first in any fine-tuning win. Training the model is the easy part to talk about. Deciding what it learned from, what it was tested against, and how you get back to the old behavior is the hard part. That's also where the risk lives.

This is part of my [context engineering series](https://substack.com/@soypetetech). By **context engineering** I mean designing what a model sees, which tools it can propose calling, and what the surrounding software enforces. In the last post, on diagnosing model problems, the question was whether a failure really belonged to the model or to the system around it. This post picks up after that diagnosis says "model": what does it take to change the model responsibly?

My argument is that changing a model's weights by training it on your own examples is worth it only when you have a stable behavior, data that represents it, and an evaluation of the whole system on examples the model never trained on. Without all three, you've swapped a prompt you can read for a model artifact you can't.

## Two ways to change weights, and one way not to

**Fine-tuning** changes model behavior by updating its parameters, the learned numbers inside the model, from training examples. Full fine-tuning updates every parameter the training procedure selects.

**LoRA** (low-rank adaptation) freezes the pretrained weights and trains a small set of extra matrices inserted into selected layers ([Hu et al., 2021](https://arxiv.org/abs/2106.09685)). That small trained piece is called an **adapter**. The original model, the **base model**, stays unchanged underneath it. In the paper's evaluated settings, LoRA cut trainable parameters and training memory substantially while matching or beating some full fine-tuning baselines.

Read that sentence carefully: *in the paper's evaluated settings*. Those results apply to particular models, optimizers, and tasks. They're not a multiplier you get for free on your deployment. Rank, which layers you target, data, optimization, quantization (storing weights at lower precision to serve them cheaply), and the base model all change the outcome. LoRA isn't automatically lower quality, and it isn't automatically lower risk either. Several adapters on one base can conflict with each other, and every adapter is another thing to serve and version.

The third option is not training at all. It's the fastest to roll back and the easiest to trace. The cost is that you keep paying for the instructions in every request, or you live with the capability gap.

So I treat each option as a **route**: a versioned path a request can take, such as base model, base plus adapter, or a different model. You add a route. You don't replace the system. Retrieval, authorization, validation, and workflow controls all stay where they were. Fine-tuning can reduce how often the model proposes something invalid, but it can't enforce a spending limit. That's still the software's job.

## Your training data has a leakage unit

There's no defensible universal number of examples for full fine-tuning or LoRA. How much you need depends on how varied the task is, how capable the base model already is, how strict the output contract is, and how much error you can accept.

Start with a **versioned task specification**: the written contract for the behavior you want, including the output format, the policy boundaries, and the cases where the model should decline. If you've been doing context engineering, you already have most of it in your prompts, schemas, and validators. Then collect examples whose provenance (where each one came from) and rights actually let you train on them.

Next comes the step my opening story skipped. Split training, development, and held-out test data (examples the model never trains on) by the unit that can **leak**. A leak is when information from training reaches the test set, so the score measures memory instead of the behavior. The unit might be a customer, a document family, a template, or a time period. A random split of individual rows feels fair, and it still puts one customer's tickets on both sides.

Include the cases that are easy to forget: negative examples, abstentions where the right answer is "I don't have enough information," policy boundaries, rare slices, and adversarial inputs. Deduplicate against evaluation data. If you generated synthetic examples, write down how they were made and who reviewed them.

## Evaluate the system, then ship it like a release

An adapter that wins in a training notebook hasn't won anything yet. Compare the adapted system and the base system with the same context, tools, and policies. Measure the target task, abstention where it applies, invalid tool proposals, safety and authorization violations, latency, cost, and regressions on the capabilities the application still needs. Report all of that per **slice**, a named subset of traffic such as refund requests or tickets from new accounts, because a better average can hide a slice that got worse. Public benchmarks give you context. They don't describe your production traffic. Treat this comparison as a **release gate**: a check the adapted system must pass before it gets any real traffic.

If it passes, deploy it through a versioned route. Start with **shadow traffic**, where the adapter runs on real requests but users never see its answers, or a bounded **canary**, where a small share of real traffic gets the adapter. Keep the base route available for rollback. A training win that disappears after retrieval, quantization, or a serving change isn't a production win.

![The adaptation choice is a branch inside a release process: the split comes before it and system evaluation comes after it.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.02-fine-tuning-and-lora/diagram-1.png)

*Notice that "no training" goes through the same evaluation as the two training options, and every failure leads back to the base route.*

## Make the gate executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.02-fine-tuning-and-lora) trains nothing and calls no model. It covers the two decisions around a training run. First, it splits invented support tickets by row and by customer. The row split puts 18 of 20 customers in both training and test. The customer split puts none there. Second, it gates an adapted system on slice results. Before this excerpt, a leaked split returns `InvalidEval` and any authorization violation returns `RetainBase`. Here `e` is the system evaluation, `tolerance` is how much a slice may drop before it counts as a regression, and `minGain` is the smallest average improvement worth shipping:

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

The tests check that a leaked split invalidates the scores, that one authorization violation blocks the release, and that a big average gain can't buy back a regressed refund slice. The scores are fixtures. The ordering is the point: check the evaluation's validity before you look at its result.

One more thing for the release record. The adapter, base model, training data fingerprint (a hash of the exact training set), optimizer configuration, prompt or tool contract, and evaluation set ship together as one version. Change any of them and the earlier measurements no longer apply.

## Guidelines

1. **Train only a diagnosed, stable behavior.** Keep fresh facts in retrieval and keep enforcement in code.
2. **Version the task specification before collecting examples.** Every training example should trace to it, with provenance and rights recorded.
3. **Split by the leakage unit, not by row.** Test that no customer, document family, or template appears in both train and test.
4. **Compare adapted and base systems under identical context, tools, and policies.** Report per slice, and block promotion on any slice regression.
5. **Ship adapters through a versioned route with shadow or canary traffic.** Keep the base route live for rollback.
6. **Record adapter, base model, data fingerprint, training configuration, contract, and eval set as one release.** Re-evaluate when any of them changes.

Fine-tuning doesn't excuse you from specifying the task. It depends on that specification more than prompting does. The contract you built through context engineering becomes the training contract and the evaluation contract. Next in the [series](https://substack.com/@soypetetech), I'll look at distillation and smaller specialized models, and why being smaller is one deployment property among many, not an upgrade or a downgrade.
