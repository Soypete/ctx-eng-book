# AI engineer review — The Model Forgot Is Not a Diagnosis

**Would I finish it?** skim — the fault decomposition is sound, but most of the demonstration stops at familiar database behavior.
**Would I share it?** no — I would want an actual context-versus-model diagnostic before forwarding it to an experienced agent team.

## What lands
- “Increasing retrieval depth cannot repair a write that never committed.” This makes the value of separating failure stages immediately clear.
- The draft carefully distinguishes connection-reopen persistence from production durability and model correctness.

## Where I got lost or rolled my eyes
- “Evaluate model use separately.” That guideline is the most AI-specific part of the promised diagnosis, yet receives no worked example. The reader gets scoped SQL and version checks but no way to distinguish evidence misuse from contradictory context or an ambiguous expected answer.
- “Procedural state records how a task is allowed to proceed, including preconditions and stopping rules.” This blends learned procedural representations with authoritative application policy. The later warning about promotion helps, but the category still needs an authority boundary.

## Missing for me
- One failing invocation with the current preference actually present, a fixed expected behavior, and a replay that isolates selection from generation.
- An example of precedence when the current request conflicts with a retained preference; merely retrieving the newest setting does not establish the correct answer.

## Top 3 edits (ranked)
1. Add a diagnostic table covering failed write, wrong retrieval, context omission, and incorrect model use, with the evidence required to classify each.
2. Demonstrate model-use evaluation with a retained preference and a conflicting one-turn instruction, stating which should win.
3. Separate procedural knowledge from host-enforced authorization and stopping rules rather than grouping them without qualification.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
