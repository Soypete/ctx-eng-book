# AI engineer review — Your Ontology Is Not a Prompt

**Would I finish it?** yes. The "no longer" opening is a failure I have shipped, and the post is honest that domain and range checks can't catch it.
**Would I share it?** yes, with the teammate building our extraction-to-graph pipeline who keeps pasting the whole OWL file into the system prompt.

## What lands
- "The schema has no opinion about the word 'no longer.'" This is the clearest way I've seen to explain why schema-valid output isn't the same as a correct fact.
- Treating the model's output as candidates, with accept, review and quarantine as separate outcomes, is the right shape. Keeping the reason with each quarantined candidate helps when debugging.
- The test that proposes `mentors` five times and checks that neither the contract nor the ontology changed. That is a real regression test, not a vibe.
- "accept" means valid shape, not truth. Saying that out loud is rare.

## Where I got lost or rolled my eyes
- "a cheap keyword check sends a positive fact with 'no longer' in its span to review." You list negation as a required qualifier in the contract, then handle it with string matching. "Stopped reporting to," "used to report to," and "will report to Sam starting in May" all get through. If the contract requires polarity and time, the candidate should carry `polarity` and `valid_from`/`valid_to` fields, and `Decide` should reject a candidate that leaves them empty.
- "`strings.Contains(source, x.Span)`". Models paraphrase, normalize whitespace and fix typos in quotes, so an exact match will quarantine many correct candidates. Character offsets, or matching after normalization, would hold up better. Say which one you would use in practice.
- "Is this actually new?" Constraining output to a schema has been around for a while, in structured outputs, grammar-constrained decoding, OntoGPT/SPIRES, and SHACL validation. The post never mentions any of it, so it reads as if the idea is new. One paragraph on where this sits relative to that work would earn my trust.
- "Source entailment asks whether the span actually asserts the fact." How? An NLI model, an LLM judge, or a person? This is the hardest step, and the post says nothing about how to do it.

## Missing for me
- Any numbers. The baseline section lists metrics but reports none, even from a toy run. One table comparing spaCy, the guided extractor and the LLM on 50 labeled notes would carry the argument.
- The candidate JSON schema the model is actually asked to emit, including the `unknown`, `ambiguous` and `out_of_scope` outcomes.
- An estimate of the review-queue rate. If 40% of candidates go to review, the design costs a lot of human time.

## Top 3 edits (ranked)
1. Make negation and time typed fields on the candidate and check them in `Decide`, instead of relying on the keyword tripwire. Show the field in the code block.
2. Add a short paragraph that places this against structured outputs, constrained decoding, and SHACL/OntoGPT, so readers see what is actually new.
3. Report at least one small measured result for the baseline experiment, or say plainly that it is a proposal and hasn't been run yet.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
