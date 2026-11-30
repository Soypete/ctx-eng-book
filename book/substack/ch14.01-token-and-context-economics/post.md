---
title: Price the Answer, Not the Prompt
subtitle: Measure the full cost of a successful task before deciding which context to cut.
module: ch14.01-token-and-context-economics
mood: professor
scheduled: 2027-03-17
---

The finance review flags the support assistant's model bill, so someone cuts the prompt. The next invoice is smaller. The human review queue is longer.

That story is invented, but the trade is easy to miss because the invoice and the review queue live on different dashboards. I want the cheapest system that meets the task's reliability target: the standard we set for an acceptable result. A smaller prompt is only a win if the rest of the system doesn't pay for it.

Last time in this [context engineering series](https://substack.com/@soypetetech), I argued that an agent loop (a model calling tools and deciding what to try next) needs budgets and stop conditions owned by software. This post applies the same rule to money: software owns the spending budget and measures it against completed tasks, not calls.

## A call is not a completed task

A **token** is a chunk of text a model reads or writes; input and output have separate rates. **Context** is what we put in front of the model: instructions, the request, retrieved documents, tool results, and conversation history.

The obvious way to cut cost is to cut context. Drop the policy document. Trim the history. Each call gets cheaper, and the cost-per-call dashboard improves. Lovely dashboard. Shame about the missing refund policy.

If the missing evidence causes a bad answer, we pay for the call, the retry, the human review, and possibly recovery from an incorrect action. A call is not a unit of value. A completed task is.

I use **cost per success**: all the work spent on a workload divided by the tasks that reached an acceptable final result. A **terminal outcome** is that final result, including failure.

**cost_per_success = total_run_cost / successful_terminal_outcomes**

Define “acceptable” before comparing policies. I would count a correct refusal when refusal meets the task's requirement, and a human-resolved task when the reviewed result meets it. An escalation alone doesn't establish success. Neither does an answer merely existing. Validate the result against the task's purpose, authorization rules, and policy; include the validation and review work in the bill.

If your chat feature cannot establish whether a task succeeded, start the comparison on representative tasks whose results you can check. Don't quietly substitute “the model responded” for “the task succeeded.” The denominator needs evidence too.

## Keep the pipeline on the bill

Total run cost includes input and output tokens, ingestion and extraction work, retrieval, tools, compute, storage, and review and recovery. Data preparation doesn't become free because it ran before the request arrived.

Someone acquired the source, parsed and indexed it, extracted assertions, and kept it fresh. Someone also has to validate proposed answers and actions. Stale or poorly extracted context can make a cheap call expensive by causing more review or reprocessing. Cutting the prompt is only one place to change that bill.

The [book chapter behind this post](https://github.com/Soypete/ctx-eng-book/blob/main/book/chapters/ch14-the-cost-of-context/modules/ch14.01-token-and-context-economics.md) calls for attributing work to the source version, semantic version, policy version, and terminal outcome. Here, **semantic version** means the version of the extracted facts and relationships. **Policy version** identifies the rules used to govern the task. Those versions let us connect a cost to the data and rules that produced it.

For a practical cost record, I want these pieces together:

| Record | What it lets me check |
| --- | --- |
| Observed input/output tokens and pricing configuration version | Which rates priced the actual workload |
| Source, extracted-fact, and policy versions | Which evidence and rules the work used |
| Preparation, retrieval, tool, compute, storage, and review/recovery costs | Where work happened beyond the model call |
| Task type and terminal outcome | Whether cheap calls hid expensive failures |

Shared ingestion and indexing still belong in that accounting. That chapter doesn't prescribe an allocation formula, so I wouldn't pretend this table supplies one. Make the allocation explicit in your implementation, and identify excluded costs before calling a result “total.”

Keep prices and model limits in versioned configuration, and record the pricing version with each observation. Split results by task type and outcome. Otherwise, an average can hide the failure tail you're trying to fix.

## Make the budget an admission check

The model's **context window** is its token capacity for a call. It is not a shopping cart we have to fill.

The function that builds the prompt should reserve space for the answer first. That **output reserve** leaves a smaller budget for instructions, task state, evidence, tool definitions, and history. Each candidate item needs a reason to enter and a rule for what happens when it doesn't fit.

Preserve governing instructions and required evidence—the material the task cannot be done correctly without. Admit optional material afterward. If required evidence doesn't fit, fail explicitly before calling the model with an incomplete task.

![Required evidence must fit after reserving output space; optional drops are recorded, and attempts and review contribute to cost per success.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.01-token-and-context-economics/diagram-1.png)

*Notice that required evidence failing to fit stops admission; the review path contributes a success only when it reaches a validated result.*

**Silent truncation** means cutting text until the prompt fits without reporting what was lost. It changes the task without changing the request. **Compaction** replaces content with a shorter summary; it also loses information, so evaluate that loss before allowing it. Retain the summary's connection to its source version, and test decisions that depend on omitted detail.

These are governance decisions as well as budget decisions. An optional history item and a governing instruction are not interchangeable just because both consume tokens.

## Put the check in code

The [runnable Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.01-token-and-context-economics) contains cost accounting and an admission function. In this excerpt, `b` holds the window and output reserve; `items` holds candidate context with token counts and a `Required` flag. `admitted` collects what fits, and `left` tracks the remaining budget.

```go
left := b.Window - b.OutputReserve
for _, it := range items {
	if it.Required {
		// Never trim required evidence to fit; refuse the request instead.
		if it.Tokens > left {
			return nil, nil, fmt.Errorf("%w: %s needs %d tokens, %d left",
				ErrRequiredDoesNotFit, it.Name, it.Tokens, left)
		}
		left -= it.Tokens
		admitted = append(admitted, it)
	}
}
```

The next loop admits optional items in priority order and returns rejected items as `dropped`. Use that result to record omissions. The caller must handle the required-evidence error; it receives no partial context to send onward accidentally.

The accounting example compares a “lean” policy that drops evidence with a “full” policy that retains it. All rates, token counts, and outcomes are invented. Human review resolves the example's failed attempts, so those tasks count as successes and their review costs stay in the numerator. The lean policy loses on cost per success when it needs more review; a test removes that failure tail and the lean policy wins.

That demonstrates the arithmetic, not a measured advantage for longer prompts. The example prices tokens and review only; it excludes the upstream and shared costs above. It doesn't call a model, count real tokens, or compact content. For deployment, use the model's **tokenizer**, the code that splits text into tokens, or its associated estimator, with a safety margin for estimation error.

## Test usefulness separately from fit

Fitting doesn't prove the model will use the evidence. Longer context can increase latency and memory on the servers running the model, while leaving relevant evidence overlooked or poorly positioned.

Where the serving system supports reusing an unchanged prompt prefix—the beginning shared across requests—keep that prefix stable. Put high-value evidence where evaluation shows the model uses it. Neither a larger window nor prefix reuse proves that a context policy meets the task's requirements.

Compare policies on representative tasks. Vary retrieved items, examples, history, and tool output. Track success, unsupported claims, authorization violations, latency, and cost together. I would ship the smaller policy only when the required outcomes hold.

## Guidelines

1. **Define success before comparing costs.** Validate final results against purpose, authorization, and policy; count review and recovery in the numerator.
2. **Attribute the whole pipeline.** Record source, extracted-fact, and policy versions, and state how shared costs are allocated or excluded.
3. **Version prices and segment outcomes.** Store the pricing configuration version with each observation and compare results by task type and outcome.
4. **Reserve output space before admitting context.** Test that required-evidence overflow fails and optional drops are reported.
5. **Evaluate summaries before using them.** Preserve source provenance and test decisions affected by omitted detail.
6. **Require outcome evidence for a smaller prompt.** Compare success, unsupported claims, authorization violations, latency, and cost on representative tasks.

Context isn't free, and neither is leaving it out. I want software to enforce the budget and evidence to tell me whether the savings survived the rest of the pipeline. Next in the series, I'll follow that budget into retrieval and tool calls, where latency belongs beside money on the bill.
