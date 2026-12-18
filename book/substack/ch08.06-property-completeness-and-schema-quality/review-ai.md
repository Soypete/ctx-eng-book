# AI engineer review — Missing Is Not One State

**Would I finish it?** yes. The green-dashboard opening is a failure I've seen happen, and the switch statement is short enough to read.
**Would I share it?** yes, with the people on my team who own retrieval and graph ingestion, mainly for the "withheld is not a defect" point.

## What lands
- "The metric asked for values, and the team produced values." That's Goodhart's law applied to the data layer, and it's the right frame for LLM backfills.
- Changing the denominator to a competency question is a good, concrete move. `3/4 (schema employee-v3)` is a reporting format I would adopt.
- Splitting withheld from the defect bucket is the most useful idea here. The salary-grant story shows exactly how an access bug gets dressed up as a data-quality win.
- The loop runs over the task's requirements, not the entity's fields. That one sentence is the whole design.

## Where I got lost or rolled my eyes
- "These are the states I keep separate." This is old work with a new label: SQL NULL debates, Codd's two kinds of missing value, HL7/FHIR `nullFlavor` and `data-absent-reason`. Naming the prior art would earn trust. Leaving it out makes the list look invented.
- "is where a withheld property leaks if nobody checked it there." This is the one AI-specific part, and it gets two sentences. The failure mode I haven't seen handled is how each state is *rendered to the model*. If you omit a withheld or unknown field, the model fills the gap with a guess. If you render `salary: [withheld]`, you've told the caller the value exists. Either choice changes the answers. The post doesn't pick one.
- "Don't assume that higher completeness predicts better answers; check it." How? No eval, no metric, no example of tracing a wrong answer back to a property. To me this is hand-waving about evals.
- `case accepts(req, s):`. `accepts` is never shown, and the readiness rule ("3/4 and ready") is never stated. Does withheld count in the denominator? It looks like it does.
- The domains jump around: employees, then `Assignment` homework, then `Professor`. Pick one.

## Missing for me
- A serializer snippet showing what the model actually receives for each of the seven states, plus a test asserting the model doesn't invent a value for unknown or withheld.
- One small eval sketch: a set of competency questions, answer accuracy against completeness per entity type.
- For guideline 5, how provenance attaches to model-extracted values so the "no source record" check can actually run.

## Top 3 edits (ranked)
1. Expand the serializer section into a short subsection with code: how each state is rendered in context (omit, a typed placeholder, or an explicit "unknown"), the tradeoff between leaking existence and inviting hallucination, and the test that enforces it.
2. Show `accepts` and spell out the readiness rule, including whether withheld counts toward the denominator.
3. Credit the prior art (SQL NULL, FHIR data-absent-reason) in one sentence, then say what's new here: task-relative denominators and treating access as a state separate from defects.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
