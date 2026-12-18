---
title: Price the Answer, Not the Prompt
module: ch14.01-token-and-context-economics
scheduled: 2027-03-17
mood: professor
---

The finance review flags the support assistant's model bill, so someone halves the prompt. The next invoice is smaller. The human review queue is longer, and the people working it cost more per hour than the tokens ever did.

That story is invented, but the trade is real and easy to miss, because the invoice and the review queue live on different dashboards. Minimizing tokens is not the goal. The goal is the cheapest system that still meets the reliability target you set for the task.

This is part of my [context engineering series](https://substack.com/@soypetetech) on building AI systems that hold up in production. Last time I argued that a model running in a loop, calling tools and deciding what to try next, needs budgets and stop conditions owned by software, because the model should not decide when it is done. This post applies the same rule to money: software owns the spending budget, and it measures that budget against outcomes instead of calls.

## The invoice measures the wrong unit

A **token** is the chunk of text a model reads or writes; providers charge per token, with separate rates for input and output. **Context** is everything you put in front of the model for one call: instructions, the user's request, retrieved documents, tool results, and conversation history.

The obvious way to cut cost is to cut context. Drop the policy document, trim the history, keep three search results instead of ten. Each call gets cheaper, and the dashboard that reports average cost per call goes down.

But a call is not a unit of value. A completed task is. If the trimmed prompt leaves out the evidence the task needs, you pay for the cheap call, then for the retry, then for the escalation to a person, and sometimes for undoing an action that should never have happened. None of that shows up as tokens.

The token line is also not the whole bill. Before a request ever reaches the model, someone paid to ingest the source data, parse and index it, extract facts from it, and keep it fresh. After the model answers, someone pays to validate the answer, check authorization, write state, and, when the system cannot decide safely, put a human in the loop. A cheaper model call can make the whole pipeline more expensive if it runs on stale or badly extracted context and pushes more work into validation and review.

## Price the successful outcome

A **terminal outcome** is where a task ends: answered correctly, refused correctly, escalated, or failed. The number I care about is cost per success: total spend, counting every attempt and every review, divided by the tasks that reached a successful terminal outcome.

```text
cost_per_success = total_run_cost / successful_terminal_outcomes
```

Total run cost includes input and output tokens, but also retrieval, tools, compute, storage, and review and recovery. A cheap first attempt that often fails can cost more per completed task than an expensive attempt that carries the evidence it needs. Split the number by task type and outcome, too. An overall average can hide an expensive failure tail in one task type.

Two habits keep this honest. Keep provider prices and model limits in versioned configuration, not in code comments or a slide, because they change. And record that pricing version with every cost observation, so last quarter's numbers stay reproducible after the price changes.

## The window is an admission boundary

The second mistake is the mirror image of the first: treating the model's maximum **context window**, the most tokens it accepts in one call, as a target to fill. The window is capacity. Filling it costs money and latency, and a long context can fit within the limit while still making the relevant evidence harder for the model to use.

I treat the window as an **admission boundary**: a check in the code that builds the prompt (I'll call that code the **assembler**) that decides what gets in and why. Before the call, the assembler reserves space for the model's answer, then admits items against what is left. Each item needs a reason to be there, and a rule for what happens when it doesn't fit: compact it (replace it with a shorter summary), drop it and record the drop, or refuse the request.

![The assembler reserves output space, admits required evidence or fails, and every attempt and review lands in the cost per success.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.01-token-and-context-economics/diagram-1.png)

*Notice that "required evidence does not fit" ends the request; it does not quietly become a shorter prompt.*

The unsafe default is **silent truncation**: cutting text off the end, or the middle, until the prompt fits. It changes the task without changing the request. The model answers a different question than the one you asked, and nothing in your logs says so. Prefer rules you can test:

- Keep the instructions that set the task's rules, and the required evidence.
- Compact only content whose loss you have evaluated. A summary is derived from its source, not a lossless copy of it; keep a pointer back to the source, and test it on decisions that depend on the detail it left out.
- When required evidence does not fit, fail explicitly.

Token counts depend on the model, so enforce the budget with the **tokenizer** (the code that splits text into tokens) or token estimator for the model you actually deploy, and leave a safety margin for estimation error.

## The code

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.01-token-and-context-economics) has two pieces, and every rate and token count in it is invented. The first computes cost per success for a "lean" policy that drops evidence and a "full" policy that admits it. The lean policy is cheaper per call and, because four of its ten tasks fail validation and go to a person, much more expensive per success. A second test removes those failures, and then the lean policy wins. That is the point: smaller wins only when the outcomes hold, and you find out by measuring.

The second piece is the admission check. Here `left` is the window minus the output reserve, and `items` are the candidates in priority order. Required items go first, and one that doesn't fit ends the request:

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

Optional items are admitted afterward while they fit, and the ones that don't are returned as `dropped` so the caller can log them. The tests assert that admitted items never exceed the space left after the reserve, required items always come first, drops are reported, a failed admission returns no partial context, and a policy with zero successes reports an error instead of dividing by zero.

The example does not call a model, count real tokens, or compact anything. It isolates the two decisions this post is about.

## Fit is not usefulness

Fitting in the window is one constraint. Being useful is another. Longer contexts add latency and memory on the servers running the model, and they raise the chance that the one paragraph that matters gets overlooked or lands in a poor position. Some serving stacks can reuse a prompt prefix that stays the same across calls, so keep stable instructions stable and at the front when yours does. Put high-value evidence where your evaluation shows the model actually uses it.

So the useful question is not "how much context can this model accept?" It is "what is the smallest evidence set that lets this task meet its outcome threshold, and what happens when that set does not fit?"

You answer it the same way you answer any engineering question: on representative tasks. Vary the number of retrieved items, the examples, the history, and the tool output. Track task success, unsupported claims, authorization violations, latency, and cost together. More context can help, hurt, or do nothing, and you only learn which by changing it and watching outcomes.

## Guidelines

1. **Report cost per successful outcome, not cost per call.** Count retries, escalations, and human review in the numerator.
2. **Split cost by task type and terminal outcome.** Don't let an overall average hide an expensive failure tail.
3. **Keep prices in versioned config and record the version with every cost observation.** Recompute old numbers from the version they used.
4. **Reserve output space before admitting context.** Test that the assembled prompt plus the reserve never exceeds the window.
5. **Fail explicitly when required evidence doesn't fit.** Test that no code path silently truncates it.
6. **Ship a smaller context policy only after it holds outcomes on representative tasks.** Compare success, unsupported claims, latency, and cost side by side.

Context isn't free, and neither is leaving it out. The cheapest system is the one that meets its reliability target at the lowest total cost, and only software that owns the budget and measures outcomes can tell you which one that is. Next in the [series](https://substack.com/@soypetetech), I'll follow the budget past the prompt into retrieval and tool calls, where the bill is paid in latency as well as money.
