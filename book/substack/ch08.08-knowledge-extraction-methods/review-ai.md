# AI engineer review — Pick an Extractor per Field, Not per Fashion

**Would I finish it?** yes. It's short, the one-validator diagram is the right idea, and the code is a real gate, not pseudocode.
**Would I share it?** yes, with the teammate who wants to send whole documents through one LLM call for extraction.

## What lands
- "what is the cheapest method I can inspect that meets this field's error budget?" Asking per field with an error budget is the useful reframe here.
- "Rules don't get a bypass." Most hybrid pipelines I've seen trust regex output without checking it. Testing that a rule candidate with a fake span gets rejected is a nice touch.
- The F1 paragraph. A score that falls while the system gets safer is the eval point people miss.
- Abstention is treated as a first-class outcome, not as an error.

## Where I got lost or rolled my eyes
- "The model's value says 'TLS,' which the ticket doesn't." In the opener, TLS was the *invented* cause. Now the *supported* cause also says TLS? I had to reread it. Either the supported cause has a different value, or you need to explain that a real span can carry a value it doesn't support. That's the more interesting failure, and it's buried.
- "reject any candidate whose span isn't in the source." Models get exact quotes right easily. The failure I actually see is a real quote attached to a value that goes beyond it. You admit the substring check is "crude," but Guideline 3 presents it as the safeguard.
- "each field goes to the cheapest one that can handle it." How does it know? The routing is static per field, and the "last Tuesday" date abstains to review. So is there no fallback to the model when a rule abstains? Fallback on abstention is the design decision I'd want argued.
- "A useful version of that experiment builds the same graph... three ways." Did you run it? If you didn't, that's a promise with no result. If you did, show one number.
- Cascades of rules, then a classifier, then the expensive model are classic information extraction (IE) pipeline design. Say so. Calling it new would lose skeptical readers, and calling it old-but-still-right would win them.

## Missing for me
- What "constrained to the contract's schema" means in practice: structured outputs or grammar-constrained decoding, and whether the model can return `abstain` itself.
- Whether logprobs or self-reported confidence should be used for routing. (My guess is no, but tell me.)
- How big a reviewed corpus needs to be before per-field precision means anything for rare fields.
- What the fake model's prompt and response schema look like, even if the output is canned.

## Top 3 edits (ranked)
1. Fix the TLS contradiction. Make "real span, unsupported value" an explicit failure mode the span check misses, and soften Guideline 3 to match.
2. Say what happens when a rule abstains: route to review, or fall back to the model with a narrower contract. Then defend the choice.
3. Either cut the three-way spaCy/ontology/model experiment or report one result from it. Add a sentence that the cascade itself is established practice.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
