---
title: The Best Match Was the Old Policy
module: ch09.04-ranking-reranking-and-query-planning
scheduled: 2027-01-27
mood: confused
---

A customer asks a support assistant whether their annual plan can still be refunded. The assistant says yes, within 30 days. The refund policy changed to 14 days last quarter.

Nothing crashed. The search step returned the old policy first because it matched the customer's words better than the new one did. A second, more careful scoring pass agreed. The model wrote a fluent, confident answer from the top result. Every stage did its job, and the answer was still wrong. (This example is invented, and so are the numbers, but the shape is common.)

My argument: "relevant" and "right" are different questions. Ranking answers the first. A query plan has to answer the second before ranking starts.

## Ranking measures similarity, not authority

Some vocabulary first, because this post leans on it.

A **retriever** is the component that searches a store and returns a ranked list of **candidates**: chunks of text, rows, or graph paths that might be useful evidence. **Lexical** retrievers (BM25 is the common one) match words. **Dense** retrievers compare embeddings, numeric vectors that put similar meanings close together. A **reranker** is a second, more expensive model that reads the question and each candidate together and scores how well they match. A cross-encoder is one common kind. A typical pipeline runs cheap retrievers to get a wide net, then spends the reranker's budget on a shorter list.

Last time in this [context engineering series](https://substack.com/@soypetetech) I wrote about graph and hybrid retrieval: running more than one kind of retriever and merging (fusing) their lists into one. This post is about what happens after the merge, when you have to decide which candidates the model actually sees.

Here's the problem. Every one of those stages answers "how similar is this text to the question?" The superseded policy is extremely similar to a question about refunds. It was written to be. Neither BM25, nor cosine similarity (the usual way dense retrievers measure closeness), nor a cross-encoder knows that a newer document replaced it, that the team wiki isn't the source of truth for billing, or that this user isn't allowed to see the enterprise contract terms.

Retrieval quality depends on the task. A policy answer needs authoritative, currently effective evidence. Incident discovery may care more about not missing anything. A destructive action needs required facts and authorization, not a plausible top-ranked passage. A score can't tell those tasks apart. Something else has to.

## Declare the plan before you rank

That something is a **query plan**: a small, inspectable contract, declared before any retriever runs, that says what "right" means for this task. A plan should declare:

- **Required slots**: the facts the task cannot proceed without, such as `refund_policy` for a refund question.
- **Eligible sources**: which stores may answer, given the task and the **principal** (the user or service the request runs on behalf of).
- **Filters and freshness**: what makes a candidate current enough to use.
- **Budgets**: a deadline, how many candidates each stage may handle, and how much of the model's context window (the text it sees in one request) evidence may take.
- **Stop conditions**: what to do when a required slot stays empty.

The model can help interpret an ambiguous request. It shouldn't own the plan. Authority and source scope are application policy, and they belong in code where you can test them.

![A task becomes a query plan; retrievers produce candidates; ineligible candidates are dropped before ranking; eligible ones are fused and reranked; the plan stops if a required slot is empty.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.04-ranking-reranking-and-query-planning/diagram-1.png)

*Notice where the "Eligible?" check sits: before fusion and reranking, so a stale or unauthorized document never gets the chance to win on score.*

## Keep each stage visible

Treat the pipeline as three stages with three different jobs. Retrievers generate candidates and are tuned for cheap recall. The reranker spends more compute on a smaller set to put the best ones on top. Final selection fills context slots within a token budget.

Two rules keep those stages honest.

**Don't compare raw scores across retrievers.** A BM25 score, a cosine similarity, and a graph path cost aren't on the same scale. Adding them is arithmetic on different units. **Reciprocal rank fusion (RRF)** sidesteps this by combining positions instead: each candidate earns `1 / (k + rank)` from every list it appears in, where `k` is a tuning constant. It's a reasonable baseline, not a law of nature.

**Keep the lineage.** Record each candidate's rank in every retriever, the fused order before reranking, and the order after. When quality drops next month, you want to know whether a retriever stopped finding the document or the reranker started burying it. Without the pre- and post-rerank lists you're guessing.

Deduplication, freshness, authority, and diversity are part of the plan, not polish at the end. Five near-duplicate chunks of one page can crowd out the independent source you needed. A highly relevant obsolete policy should lose to the current one every time. And diversity helps when the task wants several perspectives, but it hurts a precise lookup.

## A judge's preference is not a verification

There's a tempting shortcut here: have an LLM judge compare candidates two at a time and keep the winners. Pairwise comparison is useful when absolute scores are poorly calibrated. A statistical model called Bradley–Terry can turn a modest set of "A beat B" judgments into a strength estimate for each candidate.

Use that to decide what deserves a closer look. Don't use it to decide what gets into the context. Winning a comparison doesn't make a candidate correct, authoritative, or better on every dimension. A document can be fresher but less authoritative, or more diverse but less directly on point. Pairwise ranking tells you what to inspect. Deterministic checks tell you what's allowed to survive.

## The gate in code

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.04-ranking-reranking-and-query-planning) rebuilds the refund failure with an invented corpus. Lexical and dense retrievers both rank the superseded 2023 policy first. With no plan, a word-overlap reranker (standing in for a cross-encoder) also picks it. With the plan, this check runs on every candidate before fusion (`p` is the plan, `c` is one candidate):

```go
// Application policy decides eligibility. A score never gets a vote here.
func eligible(p Plan, c Candidate) bool {
	if !p.Sources[c.Source] || c.SupersededBy != "" {
		return false
	}
	for _, s := range p.Required {
		if c.Slot == s && !c.Authoritative {
			return false // required facts come only from the owning source
		}
	}
	return true
}
```

The old policy and the team-wiki note never enter the ranking, so the current policy is selected. The tests also cover the unhappy paths. If no current policy exists, the plan returns `insufficient` with no context rather than handing the model the best remaining match. If the reranker times out, it falls back to the fused order and records that it did. And each selected candidate keeps its rank from every retriever.

The example models freshness as a single "superseded by" field and the reranker as word overlap. Real systems need effective dates, authority metadata, near-duplicate handling, and deadlines. The point it proves is narrow on purpose: eligibility and stop conditions are code paths you can test, not hopes about what scores will do.

## Plan for failure and budget

One deadline governs the whole plan. Required sources can stop the answer. Optional sources can degrade under a policy you declared ahead of time. Reserve context space for instructions, structured state, evidence, and the model's output, so the largest retriever can't eat the window.

Then try to break it. Test routing errors, empty results, stale indexes, contradictory authorities, reranker outages, floods of duplicates, documents with embedded instructions that try to steer the model, and budget pressure. Compare the planner with simple baselines, and ship the cheapest setup that clears your bar. Maybe the reranker earns its latency for your task. Maybe it doesn't. Measure selection accuracy, whether required slots were filled, ranking quality, latency, cost, and task outcome.

## Guidelines

1. **Declare required slots and eligible sources before retrieval runs.** Write a test where a required slot is empty and assert the system stops instead of answering.
2. **Filter for authority and freshness before you rank.** Assert that a superseded document never appears in the fused list, even when it's the closest match.
3. **Fuse by rank, not raw score.** Never add BM25, cosine, and graph scores together.
4. **Log the lineage.** Keep per-retriever ranks and the pre- and post-rerank lists for every request.
5. **Give the reranker a declared fallback.** Test an outage and check that the system uses the baseline order and records the fallback.
6. **Use pairwise judges to allocate attention, not to admit context.** A judge's winner still passes the same eligibility checks.

Reliable retrieval doesn't use every primitive. It knows why each candidate is eligible, how it was ranked, and when missing evidence means stop. Next in the [series](https://substack.com/@soypetetech), I'll get into measuring that boundary with context precision and context recall, and why no single equation captures retrieval quality.
