---
title: Price the Assertion, Not the Call
subtitle: Compare extraction methods by the lifecycle cost of facts that meet the same output contract.
module: ch14.06-ner-vs-llm-extraction-costs
mood: professor
scheduled: 2027-03-29
---

The cheaper extraction call can leave you with the more expensive cleanup. If its output lacks evidence, fails your schema, or needs someone to untangle what it means, the invoice has only started.

I keep coming back to the same question: what are we actually buying? “Train a model” and “just prompt it” are implementation choices. Neither tells me whether the result is usable.

The previous post in my [context engineering series](https://substack.com/@soypetetech) argued that context efficiency means comparing costs within the task’s constraints; extraction makes that argument concrete.

My unit of comparison is an **accepted assertion**: an extracted fact that passes the required schema and evidence checks, plus any required review. Price the work of getting it there and maintaining it afterward. A call is just one step.

## Agree on what counts

**Information extraction** turns unstructured text into structured records. **Named entity recognition (NER)** handles a narrower job: finding text spans and labeling their types. A **large language model (LLM)** can be prompted to produce extraction records, but that does not automatically make its output equivalent to a NER tagger’s output.

Consider this invented sentence: “Acme previously supplied Globex.” A tagger might identify Acme and Globex as organizations. A relation extractor has another job: record who supplied whom and preserve “previously.” Drop that word and you have changed the fact.

I call the required output the **assertion contract**. It defines which entities, relations, qualifiers, evidence, and schema a result must contain to count. **Provenance** means the source document and text span supporting the assertion.

For that sentence, here is the difference in records:

| Output | What it must preserve |
| --- | --- |
| Organization spans | “Acme” and “Globex,” their positions in the text, and their organization labels |
| Supplier assertion | Acme as supplier, Globex as recipient, the past-time qualification, and the supporting document and span |

If identity resolution is required, the second output also needs to establish which Acme the document means. Labeling a name does not answer that question.

A span-only tagger and a pipeline producing qualified relations with evidence are doing different work. Comparing their call prices is like comparing a ruler with a surveyor. Write the contract first, then compare methods that can meet it.

## Follow the assertion through its lifecycle

A **trained extractor**, learned from labeled examples, may need annotation guidelines, labels, training, deployment, monitoring, and retraining. A prompted LLM pipeline may need prompt and schema design, demonstrations, calls, validation, review, and repeated evaluation when the model changes. Rules need development and maintenance too. Nobody gets the free option.

After extraction, validate the schema and evidence. Route results requiring judgment to review. A method may also **abstain**, meaning it declines to produce an answer. Neither an invalid result nor an abstention is an accepted assertion, but the work already spent still costs money.

![Extraction flows from an assertion contract through development, validation, and review to accepted assertions, with monitoring feeding back into development and failures adding recovery costs.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.06-ner-vs-llm-extraction-costs/diagram-1.png)

*Notice that acceptance comes after evidence checks and review, while monitoring sends the work back around the loop.*

“Accepted” describes a decision under those checks; it is not a guarantee of permanent correctness. Keep quality and expected error costs visible alongside the acceptance count. Otherwise, loosening the checks can make a method appear cheaper simply by letting more bad results through.

The **horizon** is the period your decision must pay for, including document volume and expected schema or document-distribution changes. Over that horizon, add development, annotation, inference, validation and review, error and recovery, and maintenance and migration. Divide that total by accepted assertions under the shared contract.

That denominator matters. So does keeping the contract fixed.

## Put the accounting in code

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.06-ner-vs-llm-extraction-costs) is a decision model, not an extractor. It makes no model calls. Its candidates and prices are invented inputs for exercising the accounting, not measurements of NER or LLM performance.

In this excerpt, `c` is a candidate method and `h` is the horizon. `AcceptRate` is the share of processed items that become accepted assertions in this simplified model. `ReviewRate` is the share routed to review; `ErrorRate` is the share of accepted assertions later found wrong. `ChangeCost` covers absorbing a schema or distribution change, including reprocessing history.

```go
// TotalCost prices the whole lifecycle over a horizon.
func (c Candidate) TotalCost(h Horizon) float64 {
	accepted := h.Volume * c.AcceptRate
	return c.Development + c.Annotation +
		h.Volume*c.InferencePerItem +
		h.Volume*c.ReviewRate*c.ReviewPerItem +
		accepted*c.ErrorRate*c.ErrorPerItem +
		h.Changes*c.ChangeCost
}
```

The program’s `Rank` function orders candidates by cost per accepted assertion and rejects candidates with different contracts. That is the comparison I want enforced before anyone starts debating prices.

One edge case is worth copying if you reuse it: when no assertions are accepted, `PerAccepted` treats the unit cost as undefined and `Rank` puts that candidate last. Zero accepted output is not free usable output, and a ranking that returns zero for it would crown the method that produced nothing.

The example’s tests check arithmetic under invented assumptions. They do not establish which method will win on your documents. There is no universal break-even volume: prices, batching, document length, label stability, review rates, error consequences, and frequency of change all affect the answer.

## Get the inputs from your documents

Start with the downstream decision. If you need supplier relations, label the required supplier, recipient, qualification, time, and supporting evidence in documents representative of production. Save that evaluation set with a version so comparisons refer to the same material and expected outputs.

Run each candidate against it. Count what passes the contract and what requires review, and measure the work that review takes. Those observations supply the acceptance and review inputs; the method’s name does not. Include the work of producing the evaluation labels in the accounting too.

Measure relation direction and evidence quality, not just whether the output parses. For a span-labeling contract, measure span and type quality instead. Alongside those checks, record schema validity, abstention, review burden, latency, and cost per accepted assertion. Break results out by document type, language, length, and rare class. An average is not a substitute for checking the documents your system must handle.

Confidence can help route review only after you check whether higher scores actually predict correctness on that evaluation data, including those slices. A score cannot replace checking the evidence.

Compare trained, prompted, rule-based, and combined approaches using the same hardware basis or fully loaded service cost. A prompted LLM may shorten prototyping or accommodate changing labels; a trained extractor may offer better throughput or quality on stable documents. Those are possibilities to evaluate, not properties to assume.

## Budget for doing it again

Changing a prompt still requires regression testing—checking that previously working cases still work—and historical reprocessing. When the schema changes, price the historical documents you must process again as part of the change cost. Editing the configuration is not the whole migration.

A stable schema can spread labeling and training costs over more output. But the documents can still change: that is distribution drift, and monitoring and maintenance remain necessary. Hosted language-model behavior can also change unless versions are pinned; model changes require renewed evaluation.

For each assertion, preserve its raw source evidence and the extraction version that produced it. Concretely, keep the source document reference, supporting span, and extraction version with the relation and its qualifiers. That makes the contract inspectable and gives you the evidence needed to rebuild derived data after a method changes. Provenance earns its storage when yesterday’s extraction needs to be reconsidered.

## Guidelines

1. **Write the assertion contract before comparing prices.** Reject comparisons between span labels and richer relation records.
2. **Report lifecycle cost per accepted assertion alongside quality.** Exclude invalid outputs and abstentions from acceptance, and never rank zero accepted output as free.
3. **State volume and expected changes for every estimate.** Include historical reprocessing in the change budget.
4. **Measure acceptance, review, quality, and latency on one versioned production evaluation set.** Inspect document-type, language, length, and rare-class slices.
5. **Check confidence against correctness before routing review with it.** Keep schema and evidence validation in the path.
6. **Preserve raw evidence and extraction versions.** Verify that you can rebuild derived data when the method changes.

I want the least expensive method that meets the assertion contract at the lowest expected lifecycle and error cost. That answer has to come from the task’s data. Next in the [series](https://substack.com/@soypetetech): routing each kind of assertion to the cheapest method that is safe for it.
