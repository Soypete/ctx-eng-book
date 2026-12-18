---
title: The Best Match Was the Old Policy
subtitle: A relevance score cannot decide which policy is allowed to answer the question.
module: ch09.04-ranking-reranking-and-query-planning
mood: confused
scheduled: 2027-01-27
---

A customer asks a support assistant whether their annual plan can still be refunded. The assistant answers from the old policy. The current policy would have changed the answer.

Nothing crashed. In this invented example, the search step returned the obsolete document first because it matched the customer's words better. A second scoring pass agreed. The model wrote a fluent answer from the top result. Every stage did its job, and the answer was still wrong. Very professional failure, honestly.

My argument: relevance is not permission to use a document. Decide what counts as acceptable evidence before asking which result matches best.

## Define what can answer

A **retriever** searches a store and returns **candidates**: pieces of evidence that might answer the question. A lexical retriever matches words; a dense retriever compares numeric representations of meaning, called embeddings. A **reranker** takes a smaller candidate list and scores it again using richer interaction between the question and each document, or features specific to the task.

Those features can help order results. They don't replace application policy about authority. An obsolete refund policy can be an excellent match for a refund question. That is exactly what it was written for.

I want a **query plan**: an inspectable contract for retrieving evidence, rather than a database's execution plan. It declares what the task requires before retrieval runs. The useful boundary here is not another name for filtering. It is connecting eligibility to required evidence, the model's available space, and a decision to stop.

For a refund answer, that contract needs:

- A **required slot**, meaning a fact the answer cannot proceed without: `refund_policy`.
- Eligible sources and authority rules: which source owns that fact, and which sources the **principal**, the user or service making the request, may access.
- Filters and freshness requirements: evidence must be effective for the question being answered.
- A deadline and candidate limits, plus an evidence budget within the **context window**, the text the model can work with in a request.
- A stop condition: missing required evidence means insufficient information, not permission to use the closest remaining match.

The model can help interpret an ambiguous request. Application code owns source scope and authority. A policy answer needs current, authoritative evidence; incident discovery may prioritize finding more potentially useful material. The task determines the contract.

## Keep eligibility separate from ordering

When several retrievers return lists, **fusion** merges them into a shared ordering. The diagram shows an eligibility gate before that merge and before reranking. Final selection must still satisfy the required slots before evidence becomes model context.

![A query plan drives retrieval, an eligibility gate drops disallowed candidates before fusion and reranking, and missing required slots stop context assembly.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.04-ranking-reranking-and-query-planning/diagram-1.png)

*Notice that passing the ranking stages is not enough: the selected evidence must also fill the required slots.*

The gate is a policy boundary, not a claim that every filter must wait until retrieval finishes. I would evaluate filter placement against the same required-slot tests. If a bounded result list contains only obsolete policies, dropping them cannot recover a current policy outside that list. Check whether the filters and candidate budget let the required evidence reach selection before blaming the reranker. Keep any broader search within the plan's deadline and budget.

Eligible candidates still need ordering. Don't add raw scores from different retrievers: a word-match score and an embedding similarity score do not share a scale. Normalize them or combine ranks. **Reciprocal rank fusion** is one way to combine positions in the lists instead of raw scores; it is the baseline used in the linked example.

Keep **lineage**, the record of how evidence reached its position: per-retriever ranks, the fused order, and the order after reranking. That separates “the retriever didn't find it” from “the reranker buried it.” Near-duplicate passages also need attention because they can crowd out independent evidence. More variety helps only when the task needs different perspectives; a precise policy lookup still needs the owning source.

If you use a model judge to compare candidates in pairs, compare already-eligible candidates. Its preference can guide what deserves closer inspection; it does not verify authority or decide final admission.

## The gate in code

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.04-ranking-reranking-and-query-planning) makes the refund failure reproducible with an invented corpus and fixed retriever lists. Its reranker rewards word overlap; it is a stand-in, not evidence about a trained model's performance. Without the plan, the obsolete policy wins.

The example's plan requires `refund_policy`, allows named sources, and limits the number of selected candidates. This excerpt runs before fusion. Here `p` is that plan and `c` is a candidate:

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

`Source` identifies the store; `Slot` identifies the fact the candidate can supply. `Authoritative` says the source owns that fact, and `SupersededBy` names a replacement. The example assigns these fields by hand. The old policy fails the supersession check; the team-wiki note fails the authority check for the required slot.

That makes the dependency visible: the gate trusts its metadata. An empty `SupersededBy` field is not proof that someone checked for a replacement. My implementation requirement is to make ownership and freshness of those fields part of the evidence contract, rather than ask the relevance score to fill in missing governance. Test stale indexes and contradictory authorities as failures of that contract.

The access boundary matters too. This example checks source scope only. It does not authenticate a principal or enforce per-document access. Treating `p.Sources` as complete authorization would promise more than the code does. The real requirement is authorized evidence; this small example demonstrates only part of that requirement.

Likewise, the supersession field does not evaluate effective dates. Candidate count is not a complete context budget, and an error labeled “timeout” is not deadline enforcement. These are deliberate limits of the demonstration, not production guarantees.

## Test the answer boundary

From the example directory, run `go run .` to see the selection change and `go test .` to check the behavior. The useful evidence is a set of explicit expectations, not a claim that this reranker is better:

| Refund-question case | Required slot | Expected result |
| --- | --- | --- |
| Current and superseded policies are returned | `refund_policy` | Select the current policy; exclude the superseded policy before fusion. |
| Only the old policy, team note, and background are returned | `refund_policy` | Return `insufficient`, meaning no selected context and the required slot reported missing. |
| Reranker returns an error | `refund_policy` | Preserve the fused order, record the fallback, and still check the required slot. |

These cases test the policy boundary. They do not measure search quality against a live index. Compare a real planner with simple baselines on the same task judgments, including selection accuracy and required-slot satisfaction, then weigh latency and cost against task outcome.

One deadline should govern the whole plan. Required evidence can stop an answer; optional evidence can degrade under declared policy. Reserve context space for instructions, structured state, evidence, and output. A fallback ordering cannot excuse a missing required fact.

## Guidelines

1. **Declare required slots and eligible sources before retrieval.** Assert that an empty required slot stops the answer.
2. **Test the authority and freshness contract.** Include obsolete evidence, stale indexes, and conflicting authorities; verify which candidates survive.
3. **Check candidate coverage before tuning the reranker.** Verify that the current authoritative document reaches the eligible list under the configured filters and budget.
4. **Normalize scores or fuse ranks.** Preserve per-retriever ranks and the orders before and after reranking so regressions are traceable.
5. **Exercise the fallback and the stop condition together.** A reranker error may change ordering policy, but must not waive required evidence.
6. **Enforce the plan's deadline and context budget.** Test budget pressure while keeping room for instructions, state, and output.

I don't want a more convincing answer from the old policy. I want an inspectable reason each document is eligible, a record of how it was ordered, and a stop when the required evidence is missing. Next in the [context engineering series](https://substack.com/@soypetetech), I'll look at measuring which useful evidence reaches the model and which irrelevant evidence gets in with it, without pretending a single equation captures retrieval quality.
