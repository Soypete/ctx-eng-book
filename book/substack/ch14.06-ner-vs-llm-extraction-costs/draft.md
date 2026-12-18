---
title: Price the Assertion, Not the Call
module: ch14.06-ner-vs-llm-extraction-costs
scheduled: 2027-03-29
mood: professor
---

The slide has two bars. One extraction method costs two cents per document; the other costs a tenth of a cent. The decision looks finished before anyone asks what either method actually produced.

That slide is invented, but I have watched versions of that argument go both ways: "large language models (LLMs) are too expensive, train a model," and "training is a project, just prompt it." Both sides are comparing the price of a call. Neither is comparing what you are actually buying.

This post is part of my [context engineering series](https://substack.com/@soypetetech). Last time I argued that context efficiency is not a single number like tokens per answer; you compare designs on several costs at once and keep only the ones that meet the task's hard constraints. Here is that idea applied to one decision teams make constantly: how to turn documents into structured facts.

My argument: the unit of cost is an **accepted assertion**, one extracted fact that survived validation and review, priced over the whole lifecycle, measured against one shared output contract. Until you fix those three things, "NER vs. LLM" (a trained entity tagger against a prompted model) is not a comparison at all.

## "NER vs. LLM" is usually two different jobs

**Information extraction** turns unstructured text into structured records an application can query or put in a model's context. **Named entity recognition (NER)** is one narrow piece of it: find spans of text and label their types. "Acme Corp" is an organization. "Rotterdam" is a location.

A lot of real extraction work asks for more than that. Is this "Acme" the same company as the one in last month's filing? Does the sentence say Acme *supplies* Globex, or that it *used to*? Is the claim qualified ("expected to," "according to a competitor")? Which sentence is the evidence? Does the result fit the schema your downstream system expects?

I call the answer to those questions the **assertion contract**: the exact output a method must produce for a result to count, including types, relations, qualifiers, provenance (which document and span the fact came from), and schema. An **assertion** is one fact that satisfies it, such as "Acme supplies Globex, per paragraph 4 of this filing."

A tagger that labels organization spans and a pipeline that emits linked, qualified supplier relations with evidence are not competing on the same task. Comparing their per-call prices is like comparing the cost of a ruler with the cost of a surveyor.

## The per-call price is the smallest line item

Every method has a lifecycle, and inference is only one stage of it.

A trained extractor, meaning a supervised model learned from labeled examples, needs annotation guidelines, the labeled examples themselves, training, deployment, monitoring, and retraining. A prompted LLM pipeline needs prompt and schema design, demonstrations, model calls, validation, review, and a fresh evaluation every time the model or the prompt changes. Rules and parsers have development and maintenance costs too. Nobody gets the free option.

Then there is the output. Some of it fails schema validation. Some of it lacks evidence. Sometimes the method abstains, meaning it declines to answer. Some of it gets routed to a person because the method was unsure, and some of it gets accepted and later turns out to be wrong, which means finding it, fixing it, and rebuilding everything derived from it.

![The lifecycle runs from the assertion contract through development, extraction, validation, and review to an accepted assertion, then loops back through monitoring; failures and review effort feed a separate error-and-recovery cost.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.06-ner-vs-llm-extraction-costs/diagram-1.png)

*Notice that the only node worth paying for is the accepted assertion, and every path to it has costs that a per-call price leaves out.*

A cheap call that produces invalid, unsupported, or unreviewable output has not produced cheap context. It has produced cheap noise and an expensive cleanup.

## Write the cost model down

Here is the decision model. It is boring on purpose.

```text
total_cost(method, horizon) = development
                            + annotation
                            + inference_per_item * volume
                            + validation_and_review
                            + error_and_recovery
                            + maintenance_and_migration
```

The **horizon** is the period the decision has to pay for: how many documents and how many schema or distribution changes. Divide the total by the number of accepted assertions over that horizon, and you have a number you can compare across methods.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.06-ner-vs-llm-extraction-costs) is that model and nothing else. It does not call a model or run NER. It takes three invented candidates evaluated on the same supplier-relation contract and ranks them by cost per accepted assertion. `c` is one candidate; `h` is the horizon:

```go
// Price the lifecycle, then divide by what you could actually use.
func (c Candidate) PerAccepted(h Horizon) float64 {
	accepted := h.Volume * c.AcceptRate
	if accepted == 0 {
		return 0
	}
	return c.TotalCost(h) / accepted
}
```

`TotalCost` adds development, annotation, inference, review, error recovery, and the cost of absorbing each change. With the invented numbers, three things fall out, and the tests assert each one:

- The candidate with the second-cheapest call (a small model with no review) is not the cheapest per accepted assertion on either horizon, because it accepts fewer results and more of them are wrong.
- On a short pilot with a schema still moving, the prompted LLM wins. On a stable, high-volume horizon, the trained extractor wins. Same candidates, same contract, different answer.
- `Rank` refuses to compare a span-only NER tagger with the relation extractors. Different contracts return an error, not a ranking.

That second point is the one I want you to keep. There is no universal break-even volume. It depends on hardware and service prices, batching, document length, label stability, review rates, what an error costs you, and how often the task changes. Anyone who gives you the crossover point without asking about your data is selling a slogan.

## Evaluate the same contract on your own data

The numbers in that model are only as good as the evaluation behind them. Build a versioned evaluation set from the documents you actually process, not from a public benchmark that looks similar.

Measure what the contract needs. For NER, that is span and type quality. For relation extraction, it is the arguments, the direction, qualifiers, time, and provenance. Then add the operational columns: schema-validity rate, abstention rate, review burden, latency, and cost per accepted assertion. Slice by document type, language, length, and rare classes, because the average hides the slice that pages you.

Treat confidence as an input to review routing, not a substitute for validation. A confidence score is useful only if it predicts correctness well enough for what an error costs here.

Compare trained, prompted, rule-based, and hybrid candidates on the same hardware or the same fully loaded service cost, feeding the same downstream decision. An LLM may get you to a first prototype faster or cope better with a label description that keeps changing. A specialized model may give you better throughput or quality on a stable distribution. Neither follows from the method's name.

## Change is a cost line, not a footnote

Schema churn tends to favor a configurable approach; editing a prompt is faster than relabeling a corpus. But a prompt change still needs regression testing, and if the schema changed, you still have to reprocess history. A stable schema can justify paying for labels and training once, but the documents themselves drift, and drift is maintenance.

Whichever method you pick, keep the raw evidence and record which extractor version produced each assertion. Then derived data can be rebuilt when the method changes, and you will change it eventually.

## Guidelines

1. **Write the assertion contract before pricing anything.** Reject any comparison where the candidates were evaluated on different outputs.
2. **Use cost per accepted assertion as the unit.** Report it next to per-call price, and never the per-call price alone.
3. **State the horizon.** Every cost estimate names its document volume and expected number of schema or distribution changes.
4. **Evaluate on a versioned set from production documents, sliced.** Include document type, language, length, and rare classes, plus schema validity, abstention, and review rate.
5. **Route by confidence only after you have checked it predicts correctness.** Until then, confidence does not skip validation.
6. **Store raw evidence and extractor versions with every assertion.** Test that you can rebuild derived data after switching methods.

The least expensive extractor is the one that meets the assertion contract at the lowest expected lifecycle and error cost, and you earn that answer on your own data. Next in the [series](https://substack.com/@soypetetech), I'll take the obvious follow-up: you rarely need one method for everything, so how do you route each type of assertion to the cheapest method that is safe for it?
