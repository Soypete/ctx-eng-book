# AI engineer review — Route the Assertion, Not the Document

**Would I finish it?** yes. The opening example (an invoice number sitting in XML that still gets sent through a prompt) is a bug I have shipped, and the `Choose` switch is short enough to argue with.
**Would I share it?** yes, with the teammate who keeps proposing "one big extraction prompt per document type." I would add a caveat about the eval gaps below.

## What lands
- "A date shown in search results and a date used to release a payment are the same string." That sentence carries the whole post. Tying acceptance policy to consequence is the right framing.
- "Agreement is evidence, not proof" names correlated error ("the same mangled PDF text") instead of treating ensembles as free accuracy.
- Putting the routing reason and the policy version on each assertion is cheap and almost nobody does it.

## Where I got lost or rolled my eyes
- "case c.ModelMeets: // set by evaluation, not by optimism". This is where the hard part lives, and the post waves it through. Meets what threshold, measured on how many examples, per assertion type? `LLMMeets` is a static boolean, so nothing re-checks it after a model or prompt update.
- "This is not a contest between old and new techniques. It is a routing problem." Fair, but cascades and field-level method selection are standard document-AI practice. Say what is new here: the contract and the shared validation. Otherwise skeptics will call it relabeled.
- "the shared check for a verbatim span failed". Requiring a verbatim span punishes legitimate normalization. If the source says "April 15th" and the value is `2027-04-15`, the span check and the value check have to be separate. The post blurs them.
- Because consequence is checked first, a high-stakes field available in XML goes to a human, even though the parser is the most reliable route. Is that intended?

## Missing for me
- Failure when the router's inputs are wrong. `Structured` is a property of the type, not of the document. What happens to the invoice where the XML attachment is missing? A fallback chain example would answer this.
- Abstention and calibration. How does an LLM route abstain in practice: a null with a reason, or a confidence threshold? Would constrained decoding or structured outputs change where the LLM sits in the order?
- Cost of fan-out. Routing per type can mean N calls where one batched prompt would do. Show cost per accepted assertion for the hybrid against the single-LLM baseline, even with invented numbers.

## Top 3 edits (ranked)
1. Make "set by evaluation" concrete: one sentence or a small table giving the per-type metric, the threshold, the sample size, and what triggers re-evaluation when a model, prompt, or format changes.
2. Separate "the span is grounded" from "the value is normalized" in the validation section, so the paraphrase failure reads as a real check rather than a string-equality trap.
3. Add a short paragraph on per-document fallback (the structured field is missing, so the next route runs) and say whether high-consequence parsed fields really need a human.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
