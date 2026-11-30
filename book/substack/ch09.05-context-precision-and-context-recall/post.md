---
title: Recall Needs a Denominator
subtitle: Measure which relevant evidence survives prompt assembly against a bounded judged set.
module: ch09.05-context-precision-and-context-recall
mood: professor
scheduled: 2027-01-29
---

The search step found the policy exception. The code building the prompt dropped it. The model answered without it, while the retrieval dashboard stayed green.

Last time, the failure was search ranking an obsolete policy first. This time search did its job, and the loss happened after it. That is the failure I want to catch. Removing evidence to fit a prompt can delete the clause that changes the answer. A search metric cannot tell you what survived that cut.

I want measurements at each **boundary**: a point in the pipeline where we can inspect what passed through. What search returned, what entered the prompt, and what supported the answer are different things. Giving them a shared dashboard doesn't make them the same measurement.

## First, define what counts

**Retrieval** finds candidate documents or passages for a task. **Precision** is the share of retrieved items judged relevant. **Recall** is the share of relevant items in a judged set that retrieval found.

A **relevance judgment** labels whether an item matters for the task. A **judged set** supplies the evidence against which we score the results. These definitions need labels, not confidence in the search system.

```text
precision = relevant retrieved items / retrieved items
recall    = relevant retrieved items / relevant items in the judged corpus
```

Neither number tells us whether a source is true or an answer is correct. Those require their own judgments.

Precision lets you inspect what came back. Recall asks what should have come back, including what you missed. For open-ended relevance, that denominator is unknowable. Nobody has read your whole wiki. I certainly haven't.

So bound the question. Use a judged corpus, known questions with required evidence, or candidates pooled from multiple retrieval systems and reviewed together. For a policy question, reviewers can identify the clauses needed to support an answer. For exploratory research, recall remains an estimate; label it that way.

To start, choose representative tasks and have reviewers identify their required evidence in a particular source snapshot. Choose an **evidence unit** they can judge consistently: a passage, structured field, graph path, or context block. Retain how often reviewers agree. Token-level judgments sound precise but are expensive and ambiguous to label.

If you have no judged set, you have no recall number. Not zero, not one. No number.

## Score what survives assembly

The **context assembler** is the code that builds the model's prompt from retrieved candidates. It can expand passages, remove duplicates, rerank candidates—score them again to change their order—and truncate the result to a token budget. Tokens are the text units counted against the model's input limit.

Every transformation can change the evidence available to the model. Search can find a necessary exception and assembly can still discard it.

I use **context precision** here for the fraction of included evidence units judged useful to the task. **Context recall** here means recall measured over the evidence finally included, against the same bounded judged set used for retrieval.

```text
context precision = useful included evidence units / included evidence units
context recall    = relevant included evidence units / relevant units in the judged set
```

These are the definitions for this evaluation, not a claim that every tool uses these names identically. Report the numerator and denominator alongside the ratio. Keep the boundary visible, too: a retrieval score and an included-evidence score answer different questions.

Even when all required evidence arrives, we still need to check whether the answer's claims are supported by that evidence and whether the task succeeded. Evidence delivery is necessary to diagnose; it is not an answer-quality guarantee.

![Judged evidence supplies the reference set for scoring retrieved candidates and assembled context, while answer support and task outcomes feed a separate diagnosis path.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.05-context-precision-and-context-recall/diagram-1.png)

*Follow the arrow from Assembly to Precision and recall: that is where evidence lost to truncation becomes visible.*

## Make the boundary executable

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.05-context-precision-and-context-recall) runs an invented refund-policy task through retrieval scoring and budgeted assembly. Run `go run .` from that directory. It calls no model or index; it isolates the evidence-delivery failure.

Here is its recall function. `Unit` represents an evidence unit with an ID; `judged` contains the relevant IDs, all marked true. `Score` retains the hit count and total rather than only a ratio.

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

The retrieved candidates contain the required policy clauses. The assembled context loses the exception. Calling this function on each collection exposes the loss without changing the judged set.

There is a deliberate distinction to notice in the full program: precision counts returned occurrences, including a repeated relevant passage; recall counts distinct relevant IDs. The `seen` check prevents repetition from claiming additional coverage. Those counting rules answer different questions, so don't read occurrence-based precision as a measure of unique evidence. Assembly removes duplicates before the included collection is scored.

The example is a small diagnostic, not a complete evaluation system. It doesn't label answer support or source freshness. That separation matters as much as the function.

## Keep the evidence behind the score

A reproducible result needs more than a percentage in a log. Record the judgment unit, cutoff, corpus snapshot, and task alongside it. The cutoff says how much of the ranked result list you scored.

I would organize the required records like this:

| Record | What to retain |
|---|---|
| Task and access | Task class and authenticated principal—the identity making the request |
| Evaluation scope | Judgment unit, cutoff, corpus, source, index, and policy versions |
| Expected evidence | Judged relevant evidence and required inputs |
| Retrieved evidence | Candidates from each retriever and results after combining and reranking them |
| Assembled evidence | Evidence included and excluded under the budget |
| Result | Model answer, claim-to-source support, and action outcome or policy stop |

Capture the included and excluded evidence at assembly, where that decision is observable. Preserve the source versions with the judgments so the score has an inspectable reference. A comparison needs to say which evidence universe it judged; “the policy docs” is not a snapshot.

Freshness and authorization need separate measurements. A stale index calls for a freshness-violation check. An unauthorized candidate calls for an authorization check and, where necessary, a policy stop. A relevant passage can still fail either check. Folding these outcomes into a weighted “context quality” score hides the distinction we need to debug.

## Start by breaking the budget

My first failure test would hide a required clause during assembly while keeping retrieval fixed. Confirm that retrieved recall holds steady and context recall falls. That tests the exact blind spot from the opening.

Then test stale indexes, unauthorized candidates, duplicates, and reranking failures at their respective boundaries. Verify that the measurements identify the affected boundary and that policy stops unsafe tasks. Split results by task class so a regression in policy questions cannot hide inside a global average.

Evaluate candidate selection under realistic token and latency budgets. Adding candidates may improve recall while reducing precision; removing them may save cost while deleting the exception. The trade depends on consequences and the model's ability to use the evidence supplied.

For high-consequence actions, put required authoritative state in **required slots**: declared inputs the task needs to proceed. Slot coverage asks whether those inputs were usable. It is separate from retrieval recall; a search input can be filled while its retriever misses relevant evidence. Required-slot checks give a runtime signal about declared inputs, not an unlabeled recall estimate.

## Guidelines

- **Specify the task, judgment unit, cutoff, and source snapshot** beside every score.
- **Refuse to report recall without a bounded judged set.** Preserve missing judgments as missing, rather than inventing a number.
- **Score retrieved and included evidence separately.** Record what assembly included and excluded.
- **Report counts and duplicate-handling rules.** Make clear whether a metric counts occurrences or distinct evidence.
- **Check freshness, authorization, and answer support separately.** Require authoritative inputs for high-consequence actions.
- **Hide a required clause during assembly and verify the expected score changes.** Review results by task class.

I want to know where the evidence disappeared before I tune the search again. A bounded judged set gives recall its denominator; scoring after assembly tells me whether the relevant evidence reached the model. Next in the [context engineering series](https://substack.com/@soypetetech), that evidence boundary leads into guardrails: validating model outputs and actions against governed constraints.
