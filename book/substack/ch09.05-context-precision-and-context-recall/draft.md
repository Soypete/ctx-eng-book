---
title: Recall Needs a Denominator
module: ch09.05-context-precision-and-context-recall
scheduled: 2027-01-29
mood: professor
---

The retriever found both clauses. The model still told the customer no.

Here is the invented case. A customer asks whether they can get a refund 45 days after purchase. The refund policy has a 30-day window and an exception for annual plans. The search step returned both clauses, so the retrieval dashboard is green. Then the code that builds the prompt hit its token limit, kept a FAQ intro and a shipping policy that ranked higher, and dropped the exception. The model answered from what it was given.

Every retrieval metric on that dashboard was true. None of them measured the thing that broke.

This is part of my [context engineering series](https://substack.com/@soypetetech). Last time I wrote about query planning: deciding what "right" means for a task before you rank candidates and rerank them (re-score the top few with a slower, more careful model). This post is about the other half of that loop: once you have a plan, how do you measure whether the evidence actually arrived?

My argument: precision and recall are only meaningful when you say what was judged, against what bounded set, at which boundary. A **boundary** here is a point in the pipeline where you can inspect what passed through: what search returned, what went into the prompt, what the model answered. Measure each boundary separately, and don't collapse them into one "context quality" score.

## Precision and recall need someone to say "relevant"

Quick refresher, because the definitions carry the whole argument. **Retrieval** is the step that finds candidate documents or passages for a task. **Precision** is the share of what you retrieved that was relevant. **Recall** is the share of the relevant material that you retrieved.

```text
precision = relevant retrieved items / retrieved items
recall    = relevant retrieved items / relevant items in the judged set
```

Both numbers need a **relevance judgment**: a person (or a labeling process you trust) deciding which items actually matter for this task. Neither number tells you whether the data is true, whether a tool call was appropriate, or whether the final answer was correct. They measure exactly one thing: did the relevant material show up?

When order matters, use ranking metrics such as precision at *k* (precision over the top *k* results), recall at *k*, mean reciprocal rank (how high the first relevant result lands), or nDCG (which also rewards putting the most relevant results first). Whichever you pick, write down four things: the judgment unit, the cutoff, the corpus snapshot, and the task. A metric without those details can't be reproduced, and a metric you can't reproduce can't be compared release to release.

## Recall needs a bounded world

Precision is the easy one. You can always look at what you returned and judge it.

Recall is harder, because its denominator is "every relevant item that exists." For open-ended relevance, that number is unknowable. Nobody has read the whole internet, or even your whole Confluence.

So you bound it. Estimate recall against a judged corpus, a set of known questions with known required evidence, or the pooled candidates from several retrieval systems plus human review. For a policy question, reviewers can name the clauses an answer needs. For a dependency question, a snapshot of the source can list the expected paths. For exploratory research, recall stays an estimate, and you should report it as one.

If you have no judged set, you have no recall number. Not zero, not one. No number.

## Measure what the model saw, not just what search found

Between the retriever and the model sits the **context assembler**: the code that takes ranked candidates and builds what actually goes into the prompt. It expands chunks, removes duplicates, reranks, and truncates to a token budget. Every one of those steps can change quality after retrieval is done.

In the refund example, retrieval recall was perfect. Recall over the *included* evidence was half. Both numbers are correct. They describe different boundaries.

That is why I use a second view, which I call **context precision**: the share of the evidence that made it into the prompt that reviewers judged useful for the task.

```text
context precision = useful included evidence units / included evidence units
```

An **evidence unit** is whatever you can judge consistently: a passage, a structured field, a graph path, a context block. Token-level precision sounds exact, but it's expensive and ambiguous to label. Pick a unit your reviewers agree on, track how often they agree, and report the numerator and denominator, not only the ratio.

To be clear, context precision is a view I find useful, not an established universal metric. Don't fold it into a weighted "context quality" score. Retrieval, authorization, freshness, source truth, tool selection, model use, and task success are different boundaries. A dashboard can show them side by side without pretending their percentages add up.

![The evaluation boundary: judged evidence and retriever candidates feed precision and recall at each boundary, while assembly feeds both the metrics and the model's answer.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.05-context-precision-and-context-recall/diagram-1.png)

*Notice that metrics take input from both the retriever and the assembler: measure before and after assembly, or truncation stays invisible.*

## Make the boundary executable

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.05-context-precision-and-context-recall) scores the invented refund task twice: once on the ranked candidates, once on what a budgeted assembler kept. It calls no model and no index. Here is the recall function. `judged` is the reviewers' set of relevant unit IDs; `Score` keeps hits and total together.

```go
// No judged set means no denominator: refuse to report recall.
func Recall(units []Unit, judged map[string]bool) (Score, error) {
	if len(judged) == 0 {
		return Score{}, ErrNoJudgments
	}
	seen := map[string]bool{} // duplicates don't count twice
	s := Score{Total: len(judged)}
	for _, u := range units {
		if judged[u.ID] && !seen[u.ID] {
			seen[u.ID] = true
			s.Hits++
		}
	}
	return s, nil
}
```

Run it and you get:

```text
retrieved precision 3/5 = 0.60  recall 2/2 = 1.00
included  precision 1/3 = 0.33  recall 1/2 = 0.50
```

The tests assert that the retriever finds both clauses while the assembled context loses the exception, that a larger budget restores it, and that recall without judgments returns an error instead of a number. Notice the retrieved precision, too: a duplicate chunk from a second retriever counts as a "relevant" hit and makes search look better than it is.

## Pick the operating point on purpose

Adding candidates can raise recall and lower precision. Removing candidates saves tokens and may delete the one exception that mattered. The right trade depends on what's at stake and how well the model uses what you give it.

So evaluate the precision–recall tradeoff under the token and latency budgets you'll actually run with, and measure both the candidates retrieved and the evidence finally included.

For high-consequence actions, don't leave required state to relevance ranking at all. Treat it as a **required slot**: a declared input the task can't proceed without, filled from an authoritative source. Exploratory tasks can accept lower precision for broader recall. Neither rule is universal. Write it into the task's plan and test it.

Two more measurement traps. First, slot coverage and recall are different questions. A required search slot can be filled while the retriever behind it has poor recall. Second, an empty response is not a precision signal; it can come from the model, a policy stop, the network, or your application. Instrument those separately. A successful generation says nothing about whether the evidence supported it.

## Break it on purpose

Once each boundary has its own number, break things and check that the right number moves. Remove one retriever. Serve a stale index. Hide a required clause. Duplicate a high-ranking chunk. Inject a candidate the user isn't authorized to see. Force the reranker to time out. If the metrics can't tell you which boundary failed, they aren't diagnostic yet, and if an unsafe task doesn't stop, your policy isn't either.

The same setup answers the adoption question. Did graph expansion (following relationships to related records), dense retrieval (embedding similarity search), or reranking improve the target outcome enough to justify its cost and its new failure modes? Remove it and find out. That's **ablation**: take one component out and measure what changes. Track quality by task class, so a regression in refund questions doesn't hide inside a global average.

## Guidelines

1. **Write down the judgment unit, cutoff, corpus snapshot, and task** next to every precision or recall number.
2. **Refuse to report recall without a bounded judged set.** Return an error, not a guess.
3. **Measure after assembly, not only after retrieval.** Score the evidence the model actually received.
4. **Report numerator and denominator, not just the ratio.** Keep boundary metrics separate; never average them into one quality score.
5. **Put high-consequence required state in slots,** not in relevance-ranked context.
6. **Inject failures and ablate components,** and confirm the metric for the affected boundary is the one that moves.

Reliable retrieval isn't the highest similarity score or the biggest context window. It's a measured pipeline that delivers sufficient, authorized, current evidence within budget, and knows when it didn't. Next in the [series](https://substack.com/@soypetetech), I'll move from evidence to enforcement: guardrails, where each check lives, and what happens when a model's output or action fails it.
