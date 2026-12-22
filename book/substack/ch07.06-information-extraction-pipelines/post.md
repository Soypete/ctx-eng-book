---
title: An Extracted Fact Is Only a Proposal
subtitle: Keep the source, uncertainty, and identity attached until validation decides what belongs in durable knowledge.
module: ch07.06-information-extraction-pipelines
mood: confused
scheduled: 2027-01-13
---

“Dana said Acme may acquire Beta after regulatory approval.”

I'd love to know how we managed to close that deal by writing a database row.

In this invented example, an **extractor**, the code that pulls structured records out of text, reads that sentence in a board memo and produces `Acme — acquires → Beta`. Somewhere between the memo and the database we got regulatory approval, closed the acquisition and lost Dana.

In *Every Call Succeeded. The Context Didn't.*, the last post in my [context engineering series](https://substack.com/@soypetetech), we checked whether the application actually gave the model the evidence a task required. Now imagine the application retrieves exactly the row we wrote. Where would you look for the bug?

I'd start with **ingestion**, the steps that turn documents into records we can query. **Every extracted record starts as a proposal.** Before I let the application use it as a fact, I want to see what the source supports and who gets to decide whether that's enough.

## Structure is useful. Authority is earned.

Documents are already usable context. You can retrieve a passage and give it to the model. **Information extraction** earns its cost when you need to filter, join, aggregate, or enforce policy over information expressed in prose.

The things we pull out of a document include **entities** like companies, **relations** connecting them and **events** with participants, times and outcomes. Those records are **derived state**, data we computed from a source. They need a schema defining their fields, a link back to the source and a way to rebuild them when the extraction code changes.

If a ticket says “The customer claims the package never arrived,” extracting a delivery claim does not establish that the package was not delivered. The authority remains the customer's statement. The evidence remains the ticket passage.

Identity is another decision extraction cannot skip. **Mention detection** finds a name in text. **Entity resolution** links it to a known identity, or deliberately leaves it unresolved. Finding “Jordan” does not establish which customer, employee, or country the passage means. An incorrect account identity can leak data.

Limit that search for an identity to the relevant customer organization and domain. Even if you establish that someone is associated with an account, you still have to check whether the caller may access it.

## Keep what the sentence actually says

A **triple** gives us a subject, a relationship and an object. Acme, acquires, Beta. Let's put the rest of the sentence back.

| Words in the memo | What I need to keep |
|---|---|
| “may” | Modality, meaning how certain the statement is. This acquisition is possible. |
| “after regulatory approval” | The condition that must be met first. |
| “Dana said” | Attribution, meaning who made the statement. |

I can resolve both companies correctly and still get every one of those fields wrong.

A useful record preserves those distinctions alongside **provenance**, the record of where its values came from. That includes the source document and a **source span**, the offsets locating the supporting passage within it.

In the Go example below, `SourceDoc` identifies the retained document, `Evidence` holds the exact supporting quote, and `Span` holds its byte offsets. `Modality`, `Condition`, and `AttributedTo` preserve the meaning. Each entity has its text and an `EntityID`, empty when unresolved. `Extractor` identifies the extractor version.

The example's `locate` helper computes offsets from the quote in code. It does not ask a model to invent offsets. In production, retain an immutable source locator and preserve offsets through normalization. A span into a changed document is no longer the same evidence. The toy uses fixed strings and does not implement document versioning.

An exact span match proves that the quote exists. It does **not** prove the quote supports the proposed relation. That requires **source entailment** validation, checking whether the passage actually supports what the record says. A real quote can still have an unsupported conclusion attached.

## Separate proposing from promoting

**Promotion** is the decision to admit an accepted record into the durable, queryable representation. Before that decision, it remains proposed. **Quarantine** holds records back from promotion. Uncertain or high-consequence proposals can go to human review.

![Retained sources feed proposed records through validation; accepted records are promoted and indexed, while failures go to quarantine or review.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.06-information-extraction-pipelines/diagram-1.png)

*Notice the validation boundary before indexing, and the retained source that makes rebuilding possible.*

In your ingestion service, put validation before the write that makes a record available as knowledge. Validate its schema, identity, time, provenance, and source support. Index accepted records with version information. At query time, preserve the identity scope and meaning assigned during validation, and include the supporting passage when evidence matters. Promotion is not permission to forget where the record came from.

## Make the boundary executable

The [companion Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.06-information-extraction-pipelines) is a small validator with tests. `Validate` accepts a proposed record and retained documents, then returns `Promote` and a list of reasons. Any reason means quarantine. It does not call a model, resolve identities, run a review queue, or build an index.

Here are its core checks. `ok` tells us whether we found the source. `textAt` reads the recorded byte span and `hedged` searches for words marking uncertainty or attribution. That word list is deliberately crude. It includes “after,” so it cannot substitute for understanding modality in context.

```go
// The quoted evidence must sit at the recorded span in a retained source.
if !ok {
	reasons = append(reasons, "source document not retained")
} else if textAt(src, r.Span) != r.Evidence {
	reasons = append(reasons, "evidence not found at span: generated, not extracted")
}
if r.Modality == "asserted" && hedged(r.Evidence) { // "may", "said", "after"
	reasons = append(reasons, "asserted record from hedged evidence")
}
if r.AttributedTo != "" { // an attributed claim stays that person's statement
	reasons = append(reasons, "attributed claim: keep as "+r.AttributedTo+"'s statement")
}
if r.Subject.EntityID == "" || r.Object.EntityID == "" {
	reasons = append(reasons, "unresolved entity")
}
```

The test I'd read first is `TestAttributedPossibilityStaysAClaim`. It gives the validator both company IDs, the exact quote, Dana's name, the condition and the word “possible” in the modality field. **It still goes to quarantine.**

That's intentional. We did a good job extracting what Dana said. The validator has nowhere to promote a statement *as Dana's claim*. Its only choices are to promote the record as knowledge or hold it back. The customer's statement about the package gets held back too.

The bare Acme/Beta assertion fails for a different reason. The words in the quote signal uncertainty that the assertion dropped. Compare that with the test for “Acme completed its acquisition of Gamma on 3 March.” With the evidence in place and both identities resolved, that one passes.

Missing documents, unresolved identities and mismatched spans each block promotion. I'd be careful with the error message “generated, not extracted.” A bad offset triggers it too. All we established on that branch is that the text at those positions didn't match.

## Keep validation useful after the first write

I would evaluate extractor choices on representative documents, including negation, ambiguous identities, unusual formatting, and adversarial content. Break errors down by relation and consequence. A false product mention adds noise. A false account identity can leak data. An aggregate score hides that difference.

**Recall** measures the share of relevant items found. A **knowledge graph** stores entities connected by typed relationships, called edges. A query following those edges can only use relations that extraction produced, validation accepted, and promotion wrote.

My architectural inference is that graph retrieval recall is bounded by extraction recall for the relations its queries need. This is not a measured result or a claim about every retrieval path. The boundary applies to following extracted edges; retrieving the supporting passage is a separate path. Keep reviewed passages that should produce each relation type, and check missing edges before tuning graph queries.

Version changes need the same scrutiny as initial promotion. Run old and new extractors over the same retained sources, compare proposals, and review high-impact differences before replacing the extractor. Rebuild indexes when promoting the new version. If a record is corrected or its source deleted, propagate that change to the derived representation and indexes under the lifecycle policy. A successful validation yesterday cannot excuse stale knowledge today.

## Guidelines

1. **Gate queryable records on validation.** Check that proposals cannot bypass the promotion decision.
2. **Retain immutable sources and exact evidence.** Verify spans, then separately check whether the passage supports the record.
3. **Preserve modality, conditions, and attribution.** Test that the memo's “may acquire” cannot become a completed acquisition.
4. **Leave uncertain identities unresolved.** Resolve within tenant and domain scope before promotion and check authorization separately.
5. **Test errors by relation and consequence.** Include negation, ambiguous identities, and passages that should produce missing relations.
6. **Compare versions and propagate corrections.** Review changed proposals against retained sources and update derived records and indexes when their sources change.

I want to be able to ship a better extractor that gets Dana's statement exactly right and still refuses to put Beta on a list of completed acquisitions. Those are separate decisions. Give each its own test.

Next in the [series](https://substack.com/@soypetetech), *Your Ontology Is Not a Prompt* asks how to turn the rules for a knowledge graph into a concrete list of relationships an extractor may propose.
