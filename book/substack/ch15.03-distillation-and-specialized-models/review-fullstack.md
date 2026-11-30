# Full-stack engineer review — Promote the Cheapest Model That Passes

**Would I finish it?** yes. The opening (the model that wins on average and misses four in ten Portuguese tickets) is a bug I've shipped in other forms, and the Go snippet lands fast.
**Would I share it?** yes, with the teammate who keeps proposing "let's just swap to the mini model to cut the bill."

## What lands
- "cost per success: what you pay per correctly handled request, not per call." That's a metric I can add to my dashboard this week, and it ends the "cheaper per token" argument.
- The `!ok` branch: "An unmeasured slice is an unsupported slice, not a pass." That's the exact shape of a missing-test bug, and it reads like real code review.
- "In the example, the winner isn't a language model at all. It's a routing classifier." This is the most useful line in the post for me.
- Shadow and canary are things I already do for services, so the promotion path makes sense right away.

## Where I got lost or rolled my eyes
- "The foundational version trains the student on the teacher's softened output probabilities..." I skimmed this. I will never train a student with soft labels. One sentence is enough here, and the Hinton citation can go in a link.
- "Each candidate is measured as the thing you would deploy: same quantization, same context length..." I call a hosted API. What does "same quantization" mean for me? Either say this section is about self-hosting or tell API users what the equivalent is (same model version string, same prompt, same max tokens).
- "The teacher, or another fallback, stays available for the requests the student abstains on." How does my service know the student abstained? A confidence threshold? An "unknown" label? A schema-validation failure? This is the part I'd have to write, and it isn't shown.
- "record the teacher version, how targets were generated, a fingerprint of the student's training data..." Where does that go? A row in Postgres, a YAML file next to the deploy, a model registry? Six fields with no home.

## Missing for me
- The routing code: a small handler that calls the classifier, checks confidence, and falls back to the teacher workflow. That's the Monday change.
- One sample table of the four candidates (pooled rate, the three slice rates, p95, cost per success). I want to see the student "win" and fail in one view; right now I have to piece it together from prose.
- How to cap a canary share by request (feature flag, hash on ticket ID).

## Top 3 edits (ranked)
1. Add the four-candidate results table right after "Averages hide the failure," with the failing Portuguese cell marked, so the main point is visible in one glance.
2. Show how abstention and fallback work at request time: a short snippet or a few concrete lines (confidence below X or invalid output, so send it to the teacher workflow).
3. Cut the soft-label distillation detail to one sentence, and add one line on what "benchmark the deployed artifact" means for teams using a hosted API.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
