---
title: Promote the Cheapest Model That Passes
module: ch15.03-distillation-and-specialized-models
scheduled: 2027-04-09
mood: professor
---

The small model beat the big one on the eval average. It also missed almost four in ten Portuguese support tickets.

That scenario is invented, and the numbers come from a toy example, but the shape is real. A cheaper model looks like a pure win on a dashboard that averages everything together. The traffic it fails is the traffic nobody sliced out.

This post is part of my [context engineering series](https://substack.com/@soypetetech). The last one was about fine-tuning and LoRA (a cheaper form of fine-tuning that trains small add-on weight matrices instead of the whole model): changing model weights only when a stable behavior, representative data, and a held-out evaluation justify it. This one is about the other direction people reach for once a workflow works: making it smaller, cheaper, and faster.

My argument is simple. Distillation, small models, and specialized components are not upgrades or downgrades. They are candidates. Compare every one of them against the same production contract, and promote the cheapest one that passes.

## What gets distilled

**Knowledge distillation** trains a smaller **student** model on targets produced by a larger **teacher** model. The foundational version trains the student on the teacher's softened output probabilities instead of only the hard labels ([Hinton, Vinyals, and Dean, 2015](https://arxiv.org/abs/1503.02531)). Modern language-model pipelines often use generated demonstrations or rationales instead. Either way, the student learns from what the teacher produced.

That has a consequence people skip: the teacher's errors and omissions become training data. If the teacher was shaky on a rare category, the student inherits that, now baked into weights where it is harder to inspect.

It also matters what "the teacher" actually is. In production it is rarely a bare model. It is a **workflow**: the model plus its prompt, retrieval, tool calls, validation, and sometimes human review. When I say "compare the student with the teacher," I mean the complete teacher workflow, not a snapshot of the teacher model's answers on a spreadsheet.

So distill a defined behavior. Before generating a single training example, write down the target distribution (which requests the student will serve) and the acceptance tests it has to pass.

## The contract is the judge

Here is the comparison I want. Call it the **system contract**: the measurable requirements the product needs from whatever sits in this spot. For a ticket router that might be:

- a success floor on every important **slice** of traffic (a slice is a subset you evaluate separately: a language, a rare ticket category, a customer tier);
- a budget for **tail latency**, the slow end of response times (I use p95, the time 95% of requests finish within);
- **cost per success**: what you pay per correctly handled request, not per call, so a cheap model that fails often doesn't look cheaper than it is.

Every candidate runs on the same **held-out** set, examples kept out of any training data. That includes the teacher workflow, a distilled student, a small model you serve yourself, and a narrow component like a classifier. Each candidate is measured as the thing you would deploy: same quantization, same context length, same tool schemas, same inputs.

A passing candidate doesn't go straight to production. It goes to a **shadow** run (it sees live traffic, but its answers aren't used) or a bounded **canary** (it serves a small, capped share of traffic). The teacher, or another fallback, stays available for the requests the student **abstains** on, meaning it declines to answer, and for when it drifts.

![Teacher workflow and student both feed a held-out system evaluation; a pass leads to a bounded canary and versioned promotion, a failure keeps the teacher as fallback.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.03-distillation-and-specialized-models/diagram-1.png)

*Notice that the teacher feeds the evaluation too, and every failure path ends at keeping the teacher (or another fallback), not at "ship it anyway."*

## Averages hide the failure

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.03-distillation-and-specialized-models) runs that comparison on invented data. Four ticket-routing candidates, three required slices: English, Portuguese, and account takeover (a rare but serious category). No model is trained or called. Each candidate is just its measured results.

The distilled student plays the small model from the opening. Its pooled success rate (the average across every ticket, all slices lumped together) is slightly higher than the teacher workflow's. It also sits at 0.61 on Portuguese, under the 0.85 floor. On the average it wins. Against the contract it fails.

This is the check that catches it:

```go
for _, name := range k.RequiredSlices {
	s, ok := bySlice[name]
	if !ok || s.Total == 0 {
		// An unmeasured slice is an unsupported slice, not a pass.
		v.Reasons = append(v.Reasons, name+": not evaluated")
		continue
	}
	if rate := float64(s.Successes) / float64(s.Total); rate < k.MinSliceSuccess {
		v.Reasons = append(v.Reasons, fmt.Sprintf("%s: %.2f below floor", name, rate))
	}
}
```

Here `k` is the contract and `bySlice` holds one candidate's results by slice name. The `!ok` branch matters as much as the floor. The small local model in the example was never evaluated on account takeover. A missing slice is not a pass; it is a region where you have no evidence.

The tests assert exactly that: the student beats the teacher on the pooled rate and still fails, an unmeasured slice fails as unsupported, the cheapest passing candidate is promoted, and the teacher workflow is kept when nothing else passes.

## "Small" is a deployment property

Parameter count does not predict task reliability on its own. Architecture, tokenizer, training data, **quantization** (storing weights at lower numeric precision to save memory), context length, runtime, and hardware all move both quality and serving cost.

A small model can be the right call: constrained hardware, a privacy boundary that keeps data on your own machines, predictable throughput, a narrow task. Local serving removes a network dependency. It also hands you capacity planning, patching, monitoring, and the pager.

So benchmark the deployed artifact, not the model family's reputation. Test the exact quantization at the context length you will use, under concurrency, with malformed inputs, other languages, rare classes, and your real tool schemas. A smaller model may need more explicit structure in its context. It may need less for a behavior it was trained on. Neither direction is guaranteed, which is exactly why you measure.

And distillation does not always mean lost quality. A student trained on a narrow task can beat its teacher on that narrow evaluation. That is a reason to evaluate, not a reason to assume.

## Specialize the smallest layer that fixes it

"Specialized model" covers a lot: a classifier, a reranker (which reorders retrieved results), an extractor, an embedding model, a small language model, an adapter like the LoRA weights from the last post. Prefer the narrowest one that addresses the failure you actually diagnosed.

In the example, the winner isn't a language model at all. It's a routing classifier. It clears every slice and costs the least per success. If a classifier can route tickets reliably, training a whole language model for routing adds cost and risk you didn't need.

Specialization earns its upkeep when the task and its labels are stable enough to maintain, the volume pays back the development, and you can evaluate the failures. Keep authoritative facts outside the weights. Keep the authorization and validation around the component. Keep a fallback for when the traffic shifts.

When you promote, record the teacher version, how targets were generated, a fingerprint of the student's training data, the model artifact, the serving configuration, and the slice results together. That is a release record, not a training log. It is what lets you answer "why did routing get worse in May?" with something other than a shrug.

## Guidelines

1. **Write the target distribution and acceptance tests before distilling.** No teacher-generated data until you know which requests the student will serve.
2. **Compare against the complete teacher workflow.** Prompt, retrieval, validation, and review included, on the same held-out set.
3. **Gate on every required slice, not the average.** Fail any candidate below the floor on any slice, and fail any slice that was never evaluated.
4. **Rank passing candidates by cost per success.** Price correct answers, not calls.
5. **Benchmark the exact artifact you deploy.** Same quantization, context length, concurrency, and tool schemas.
6. **Try the narrowest component first.** Test a classifier or reranker before training a language model for the same job.
7. **Promote through shadow or canary with a fallback and a release record.** Keep the teacher reachable and version the evidence with the model.

The useful question is never "is the small model good?" It is "which candidate meets this contract for the least money?" Sometimes that's the student, sometimes it's a classifier, and sometimes it's the teacher workflow you already have. Next in the [series](https://substack.com/@soypetetech), I'll pull the last few posts together: why the work of building context is the research phase that tells you whether any model change is worth making at all.
