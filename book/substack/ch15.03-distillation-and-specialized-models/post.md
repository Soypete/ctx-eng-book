---
title: Promote the Cheapest Model That Passes
subtitle: Compare every replacement against the same production contract before letting a lower bill decide what ships.
module: ch15.03-distillation-and-specialized-models
mood: professor
scheduled: 2027-04-09
---

The small model beat the big one on average. It still failed the Portuguese support tickets badly enough to block its release. In the invented ticket-routing example below, the dashboard win is real arithmetic and the promotion would be a mistake.

The previous post treated fine-tuning, which changes model weights, and LoRA adapters, which train small add-on weight matrices, as releases that need evaluation.

I apply the same rule when the goal is a smaller bill. A distilled student, a locally served model, and a routing classifier are candidates. Compare them against the same production contract, then promote the cheapest one that passes. Cheap gets a vote after reliability does.

## Define what you are replacing

**Knowledge distillation** trains a student model using targets produced by a larger teacher model; its foundational formulation uses the teacher's softened output probabilities as the training signal ([Hinton, Vinyals, and Dean, 2015](https://arxiv.org/abs/1503.02531)).

The useful boundary is the behavior you want to transfer. Before generating training examples, define the **target distribution**: which requests the student will serve. Then write acceptance tests for that behavior. “Make our model cheaper” is a budget request. “Route these support tickets reliably” is something I can evaluate.

The teacher's errors and omissions can enter the student's training data. That makes the comparison baseline important: in production, the **teacher workflow** includes the model, prompt, retrieval of supporting information, tool calls, validation, and sometimes human review. Compare against that complete workflow. An isolated set of teacher answers leaves out the machinery that made the deployed system useful.

A student can outperform its teacher on a narrow evaluation. That possibility earns it a test, not a promotion.

## Make the contract decide

A **system contract** is the set of measurable requirements a replacement must satisfy. For ticket routing, I want:

- A success floor for each required **slice**, a subset evaluated separately, such as a language or a rare ticket category.
- A budget for **tail latency**, the slow end of response times. This post uses p95, the response time at the ninety-fifth percentile.
- **Cost per success**, the expense per correctly handled request, including serving, rather than the price of a call.

Use the same **held-out evaluation set**, examples excluded from training, for every candidate. The contract asks whether tickets were handled correctly. Agreement with a teacher output alone does not answer that question; the teacher itself is under evaluation.

The data behind that judgment belongs in the release evidence. Keep versioned examples and targets, a fingerprint identifying the student's training data, and recorded slice results. I want those records to make the training/evaluation boundary inspectable. A fingerprint without identifiable data does not tell me what was evaluated.

Preserve authorization and validation around the replacement, and keep authoritative facts outside its weights. A routing task can be stable enough to specialize without making the model the authority on facts or access.

A passing candidate enters a **shadow run**, where it sees live requests without serving its answers, or a **bounded canary**, where it serves a limited share of traffic. Keep a **fallback**, the teacher workflow or another retained route, available when the candidate **abstains**, meaning it declines to answer, or when its behavior drifts as traffic changes.

Promotion also needs a **release record**: the evidence and configuration stored together for that version.

![Teacher workflow and student feed the same held-out evaluation, followed by a bounded rollout and versioned promotion or retention of the fallback.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.03-distillation-and-specialized-models/diagram-1.png)

*Notice that the teacher is evaluated too, and failures lead back to the retained teacher or fallback.*

## The average is where the bug hides

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.03-distillation-and-specialized-models) compares recorded results for ticket-routing candidates. It trains and calls no models; its data, costs, and latencies are invented. A **classifier** assigns an input to a category, which makes it a candidate for routing without generating an answer.

Here is the comparison without mistaking illustrative measurements for a benchmark:

| Candidate | Average across evaluated tickets | Required slices | Latency gate | Decision |
|---|---|---|---|---|
| Teacher workflow | Below the student's average | All pass | Pass | Eligible |
| Distilled student | Above the teacher's average | Portuguese fails | Pass | Reject |
| Small local model | Below the teacher's average | Account takeover missing | Pass | Reject |
| Routing classifier | Highest of the four | All pass | Pass | Cheapest passing candidate |

The distilled student is the small model from the opening. Its **pooled success rate**, the average across all evaluated tickets, beats the teacher workflow's. The Portuguese slice still fails. The small local model has a different problem: account takeover, a rare but serious ticket category, was never evaluated.

This excerpt is the gate that catches both failures. Here `k` holds the contract, `bySlice` maps slice names to results, and `v.Reasons` collects rejection reasons:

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

The missing-slice branch matters as much as the success floor. No evidence is not a passing grade.

The full program also rejects candidates over the p95 budget, then ranks passing candidates by cost per success. Run `go run .` from the linked example directory to see the decisions, and `go test .` to check the selection behavior, including retaining the fallback when nothing passes.

This is a decision-gate example, not a complete evaluation pipeline. It checks nonempty slices and observed rates; it does not implement minimum sample sizes or confidence bounds. It supplies results, not independent label review or a training-data split mechanism. Passing these toy checks cannot establish production reliability by itself.

## Price the workflow you will deploy

The classifier wins here because it passes the contract at the lowest cost per success. That supports a practical preference: try the narrowest component that addresses the diagnosed failure. Training a whole language model to do a classifier's job adds work the contract never asked for.

Measure the deployed configuration. For a hosted workflow, that includes its model, prompt, retrieval, tools, and validation. For local serving, also test the exact **quantization**, the lower numeric precision used to store weights, along with context length, concurrency, malformed inputs, languages, rare categories, and tool schemas. Parameter count alone cannot settle reliability or serving cost. Local deployment also brings capacity planning, patching, monitoring, and incident ownership. The pager is part of the deal.

Abstention belongs in that measurement. If the deployed candidate sends declined requests to the teacher, evaluate the resulting workflow and its expense. Pricing only the student's call would leave out part of the thing you intend to deploy. The example's cost calculation uses a fixed per-call cost and recorded successes; it does not simulate request-time fallback or provide an abstention threshold.

Likewise, shadow traffic is a rollout stage, not a substitute for acceptance evidence. Keep measuring important slices, abstentions, and regressions as traffic changes. The program does not implement drift monitoring or canary controls.

Store the release record with the deployment evidence: teacher version, target-generation policy, student data fingerprint, model artifact, serving configuration, and slice results. Those are the concrete provenance fields. They connect the replacement to what produced it and what justified shipping it. “Why did routing get worse?” deserves more than a training log and a shrug.

## Guidelines

1. **Define the served requests and acceptance tests before generating teacher targets.** Make the intended behavior explicit.
2. **Evaluate every candidate against the complete teacher workflow on the same held-out set.** Judge correct outcomes, not teacher agreement alone.
3. **Reject any candidate with a failing or unmeasured required slice.** Check the latency budget before ranking costs.
4. **Rank passing workflows by cost per success.** Include the fallback path when it is part of the deployed workflow.
5. **Test the deployed configuration and the narrowest viable component.** Give a routing classifier the same contract as the language model.
6. **Promote through shadow or bounded canary with a retained fallback and release record.** Record the data, generation policy, configuration, and slice evidence together.

I want a replacement to earn its place against the same contract as the system it replaces. Sometimes the student wins, sometimes a classifier does, and sometimes keeping the teacher is the right decision. Next in the [context engineering series](https://substack.com/@soypetetech): how building context becomes the research phase that tells you whether a model change is worth making at all.
