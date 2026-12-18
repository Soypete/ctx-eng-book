---
title: Correct, Late, and Still Wrong
subtitle: Retrieval and tools spend both the task's deadline and the system's lifecycle budget, so reliability requires managing both.
module: ch14.02-retrieval-tool-and-latency-costs
mood: broken
scheduled: 2027-03-19
---

The logs say the assistant found the right answer. The customer saw a spinner, then "Something went wrong." Both are true.

Picture an invented support request: "Where is my order?" The assistant pulls the order record, searches the help center, re-sorts the hits with another model, and checks shipping. One search is slow. The re-sort waits, a retry fires, and the chat client gives up before the answer arrives. Correct answer. Empty audience.

A correct result delivered after its deadline is not reliable for a latency-sensitive task. I want retrieval and tools budgeted against both the task's deadline and the system's lifecycle cost. Saving time on a request does not erase the work needed to keep its evidence usable.

This is part of my [context engineering series](https://substack.com/@soypetetech). Context engineering is the work of deciding what information a model sees, where it comes from, and what the software around the model does with the result. The last post priced context per successful outcome instead of per token. This one adds the clock.

## Start with the deadline

**Retrieval** fetches evidence from your systems, such as an order database or help-center search. A **tool** is an application operation the model can ask to run, such as checking a shipment or issuing a refund.

Adding their durations doesn't tell you how long the customer waits. Independent retrievals can run concurrently. A shipping check chosen after reading the order record has to wait for that record. The **critical path** is the longest chain of dependent steps, and it determines response time. When the model chooses the next operation from an earlier result, that chain develops during the request. Keep those choices inside the same end-to-end deadline.

I want a trace that separates queue time, context assembly (building the model's input), retrieval, time to first token (the wait before the model starts responding), generation, tools, validation, and persistence. That tells me whether search is slow or whether search is waiting behind something else. Retrieval finishing on time still has to leave room for the answer.

Report p50, p95, and p99 by task class, such as order status or refunds: the times that 50, 95, and 99 percent of requests finish under. The average can look healthy while the slowest requests time out and retry. That's where the spinner lives.

## Decide what can be missing

A **dependency** is a retrieval or tool call the request waits on. Give each a deadline and an outcome policy before it fails:

- **Required:** stop without an answer if the evidence is unavailable. This is *failing closed*: don't guess.
- **Optional:** continue without it, recording what was omitted and why.
- **Deferrable:** do the work after the response, outside the critical path.

For the order-status request, the order record is required, help-center material is optional, and recommendations can wait. **Provenance** means the record of where the answer's evidence came from. It should include the gaps: "I didn't check the help center" is different from "The help center had nothing relevant."

These decisions also need an access check. The **retrieval boundary**, the code that turns a query into possible evidence, receives the caller, tenant (the customer organization), and policy version (the revision of the access rules). It must only consider evidence that caller is allowed to use.

![Required orders and optional help-center retrieval run in parallel after access inputs enter retrieval; late optional evidence is omitted with a recorded reason, and recommendations are deferred.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.02-retrieval-tool-and-latency-costs/diagram-1.png)

*Notice that missing optional evidence becomes a recorded gap; missing required evidence stops the answer.*

The diagram shows the policy decisions. The trace tells you whether the entire path, including the model and validation, actually meets the deadline.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.02-retrieval-tool-and-latency-costs) is a small runnable program with simulated sources. Its `Assemble` function runs independent sources concurrently. Inside each concurrent branch, it creates a source timeout from `ctx`, the request's context carrying its deadline and cancellation signal:

```go
			dctx, cancel := context.WithTimeout(ctx, d.Deadline)
			defer cancel()
			c, err := d.Fetch(dctx, req)
```

The source gets `dctx`, so its allowance remains bounded by the request's deadline. The simulated sources honor cancellation; this example does not establish a browser-to-server deadline protocol.

After the branches finish, `Assemble` applies the policies. Here `d` is the dependency, `r` its result, and `a` the assembled evidence and recorded gaps:

```go
		switch {
		case d.Policy == Deferrable:
			a.Deferred = append(a.Deferred, d.Name) // scheduled after the response
		case r.err == nil:
			a.Context = append(a.Context, r.cands...)
		case d.Policy == Required:
			// No safe answer without it: fail closed, don't guess.
			return Assembly{}, fmt.Errorf("%w: %s: %v", ErrRequiredUnavailable, d.Name, r.err)
		default: // Optional: omit, but keep the reason as provenance
			a.Omitted = append(a.Omitted, Omission{d.Name, r.err.Error()})
		}
```

Tests cover optional omissions, required failures, request deadlines capping source deadlines, concurrent retrieval, and deferred work staying off the response path. The program records deferred work; it doesn't execute a background job. It also doesn't call a model, so the omission record demonstrates what the application can pass along, not proof that an answer admits the gap.

## Pay for usable evidence

Authorization is part of this budget. **Candidates** are the possible results retrieval considers. Filtering forbidden candidates after ranking can reveal their existence through counts, score gaps, rank shifts, or cache behavior. Authorize before generating or ranking candidates, and measure that work inside retrieval's latency.

The example's `CacheKey` includes caller, tenant, and policy version, and tests distinguish tenants and policy revisions. That demonstrates access separation in the key. It does not implement cache invalidation when an order changes or an article is deleted. A fast cached result still carries freshness and deletion obligations; changing the policy version doesn't resolve those for you.

This is why I price retrieval as a lifecycle. **Chunking** splits documents into searchable pieces; embedding or indexing makes those pieces searchable; **reranking** re-scores candidates before selecting evidence. Parsing, duplicate removal, storage, refresh, deletion propagation, and fetching the original source also belong on the bill.

Make that bill actionable: when comparing retrieval configurations, include the work to refresh evidence and propagate deletions, alongside the query work. Track cache age and degraded-source decisions—the records of sources omitted or otherwise unavailable—with cost and latency per successful completed task. A faster lookup alone doesn't settle whether the change helped.

Use **judged tasks**, questions with assessed answers, to compare configurations. Measure candidate recall (whether relevant evidence was found), final context precision (how much selected evidence was relevant), answer outcome, latency, and cost. Vary chunking, filters, candidate count, and reranking. Smaller chunks aren't automatically better, and `top_k`, the number of results returned, isn't a reliability policy. Keep extra evidence when it improves the answer the task needs; cutting it can buy unsupported answers and retries.

## Price the failure, too

Tool cost includes execution, plus the probability of retry multiplied by retry cost, plus the probability of failure multiplied by recovery cost, plus expected loss from side effects. A refund can therefore matter more than a collection of cheap reads. Counting calls misses the recovery bill.

Return structured results with defined fields and bounded sizes. Put pagination, field selection, time ranges, and maximum result sizes in the tool contract. Budget bytes, wall time, and effects alongside calls.

The same accounting applies to speedups. Batching can delay individual requests or combine different access scopes. Caching adds freshness and invalidation work. Running more branches concurrently adds load and opportunities for partial failure. Measure the resulting tail latency and cost per successful outcome before calling any of them a win.

## Guidelines

1. **Trace the stages and budget the full critical path.** Include model generation, validation, and persistence in the end-to-end deadline.
2. **Give every dependency a deadline and a policy.** Test required failure, optional omission with a reason, and deferral outside the response path.
3. **Report p50, p95, and p99 by task class.** Check the slow requests as well as the average.
4. **Authorize before generating or ranking candidates.** Include caller, tenant, and policy version in retrieval and cache keys; check freshness and deletion handling separately.
5. **Compare retrieval changes on judged tasks.** Measure evidence quality, answer outcome, latency, and lifecycle cost together.
6. **Track failures and gaps alongside successful outcomes.** Record cache age, concurrent branch count, retry category, and degraded-source decisions; include recovery and side effects in tool budgets.

I want the answer to arrive while it still matters, with the evidence it needs and an honest record of what was missing. Optimize the critical path without deleting evidence required for a safe answer. Next in the [series](https://substack.com/@soypetetech), I'll look at what happens when one call isn't enough: one-shot answers, loops, and handing parts of a task to separate model calls, and why every extra attempt has to earn its cost by measurably reducing failures.
