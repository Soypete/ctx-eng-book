# Full-stack engineer review — The Model Forgot Is Not a Diagnosis

**Would I finish it?** yes — the preference example offers a useful debugging model without requiring a new platform.
**Would I share it?** yes — with an app team diagnosing inconsistent personalization.

## What lands
- Distinguishing committed storage, retrieval, input inclusion, and model use helps divide an incident among concrete components.
- Scoped SQL is immediately legible, and the limits of the local persistence example are explicit.
- “Email is annoying today” versus an approved setting change makes promotion understandable.

## Where I got lost or rolled my eyes
- “A current preference might therefore include a user ID, tenant ID, channel, source event, effective time, and version.” The excerpt only fetches the single current row; it never shows whether effective time participates in choosing it. A future-dated preference could be the latest write without being active now. The example needs to say whether scheduled preferences are outside its scope.
- “I find three representation labels useful here.” Episodic, semantic, and procedural state introduce another taxonomy after the three kinds of memory. I would skim this unless the labels help locate the original bug.

## Missing for me
- One diagnostic record connecting the preference version committed, version retrieved, and version included in the model request, with a request ID and protected references.
- A short worked incident showing exactly where an old preference entered the response path.

## Top 3 edits (ranked)
1. Add a concrete incident trace that demonstrates how to distinguish a stale read from omitted context and incorrect model use.
2. Clarify whether the example supports only immediately effective preferences, or show the effective-time selection rule.
3. Shorten the second taxonomy and tie each retained term to the same preference incident.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
