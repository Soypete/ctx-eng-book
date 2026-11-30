# AI engineer review — Your Accuracy Score Speaks One Language

**Would I finish it?** yes. The "$1.200" opener is a real failure I have shipped, and the per-slice gate is something I can use.
**Would I share it?** yes. I'd send it to the eval owner on a team that reports one global extraction score.

## What lands
- "matches its evidence *for whom*?" is a sharp follow-on to the validation post.
- Japanese dates at "six out of six and *also* fall back" is the best line in the post. It makes sample size feel concrete.
- Letting the language detector return "unknown" or "several" is a failure mode most pipelines don't have, and the post names it clearly.
- The same 0.90 rate promoting a topic label but blocking a bank-account field is the clearest way I've seen to show consequence-weighted thresholds.

## Where I got lost or rolled my eyes
- "you solve it per slice, not with an average" isn't new. Sliced evaluation is standard practice in fairness and robustness work. Say that in one sentence, then claim what is specific to multilingual extraction: locale numbers, code-switching, and detector error. I'll trust the rest more.
- "`s.total < p.MinCases`" next to "`rate < p.MinRate`" is a hard cutoff where I'd want a confidence bound. 6/6 has a Wilson lower bound around 0.61, and 58/100 and 7/12 are very different amounts of evidence. A lower bound on the pass rate does both checks in one rule. As written, a slice at exactly MinCases with a lucky streak promotes.
- "whether a reviewer agreed with the extraction" carries more weight than the post admits. Who reviews Japanese dates? If reviewers aren't fluent, or agreement isn't measured per language, the per-slice score has the same blind spot as the global one.
- The opener never gets a fix. Storing offsets lets a reviewer *see* "$1.200". It doesn't stop the model from writing 1.20. I expected "extract the raw span, normalize it in code with a locale hint."

## Missing for me
- What happens when slices multiply. Language × script × field × document type gets sparse fast, and if every sparse slice falls back, my review queue explodes. How do I decide which slices to fund with labels?
- One line on the prompt-language effect you list but never come back to.
- Whether an LLM judge can stand in for human reviewers on low-resource slices, or why it can't.

## Top 3 edits (ranked)
1. Replace the MinCases + MinRate pair, or add to it, with a lower confidence bound on the pass rate, and say so in the prose. That's the eval rigor this post is arguing for.
2. Close the "$1.200" loop: raw span plus deterministic locale-aware normalization, with the model never producing the final number.
3. Add a short paragraph on reviewer fluency and per-language agreement, plus how to prioritize labeling when slices get sparse.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
