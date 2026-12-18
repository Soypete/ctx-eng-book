# AI engineer review — Cited Is Not the Same as Traceable

**Would I finish it?** yes. The naive `6/6` vs contract `2/6` output hooked me, and I wanted to see the gate.
**Would I share it?** yes. I'd send it to the RAG/evals channel, to anyone who thinks a citations array counts as attribution.

## What lands
- "A citation is a pointer, not a lineage." Short, correct, and the per-type evidence list (row key + snapshot, passage revision + locator, graph assertion sources) is more precise than most RAG writing.
- "An authoritative record doesn't need a confidence score." Good pushback on putting confidence on every field.
- Excluded and blocked items still count toward coverage. Most pipelines get this wrong.
- The "What this metric does not tell you" section. Keeping provenance and claim support apart is the right call.

## Where I got lost or rolled my eyes
- "What you do with a nonconforming item should depend on ... its role: background, evidence ..., or input to an action." In an agent loop I don't know the role when I assemble the context. The model decides later which retrieved item drives a tool call. If the gate only runs at assembly, an item labeled "background" can still end up driving an action. That's the failure mode I haven't seen handled, and the post skips it.
- `default: return Exclude`. An unknown or mistyped role (`"Action"`) gets quietly excluded instead of blocked. For a governance gate I'd want an unknown role to fail closed and get flagged.
- "having someone review whether the evidence actually supports each one." Human review doesn't scale, and the post never mentions the usual approach: NLI or an LLM judge, calibrated against a human-labeled sample. On evals, this is the part that feels hand-waved.
- "replay them (rerun an old request exactly as it ran)." With sampled model output, you can't get it exactly. Say you replay the inputs (sources, transformation versions, manifest) and not the output.
- "a deploy fails when the per-type numbers regress." Regress against what baseline? With small denominators like `0/2`, one item flips the gate. Give a threshold or a minimum n.

## Missing for me
- One sentence on prior art (W3C PROV, OpenLineage) and what's actually new here: per-item checks at assembly time, plus gating by consequence. Without it, a skeptic will read this as data lineage with a new label.
- Deletion propagation into places that aren't caches: conversation history, agent memory, eval datasets, fine-tuning sets.
- What a single assembly manifest entry looks like (one JSON line).

## Top 3 edits (ranked)
1. Add a paragraph saying the gate also has to run at tool-call time: re-check lineage on the specific items the action depends on before the action runs, not only at assembly.
2. Make the claim-support measurement concrete (an NLI/LLM judge with human calibration and its known failure modes), and define replay as replaying the inputs.
3. Make `Gate`'s default fail closed for unknown roles, and add one line placing this next to PROV/OpenLineage so the novelty claim is honest.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
