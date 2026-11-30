---
title: Your Accuracy Score Speaks One Language
module: ch08.10-multilingual-extraction-with-llms
scheduled: 2027-01-18
mood: confused
---

The extraction dashboard says 0.92. A support ticket says, half in English and half in Spanish, "please refund the $1.200 que me cobraron dos veces." The extractor records a refund of one dollar and twenty cents.

That ticket is invented, but the shape of the failure is not exotic. In a lot of locales, a period separates thousands, not decimals. The model saw a number, produced a valid number, and passed every schema check. The global score never noticed, because tickets that switch languages mid-message were a small share of the review set, the hand-checked examples the score is computed from, and that set was mostly English contracts.

This is the last post on extraction in my [context engineering series](https://substack.com/@soypetetech). Last time I argued that validation proves a fact matches its evidence and your policy, not that it is true. This time the question is narrower and more uncomfortable: matches its evidence *for whom*?

My argument: one multilingual model gives you a useful shared baseline, but it does not give you one quality level. Reliability across languages is an evaluation problem, and you solve it per slice, not with an average.

## One endpoint, many quality levels

**Extraction** here means turning unstructured text into structured facts: a party to a contract, an amount on a ticket, a date in a letter. **Promotion** is the moment an extracted fact is accepted into the store your application and your retrieval actually read. Once a fact is promoted, downstream systems treat it as known.

A multilingual model can read German contracts, Japanese letters, and mixed English/Spanish tickets through one endpoint. That genuinely reduces the number of systems you deploy. It does not make language-specific failure modes go away. Quality still varies by language, script, dialect, document type, domain vocabulary, and the language the prompt was written in.

A **slice** is one of those combinations you care about: German contract parties, code-switched ticket amounts, Japanese dates. **Code-switching** is moving between languages inside one message, like that refund ticket, and it is how a lot of real people write. A global accuracy score averages all of your slices together, weighted by however many cases you happened to collect. If English contracts dominate the review set, English contracts dominate the score.

So "our extractor is 92% accurate" is a true sentence that can hide the people most likely to get degraded behavior.

## Keep identity separate from the label

Before you can evaluate per language, the facts need an identity that is not itself a language. If your relation is called `located_in` because the first engineer wrote English, every German and Japanese extraction has to be squeezed through an English word.

Give each concept a stable, language-neutral identifier, then attach labels, aliases, and **transliterations** (the same name written in another script, like a Japanese company name in Latin letters) to it. `ex:locatedIn` can carry "located in," "befindet sich in," and "位置する" as labels without any of them being the real one.

Shared identifiers help systems interoperate. They do not align meaning automatically. Legal and cultural terms often have no exact translation, and two labels on one identifier are a claim someone made. Have domain experts review mappings that affect policy or decisions.

Then keep the evidence. Store the source-language text and the character offsets of the passage beside the normalized identifier, not instead of it. A reviewer can then read the original "$1.200" and see the mistake, and an improved extractor can replay the same source later.

## Pick the route by measurement

You have options for each slice: direct multilingual extraction, language-aware preprocessing, a specialized model, translation followed by extraction, or human review. None of them wins everywhere.

Translation can help a stronger English extractor, and it can also quietly change names, negation, dates, grammatical gender, and domain terms. Direct extraction keeps the original wording and can still perform poorly in a lower-resource language. Which route works for German invoices is a measurement, not a ranking you can look up.

Language detection is part of the route, and it can be wrong too, especially for short or code-switched text. Let the detector return several language tags or "unknown." Don't let one label silently send a mixed message down an English-only pipeline that drops the Spanish half.

Every slice ends with one of two outcomes. It meets its threshold (the minimum share of reviewed cases it must get right, from enough cases to mean something) and its facts promote automatically, or it goes to **fallback**. Fallback is not a failure message. It is a safer mode for that slice: human review, translation with review, a specialized model, restricted capabilities, or no automatic promotion at all. The point is that the slice gets a decision someone made on purpose.

![A slice's reviewed cases score a candidate route; only a slice that meets its own threshold promotes automatically, and both paths feed monitoring.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.10-multilingual-extraction-with-llms/diagram-1.png)

*Notice that "too few cases" takes the same fallback path as "failed."*

## Make the release decision per slice

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.10-multilingual-extraction-with-llms) is a release gate. It calls no model. It takes an invented set of reviewed cases, where each case records a language, a field, whether the field is high consequence (money, policy, identity), and whether a reviewer agreed with the extraction. Then it decides, per slice, whether to promote or fall back.

In this excerpt, `group` buckets the cases by language and field, and `policy` holds a stricter threshold for high-consequence fields:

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

On the invented data, the global score is 0.92 across 160 cases. English and German contract parties promote. Code-switched ticket amounts land at 0.58 and fall back. Japanese dates score six out of six and *also* fall back, because six cases is not evidence of anything except that you have six cases.

The tests pin those claims down, plus one more: the same 0.90 pass rate promotes a low-consequence topic label and blocks a high-consequence bank-account field. The thresholds in the example are illustrations, not recommendations. Set yours from what a wrong extraction costs you.

## What to measure in each slice

Pass rate is the start, not the whole list. Build reviewed sets for each supported language, script, and language pair, and include the cases that break things: transliterated names, code-switching, locale-specific numbers and dates, negation, ambiguous names, and concepts that don't translate cleanly.

Then measure, per slice: entity and relation accuracy, facts the source doesn't support, cross-language identity errors (two spellings becoming two customers), date and unit normalization, untranslated-term rate, how often the system abstains or asks for review, and what happens downstream. Compare the gaps out loud instead of letting an average absorb them.

## Watch it drift

Language use changes, domain vocabulary moves, and a model upgrade can improve English and degrade Japanese in the same release. Record the source language, detector version, route, model and output-schema versions, and every reviewer correction with each extracted fact.

When you evaluate an upgrade, **shadow** it (run it beside the current version without promoting its output) across every supported slice, not just English. Track corrections, unresolved identities, and bad normalizations by slice. Give users and reviewers a way to correct a fact without rewriting the source text, and push those corrections through to every index that copied the fact.

## Guidelines

1. **Report extraction quality per slice.** No release note says "92% accurate" without the per-language, per-field breakdown beside it.
2. **Set thresholds by consequence.** A field that moves money or drives policy gets a stricter bar than a topic label.
3. **Treat too few reviewed cases as a fallback.** A slice you can't measure doesn't promote automatically.
4. **Store language-neutral identifiers beside the source text.** Keep the original passage and offsets with every normalized fact.
5. **Let language detection say "unknown" or "several."** Test that a code-switched message never drops half its content.
6. **Shadow upgrades across every supported slice.** Don't approve a model change on English results alone.

One model for every language is a deployment convenience. Reliability comes from stable identity, preserved source text, per-slice evaluation, a fallback you chose deliberately, and corrections you can see. That wraps up extraction in this [series](https://substack.com/@soypetetech). Next, I move to retrieval: why you should classify what a question needs before reaching for keyword, vector, or graph search, and why a ranked list of similar documents is not the same thing as looking up the answer.
