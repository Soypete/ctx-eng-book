# Full-stack engineer review — Your Diagnosis Should Outlive the Model

**Would I finish it?** skim — the refund-window opener hooked me, but the middle turns into vocabulary and a gate function, and I never see the refund bug actually get diagnosed.
**Would I share it?** yes — with the teammate who keeps saying "let's just fine-tune it", mostly for the last two sections.

## What lands
- The opening story. A wrong refund window that comes back after a model swap is a bug I can picture in our support bot.
- "You can't cite a weight, version it per customer, or delete one record from it." That's the line I'd paste in Slack. It answers the fine-tune-vs-database argument in one sentence.
- "Training might raise the rate at which the model proposes a valid action. It doesn't give that action authority." Good. It maps to how I already think about auth middleware.
- The diagram caption, where the model change is one exit from the loop and not where you start, makes the point faster than the prose does.

## Where I got lost or rolled my eyes
- "Lexicon is the evidence... Semantics is meaning... Pragmatics is purpose and permission." Three linguistics terms in a row is where I started skimming. I'd call these "sources", "schema", and "policy/auth" in my codebase. The labels don't help me find the bug.
- "If your evaluator, human or automated, doesn't agree with authoritative judgments, every experiment after it is measuring noise." I agree, but how do I check it? How many samples, what agreement rate counts as "verified", who counts as authoritative? It's Guideline 1 and gets one sentence.
- The Go snippet. `e.Moved(tol)` and `tol` aren't defined, and the comment `// ...then refuse a model conclusion` hides the interesting part. It reads like pseudocode, and it doesn't show me what I'd log in my own service.
- "The example's `Placement` function encodes that split." This is the most useful rule in the post (prices and permissions never go in training), and it's the one with no code shown.

## Missing for me
- **A filled-in evidence packet entry for the refund case.** Four fields, real-looking values: "changed: pinned policy v2026-Q3 as the only source; expected: wrong-window rate drops; moved: 18% to 2% on 200 held-out tickets; uncertain: enterprise tier untested." Right now the packet is only an abstraction.
- What an ablation looks like in a normal stack: a feature flag on the retriever filter, a replayed request log, a diff of the assembled context. Something I could actually run.
- Where the packet lives. A Postgres table? A markdown file in the repo? A tracing span?

## Top 3 edits (ranked)
1. Finish the refund story. Walk it through two or three ablations and show the resulting evidence packet rows (a table or JSON), so the reader sees which boundary the failure moved at.
2. Replace the gate snippet with the `Experiment` struct plus a short `Placement` check, or define `Moved`/`tol` inline. Show the data, not the control flow.
3. Add two or three concrete sentences on verifying the evaluator (sample size, agreement threshold, what to do when it fails), and gloss Lexicon/Semantics/Pragmatics in plain engineering terms the first time they appear.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
