# Full-stack engineer review — Pick an Extractor per Field, Not per Fashion

**Would I finish it?** yes — the opening ticket is exactly the bug I've shipped, and the Go switch is something I can copy into a handler.
**Would I share it?** yes — with the teammate who wants to replace our regex ticket parser with one LLM call "to simplify things."

## What lands
- "what is the cheapest method I can inspect that meets this field's error budget?" That's a question I can bring to a design review.
- The diagram's caption, "one validation box, not four," is the whole post in a sentence. I stopped on it.
- The validation `switch` is short and reads like middleware: reject, review, or accept, with a reason string I'd log.
- Guideline 1's test ("rule-routed fields never call the model") is a real unit test I can write this week.

## Where I got lost or rolled my eyes
- "The model's value says 'TLS,' which the ticket doesn't." The intro already says the *invented* cause is "expired TLS certificate." Now the *supported* cause also says TLS? I reread both sections and still can't tell what the two causes are. Show them side by side.
- The paragraph starting "This is part of my context engineering series" bolds five terms in a row: knowledge graph, extraction, ontology, extraction contract, candidates. I hit it before I knew why I cared. That's where I'd start skimming.
- "`k` is the contract, `c` the candidate, `doc` the source ticket..." but `rule` is never explained. I'm guessing it's `k.Fields[c.Field]`. Show that line.
- "A useful version of that experiment builds the same graph from the same pages three ways..." Which experiment? Did you run it? This reads like a note to self, and it ends the section flat.
- The metrics list (precision, recall, exact source support, identity errors, constraint rejections...) is eleven items in one sentence. I can't act on that.

## Missing for me
- The `Candidate` struct. I want to see the fields (Field, Value, Span, Method, MethodVersion, Abstain) because that's my DB row.
- Where review and quarantine live. A Postgres table? A queue? Who looks at it? "Send to review" is not a feature until someone owns the inbox.
- Rough numbers for latency and cost per method, even order-of-magnitude. "Cheapest" means nothing without them, and that's what my PM will ask.
- What shadow mode looks like in a service: a second worker writing to a side table, and a diff query?

## Top 3 edits (ranked)
1. Fix the two-causes confusion: print both model candidates (value plus span) right before or after the code, and say which one is supported and why it still goes to review.
2. Add the `Candidate` struct and the `rule := k.Fields[c.Field]` lookup above the switch so the snippet stands on its own.
3. Cut the five bolded definitions in the series paragraph down to one or two and define the rest where they're first used. Trim or explain the spaCy "experiment" sentence.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
