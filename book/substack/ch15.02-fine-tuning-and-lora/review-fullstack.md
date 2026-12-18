# Full-stack engineer review — A LoRA Adapter Is a Release, Not a Shortcut

**Would I finish it?** yes — the leaked-customer opening is a bug I have shipped in another form, and the Go gate is the part I'd actually copy.
**Would I share it?** yes — with the teammate who keeps saying "let's just fine-tune it" in planning.

## What lands
- The opening story. "The same customers showed up in both the training data and the test data" is the train/test version of testing against prod data, and I got it instantly.
- "Fine-tuning can reduce how often the model proposes something invalid, but it can't enforce a spending limit." That's the line I'll quote. My middleware stays.
- The gate excerpt is short and readable, and "a better mean never excuses a slice regression" is a good rule to put in a code comment.
- Treating an adapter as a "versioned route" with a rollback path is how I already think about feature flags. Good framing.

## Where I got lost or rolled my eyes
- "Read that sentence carefully: *in the paper's evaluated settings*." This is the professor voice talking. I'd already skimmed past the citation. Say "your results will differ" in one line and keep going.
- "Full fine-tuning updates every parameter the training procedure selects." If it's every parameter, what does "selects" mean? It reads like a hedge, and it threw me.
- "deploy it through a versioned route. Start with shadow traffic." The post never shows what a route is in my service. Is it a model name in the request, a header, a flag lookup? Shadow traffic doubles inference cost and latency. Who pays for that, and how do I log the shadow answers without showing them to users?
- "Several adapters on one base can conflict with each other, and every adapter is another thing to serve and version." Okay, but serve it *how*? A hosted fine-tune endpoint, or self-hosted multi-adapter serving? That's the part I'd have to build.

## Missing for me
- A tiny routing snippet next to the gate: pick `base` or `base+adapter` per request, with a canary percentage and a kill switch. That's my Monday task.
- What `tolerance` and `minGain` should roughly be, or how to pick them. Right now they're magic numbers.
- How to make the "training data fingerprint" concretely: hash of sorted example IDs? of the file? One line would do.
- One sentence on serving cost. Is base+adapter slower or more expensive than base per request?

## Top 3 edits (ranked)
1. Add a short "what a route looks like in code" example (request picks a route by version and canary share, base route stays as fallback). It's the gap between the release-gate idea and my service.
2. Cut "Read that sentence carefully" and fix "every parameter the training procedure selects" so it says plainly what full fine-tuning changes.
3. Give starting values or a rule of thumb for `tolerance` and `minGain`, and say how to compute the data fingerprint.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
