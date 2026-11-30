# AI engineer review — An Extracted Fact Is Only a Proposal

**Would I finish it?** yes. The memo-to-triple failure is one I have shipped, and the JSON record beats most vendor blog posts on extraction.
**Would I share it?** yes, with the teammate building our LLM entity/relation extraction job, before they write rows straight into the graph.

## What lands
- "a reported possibility with a condition attached became a completed acquisition, and nothing downstream could tell." That is the real failure, stated in a single sentence.
- The modality / condition / attribution / identity breakdown of the triple. Most LLM-to-graph tutorials drop all four.
- Calling the recall bound "an architectural argument, not a measured result." I trust a post more when it says that.
- "a passing test here means 'this record has a source and doesn't contradict its own evidence,' not 'this record is true.'" Good.

## Where I got lost or rolled my eyes
- "Requiring an exact source span for every record is what lets you detect it." This overclaims. A span check catches a fabricated *quote*. It does not catch a real quote with an unsupported conclusion attached, and in my experience that is the more common LLM extraction error. You admit this later, but this sentence promises more than the code delivers.
- `"source_span": [120, 178]`: models are bad at producing character offsets. If I ask for offsets I get off-by-N spans and false "generated" rejections. The pattern that works is to have the model return a verbatim quote and compute the span in code. The post should say so.
- "if r.AttributedTo != \"\" { reasons = append(...) }": does this mean every attributed claim is quarantined forever? "stays Dana's statement" sounds like a third outcome (promote as a claim), but the validator only returns promote or quarantine. Which is it?
- "constrained model extraction" and "That choice is empirical" read as hand-waving. Empirical against what eval?
- None of this is new. Factuality and modality annotation (FactBank, ACE events) predate LLMs. One line acknowledging that would protect you from the "re-labeled IE" crowd.

## Missing for me
- An eval sketch: how big the reviewed sample is, who labels it, and per-relation precision/recall numbers on the toy, even invented ones.
- What happens to quarantine. If unresolved entities always quarantine, most real records will land there. Who drains it, and how fast?
- The bound only holds for graph-only retrieval. A hybrid path that also retrieves the passage text can recover a missing edge. Say where the claim applies.

## Top 3 edits (ranked)
1. Rewrite the span claim. The span check detects fabricated evidence, not unsupported inference. Show quote-then-locate in code, and name entailment/NLI checking as the missing piece.
2. Clarify what happens to attributed claims: give the validator a third outcome ("promote as attributed statement") or say plainly that they stay quarantined.
3. Add a short eval paragraph with a concrete per-relation recall table, and scope the recall bound to graph-only retrieval.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
