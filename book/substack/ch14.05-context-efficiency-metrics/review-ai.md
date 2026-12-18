# AI engineer review — Fewer Tokens Is Not the Goal

**Would I finish it?** yes — the opening (a trimmed prompt that leaks documents and still turns the dashboard green) is a failure I have actually shipped, and the gate-then-frontier code pays it off.
**Would I share it?** yes — with the eval lead and with whoever owns our cost dashboard.

## What lands
- "Hard constraints are a gate, not a weight." That one line justifies the whole post. A weighted score with no authorization term will always pick the leak.
- Raising the success floor from 0.90 to 0.93 and getting a new decision from the same stored data is a concrete reason to keep the raw dimensions.
- "A cheap run that ended in human review is not a cheap run." Charging cost against the run's final outcome is the part most teams skip.

## Where I got lost or rolled my eyes
- "Remove dominated policies." The resource vector has eleven dimensions. With that many, almost nothing is dominated, so the frontier grows to cover nearly every candidate. The example works because it uses about six columns. Say which dimensions you actually run the dominance check on.
- "With a success floor ... of 0.90 ... Then the tests raise the success floor to 0.93." On a few hundred eval tasks, 0.90 and 0.93 are within noise of each other. Confidence intervals only show up two sections later, and the frontier never uses them. Dominance on point estimates can drop a policy that is only behind by chance. Of all the failure modes here, this is the one I haven't seen anyone discuss, and the post walks right past it.
- "Three runs in the evaluation also answered with documents the user was not allowed to see." How did the eval detect that? Measuring authorization violations needs per-document ACL labels in the eval set. That is a real requirement, and the post treats it as free.
- Pareto frontiers and constraint-then-optimize are textbook multi-objective optimization. That's fine, but say so in one line, or a skeptical reader will think you are presenting it as new.

## Missing for me
- A small table of the four policies with their numbers, so I can check the dominance claims myself instead of trusting "better on several."
- One sentence on how authorization violations are labeled and scored in the eval set.
- Dominance with uncertainty: treat a policy as dominated only if its interval is worse, not just its mean.

## Top 3 edits (ranked)
1. Make the frontier noise-aware. Move the repeated-runs and confidence-interval point into "Gate first, then compare," and show that a 0.90 vs 0.93 floor only means something with intervals attached.
2. Add the four-policy table next to the Go excerpt.
3. Say plainly that dominance across eleven dimensions keeps almost every policy on the frontier, and name the few dimensions you actually compare on per task class.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
