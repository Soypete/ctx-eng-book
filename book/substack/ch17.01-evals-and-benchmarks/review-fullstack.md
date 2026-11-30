# Full-stack engineer review — A Better Average Is Not Permission to Ship

**Would I finish it?** yes. The opening (the best answer came from a doc the user couldn't see) is a bug I could ship next week, and the Go gate snippet showed up before I got bored.
**Would I share it?** yes. With the teammate who owns our RAG search box and keeps posting "quality score up 12%" in Slack.

## What lands
- The cold open. An authorization leak hiding inside a higher average is the failure that would actually get me paged.
- "A correct answer can't make up for an unauthorized source." Ordering the checkpoints so an early failure voids the later passes is the most useful idea here, and `FirstFailure()` puts it in code.
- Release / reject / investigate as three outcomes. I'd steal "investigate when variation hasn't been measured" for our CI.
- "Until then, it's an opinion with an API." Memorable, and right.

## Where I got lost or rolled my eyes
- "Lexical coverage and authority" / "Semantic correctness" / "Pragmatic authorization." Lexical/semantic/pragmatic is linguistics vocabulary. Checkpoint 1 is "did retrieval fetch the right, permitted doc," and the label hides that. I had to read each one twice.
- "A **paired comparison** runs baseline and candidate on the same inputs with the same recorded dependency responses." This is the sentence I most need on Monday, and it's the vaguest one. How do I record retrieval and tool replies? Fixtures? A VCR-style cassette layer around my vector store client?
- "Report counts, the size of the difference, the uncertainty around it." Then the example "counts wins instead of computing confidence intervals." So what do I compute? Give me one formula or a library name, or say plainly that net wins are enough to start.
- `p.HardConstrain[f]` reads like a typo for `HardConstraint`. It'll distract anyone who copies it.

## Missing for me
- Where the checkpoint results come from. The example "takes checkpoint results as given." For checkpoint 3 I need a sketch: compare the retrieved doc IDs against the user's ACL at request time and log it in the trace. Three lines of how-to would make the whole thing usable.
- Where this runs: a CI job on every prompt or model change? A nightly job? What does it block, the PR or the deploy?
- One tiny example case (JSON or a Go struct literal) so I can see what a "case" and a "trial" look like on disk.

## Top 3 edits (ranked)
1. Add a short "how to produce checkpoint results" paragraph, at least for authorization: log retrieved doc IDs with the requester's permissions and assert they're a subset. Without it, the gate can't be built.
2. Rename the first three checkpoints in plain terms ("Right sources, allowed sources," "Facts kept intact," "Allowed for this user and action"), and keep the technical names in parentheses if you need them.
3. Make paired comparison concrete: one sentence on recording and replaying retrieval and tool responses, and one on where the gate runs in CI/CD. Also fix or explain `HardConstrain`.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
