# AI engineer review — An Ontology Is Not a Validator

**Would I finish it?** yes. The typo-becomes-a-Product opening is a failure mode I can picture in an extraction pipeline, and the validate-then-entail Go snippet pays it off.
**Would I share it?** yes, with whoever on my team wants to add OWL and ontology reasoning to our RAG graph because it sounds rigorous.

## What lands
- "It concluded that `prodcut-17` must be a Product." A concrete inference-as-validation bug, not a vibe.
- "Same data, same shape, opposite answers." The two `Validate` calls are the whole post in four lines.
- "a syntactically valid query can walk a property in the wrong direction and return a confident empty set" is exactly the silent failure I see in text-to-query agents.
- The Allemang & Sequeda framing is properly hedged ("not evidence that having an ontology makes answers correct").

## Where I got lost or rolled my eyes
- "They report 72% overall accuracy, 8% 'I don't know,' and a 20% error rate." Compared to what? Without the no-repair baseline, the number doesn't show the check helped. Give the delta or drop the figures.
- "Validate the asserted graph before entailment." What about the legitimate `product-17`? If it is typed only as `ex:Laptop`, or its type sits in the ontology rather than the data graph, the shape rejects good records too. The post shows the false negative and skips the false positive it creates.
- "Check generated SPARQL against the ontology before running it." This is the most LLM-relevant guideline and the only one with no mechanism or code. How do I detect "wrong direction": domain/range lookup per triple pattern?
- The open-world vs closed-world, OWL vs SHACL split is well-established Semantic Web material. That's fine, but don't let it read as a new insight. Say up front that the new part is LLM-generated records and queries hitting it.

## Missing for me
- Where the LLM sits: is `incoming` model-extracted? If yes, say so. "An LLM extracted this triple" makes the typo story far more urgent than "I loaded a record."
- How the SPARQL results become context: serialization, how much they cost in tokens, and what the model sees on an empty result versus a rejection.
- A five-line sketch of the generated-query check (triple pattern → expected domain/range → reject).

## Top 3 edits (ranked)
1. Address the false positive in "validate before you infer": say what must already be typed in the asserted graph (or what ontology triples get loaded with it) so valid records still pass.
2. Make guideline 6 concrete with a small direction-check snippet or pseudocode, and give the Allemang baseline so the evidence means something.
3. Frame the typo as an LLM-extraction output so the AI angle runs through the whole post, not just one section.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
