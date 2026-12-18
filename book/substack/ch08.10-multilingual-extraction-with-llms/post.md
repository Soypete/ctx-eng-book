---
title: Your Accuracy Score Speaks One Language
subtitle: A multilingual extractor earns permission to promote facts through evidence for each language and consequential field.
module: ch08.10-multilingual-extraction-with-llms
mood: confused
scheduled: 2027-01-18
---

Imagine a support ticket that switches between English and Spanish, and a model that turns its refund amount into the wrong number. The output is a perfectly valid numeric field. Your accuracy dashboard still looks good because most of the hand-checked examples behind it are English contracts.

That is an invented failure, but it illustrates the problem I care about: a system can accept the shape of an answer while missing what the source means. **Extraction** means turning text into structured facts, such as the amount on that ticket. Getting a number back is only the beginning.

This post is part of my [context engineering series](https://substack.com/@soypetetech). Last time I argued that a validated fact is not the same as a true one: a proposal has to cross a named policy, with its evidence attached, before anything treats it as knowledge. This time the question is whether the evidence behind that policy holds up in every language you support.

My argument is modest: a multilingual model gives you a useful shared baseline. Permission to use its output needs evidence for each language and consequential field. Your deployment can have one endpoint. Your release decision needs more detail.

## Give the score a scope

A **slice** is a defined group of cases you evaluate together: German contract parties, Japanese dates, or amounts in tickets that mix English and Spanish. That last pattern is **code-switching**, moving between languages inside a message.

Quality can vary with language, script, document type, domain vocabulary, and even the language of the prompt. A global score hides those differences. English contracts doing well does not establish that mixed-language refund amounts are ready.

**Promotion** is accepting an extracted fact into the store your application reads. For the refund example, I would make permission to promote the amount depend on evidence for that ticket slice. A successful contract-party evaluation should not authorize it by association.

That requires a **review set**: source documents and extraction results that people have checked. Build it around supported languages, scripts, and relevant language pairs, including locale-specific numbers, dates, and messages that switch languages. Review the original passage alongside the proposed fact. Otherwise, what exactly did the reviewer agree with?

Start with the consequential fields your application actually uses. For a refund amount, I want to know whether the value matches the source, whether normalization converted it correctly into the stored numeric form, and what happens when the application uses it. Those checks connect extraction quality to the decision it enables.

## Keep the evidence attached

To compare results across languages, you need stable identities for the concepts being extracted. A **language-neutral identifier** names a concept independently of its display label. The identifier `ex:locatedIn` can carry “located in,” “befindet sich in,” and “位置する” as labels. The English label does not have to be the authority.

That does not make the labels equivalent by magic. Legal and cultural terms can differ in scope. Have domain experts review mappings that affect policy or decisions.

The same separation matters for individual facts: preserve the original expression beside the normalized result. Keep the source-language text and passage offsets, the positions that locate the evidence within it. The refund amount needs its original passage attached so a reviewer can check the conversion and an improved extractor can replay the source.

For a concrete record layout, think of the evidence in these groups:

| Record contents | What they let you inspect |
| --- | --- |
| Normalized identifier or value, original passage, passage offsets | What was extracted and what supports it |
| Source language tags, language-detector version, extraction route | How the input was interpreted and processed |
| Model version, output-schema version, reviewer corrections | Which system produced the fact and what was corrected |

The **output schema** defines the fields and types the extractor returns. Its version belongs with the fact because a changed field definition changes what you are evaluating. These records give the score something inspectable underneath it.

## Route the ticket somewhere deliberate

A **route** is the processing path for a document: direct extraction, language-aware preprocessing, specialized processing, translation followed by extraction, or review. Choose it using measured performance for that document class.

Translation can help an extractor, but it can also change negation. For the refund ticket, losing a negation could change what the customer is asking for before extraction even starts. Preserving the original wording avoids that translation step; it does not prove the direct route handles the message correctly.

Language detection also needs room to be uncertain. Permit multiple tags or an “unknown” result. For a ticket tagged with both English and Spanish, I would send the whole message through an evaluated mixed-language route. If that route lacks evidence, I would send it to review. A detector label must not quietly discard part of the input.

A **threshold** is the minimum performance you require before allowing a slice's facts to promote. Make it stricter when an error affects money or policy. **Fallback** is the safer path when that requirement is unmet: review, restricted capabilities, specialized processing, or no automatic promotion.

Here is the opening ticket's path: retain its original amount expression, evaluate locale-specific normalization, and hold the amount for human review if its slice cannot clear the release requirement. That threshold-and-fallback check is the release gate. The gate does not repair a number. It prevents an unevaluated or failing route from supplying an automatically accepted refund amount. Any proposed preprocessing fix still has to pass that slice's evaluation.

![Reviewed cases score each language and field slice before promotion; failed or undersampled slices go to fallback, and both paths feed monitoring.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.10-multilingual-extraction-with-llms/diagram-1.png)

*Notice that too few reviewed cases takes the same fallback path as a failed score.*

## Put the decision in code

The [full Go program](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.10-multilingual-extraction-with-llms) demonstrates that release decision using invented reviewed cases. It calls no model. Each case records language, field, whether the field affects a consequential decision, and whether the extraction was correct.

This excerpt is the decision loop from `Gate`. The helper `group` collects cases by language and field; `policy` selects the consequence-specific requirements. `MinCases` is the minimum reviewed count, and `MinRate` is the minimum fraction marked correct. `Decision` records permission and its reason:

```go
for _, s := range group(cases) {
	p := policy[s.high] // high-consequence slices get the stricter policy
	rate := float64(s.passed) / float64(s.total)
	d := Decision{Slice: s.key, Passed: s.passed, Total: s.total}
	switch {
	case s.total < p.MinCases:
		d.Reason = fmt.Sprintf("fallback: %d reviewed cases, need %d", s.total, p.MinCases)
	case rate < p.MinRate:
		d.Reason = fmt.Sprintf("fallback: %.2f below %.2f", rate, p.MinRate)
	default:
		d.Promote, d.Reason = true, fmt.Sprintf("promote: %.2f meets %.2f", rate, p.MinRate)
	}
	out = append(out, d)
}
```

The useful output is a decision with a reason for each slice. A release review can distinguish “below the required performance” from “not enough reviewed cases,” even though both block automatic promotion.

This is a policy demonstration, not a multilingual benchmark or a statistical guarantee. The minimum-count check does not quantify uncertainty, and the function does not assess the reviewers. Its illustrative thresholds are not production recommendations. Use it to make the release boundary explicit; representative evidence still has to come from your supported documents and languages.

## Keep the decision current

A passing slice is not permanently approved. Language use changes, terminology evolves, and model upgrades can shift quality unevenly across languages.

**Shadow** an upgrade by running it beside the current version without promoting its output. Compare every supported slice, including its normalization errors and reviewer corrections. An English improvement does not settle the Japanese release decision.

Corrections also have to reach the places that serve the fact. Preserve the original evidence, correct the extracted value, and propagate that correction through derived views and search indexes. For the refund example, correcting the stored amount while retrieval still returns the old amount leaves the application exposed to the same mistake. Correction propagation is part of operating this system, not a dashboard checkbox.

## Guidelines

- **Report release results per supported language and consequential field.** Put each slice's decision and reason beside the aggregate score.
- **Set promotion thresholds by consequence.** Require a stricter bar for fields that drive money or policy decisions.
- **Block automatic promotion when evidence is insufficient.** Assign an explicit fallback to failing or unevaluated slices.
- **Preserve the original passage beside every normalized fact.** Include offsets, language tags, processing versions, and reviewer corrections.
- **Test mixed-language and unknown-language routing.** Verify that the chosen path retains the complete message.
- **Shadow upgrades across supported slices and propagate corrections.** Check both stored facts and the indexes that serve them.

I want the refund amount to earn its way into the application on evidence from the kind of ticket it came from. Stable identities, preserved source text, and observable corrections make that decision reviewable; a global score cannot make it for us. That closes extraction in my [context engineering series](https://substack.com/@soypetetech). Next comes retrieval: choosing how to find the evidence a question actually needs.
