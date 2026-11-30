---
title: Correct, Late, and Still Wrong
module: ch14.02-retrieval-tool-and-latency-costs
scheduled: 2027-03-19
mood: broken
---

The logs say the assistant found the right answer. The customer saw a spinner, then "Something went wrong." Both are true.

Here is the invented version I keep running into. A support assistant answers "Where is my order?" by pulling the order record, searching the help center, re-sorting the hits with a second model, and calling a shipping tool. Most days that takes well under a second. On a bad day, one search is slow, the re-sort waits for it, a retry fires, and the chat client gives up before the model writes a word. The answer was correct. It was also useless, because nobody was there to read it.

A correct result delivered after its deadline is not reliable for a latency-sensitive task. That is the argument of this post: retrieval and tools spend two budgets at once, the task's deadline and the system's lifecycle cost, and you have to manage both on purpose.

This is part of my [context engineering series](https://substack.com/@soypetetech). Context engineering is the work of deciding what information a model sees, where it comes from, and what the software around the model does with the result. The last post priced context per successful outcome instead of per token. This one adds the clock.

## Budget the critical path, not the sum

**Retrieval** is the step that fetches evidence for the model from your own systems: a database query, a search index, a vector store. A **tool** is an application operation the model can ask to run, like checking a shipment or issuing a refund. Both sit between the user's request and the model's answer, so both spend the user's patience.

The obvious way to budget latency is to add up every component. That is wrong in both directions. Independent retrievals can run concurrently, so the order lookup and the help-center search cost only the slower of the two. A tool the model chooses after reading the order record cannot start until that record arrives. The **critical path** is the longest chain of steps that have to happen one after another, and that chain sets your response time.

You can only find it if your traces separate the stages: queue time, context assembly (building the model's input from instructions and evidence), retrieval, the model's time to first token (how long before it starts answering), generation, tool calls, validation, and persistence. "The request took 3.2 seconds" tells you nothing about what to fix.

Then give each **dependency**, every retrieval or tool call the request waits on, a deadline and decide, before the incident, what happens when it misses:

- **Required**: no safe answer without it. Fail closed: stop and say so rather than guess.
- **Optional**: useful but not necessary. Omit it, and record that you omitted it and why.
- **Deferrable**: nice to have later. Run it after the response, off the critical path.

![A request with a deadline crosses a retrieval boundary that knows the caller, tenant, and policy version. Required and optional sources run in parallel; a late optional source is omitted with a reason; recommendations run after the response.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.02-retrieval-tool-and-latency-costs/diagram-1.png)

*Notice that a late optional source still reaches the decision, as a recorded omission, and only missing required evidence fails the request.*

## The average is lying to you

Report latency by task class (order status, refunds, and so on) at p50, p95, and p99: the times that 50, 95, and 99 percent of requests finish under. Averages hide the tail, and the tail is where timeouts and retries pile up.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.02-retrieval-tool-and-latency-costs), a small runnable program I'll come back to below, includes 97 invented requests that take 400 ms and 3 that take 4 seconds. The mean is 508 ms, comfortably under a 2-second deadline. The p99 is 4 seconds. Three of those hundred customers saw the spinner, and the dashboard average says everything is fine.

The usual fixes have bills attached. Batching can delay an individual request, and it can mix data from callers with different permissions in one call. A cache brings invalidation, freshness, tenancy, and policy-version obligations. Parallel fan-out cuts wall-clock time while adding load and more ways for part of the request to fail. None of that means avoid them. It means measure the tail after you add them.

## Authorize inside the retrieval boundary

One shortcut deserves its own section, because it looks like a latency win. Retrieve broadly, rank everything, then filter out what the caller isn't allowed to see. It's simple, caches well, and leaks.

Filtering after ranking can reveal that forbidden results exist: through result counts, gaps in scores, ranks that shift between users, or a cache hit that should have been a miss. Authorization belongs before **candidates**, the results retrieval considers for the answer, are generated or ranked. The **retrieval boundary**, the code that turns a query into candidates, should take the caller, the tenant, and the policy version (which revision of the access rules is in force) as inputs and return only candidates that caller was allowed to have considered.

That makes authorization part of your latency budget and part of your cache key. In the example, `CacheKey` includes all three, and a test fails if two tenants, or two policy versions, ever share an entry.

## Retrieval cost starts before the query

Retrieval is a lifecycle, not a lookup. Its cost begins with parsing, chunking (splitting documents into searchable pieces), embedding or indexing, duplicate removal, and storage, and it continues through refresh, deletion propagation, candidate generation, reranking (re-scoring candidates with a slower, more careful model), and fetching the canonical source when a snippet isn't enough.

Two common knobs don't settle anything by themselves. Smaller chunks do not always improve precision. And `top_k`, the fixed number of results a search returns, is a setting, not a reliability policy. Tune retrieval against judged tasks, meaning a set of real questions with known good answers. Vary chunking, filters, candidate count, and reranking, and compare recall, precision of the final context, answer outcome, latency, and cost. Extra candidates are waste only when they fail to improve a required outcome. Too few candidates are expensive when they produce unsupported answers or retries.

## Price the tool call's failures, too

A tool call can spend API credits, database capacity, bandwidth, model tokens, and a human's attention. Its expected cost also includes what happens when it goes wrong:

```text
expected_tool_cost = execution_cost
                   + retry_probability * retry_cost
                   + failure_probability * recovery_cost
                   + expected_side_effect_loss
```

That's why a budget that counts tool calls misses the point. In the example, ten reads with a small retry rate cost 10.5 invented units. One refund call with the same execution cost, a small chance of needing manual recovery, and some expected loss from wrong side effects costs 25. Budget calls, bytes, wall time, and effects, not just the number of calls.

Make tools cheaper to call by making their results bounded. Return typed results instead of raw logs or whole documents, and put pagination, field selection, time ranges, and maximum result sizes in the tool's contract, so a slow or huge response is the caller's decision, not a surprise.

## The deadline in code

The companion example runs independent sources concurrently, each under its own deadline nested inside the request's deadline. The sources are fakes that sleep; nothing calls a model. After every branch returns or times out, `Assemble` applies each dependency's policy:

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

**Provenance** is the record of where context came from. Here it includes what was left out. The answer can say "I didn't check the help center," which is a very different answer from one that pretends there was nothing to find.

The tests check that a slow optional source is omitted with a reason, a slow required source fails the request, the request deadline caps a generous per-source deadline, three 150 ms sources finish in roughly 150 ms instead of 450, deferred work never runs on the critical path, and the cache key changes with tenant and policy version.

## Guidelines

1. **Trace stages, then budget the critical path.** Separate queue, assembly, retrieval, time to first token, generation, tools, validation, and persistence before you set a latency target.
2. **Give every dependency a deadline and a policy.** Required fails closed, optional is omitted with a recorded reason, deferrable runs after the response.
3. **Alert on p95 and p99 by task class, not the mean.** A healthy average can sit on top of a failing tail.
4. **Authorize before you rank.** Pass caller, tenant, and policy version into retrieval, and include them in every cache key.
5. **Tune retrieval against judged tasks.** Change chunking, filters, candidate count, or reranking only when outcome, latency, and cost all say so.
6. **Price tool calls with their failures.** Budget retries, recovery, side effects, bytes, and wall time, and cap result sizes in the tool contract.

Optimize the critical path, but don't optimize away the evidence a safe answer needs. Next in the [series](https://substack.com/@soypetetech), I'll look at what happens when one call isn't enough: one-shot answers, loops, and handing parts of a task to separate model calls, and why every extra attempt has to earn its cost by measurably reducing failures.
