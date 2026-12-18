# AI engineer review — The Next Call Has to Earn Its Cost

**Would I finish it?** yes — the "progress is something the code checks, not something the model announces" framing and the `Merge` rule are the parts I'd steal; the memory section is where I started skimming.
**Would I share it?** yes — with teammates who keep adding "reflect and retry" steps or a supervisor agent without an eval showing it helped.

## What lands
- The `no_progress` exit. Most agent loops I review have a max-iterations cap and nothing else; stopping on a repeated defect is a cheap, testable rule.
- "Two workers saying 'MIT' and one saying 'GPL-3.0' with evidence is a conflict... not a two-to-one win." Good, concrete, and correct when workers share the same context and model.
- Attenuated authority down the delegation tree, and recording which worker produced each claim.

## Where I got lost or rolled my eyes
- "Compare designs by expected cost per successful outcome." The formula above it is `expected_run_cost`, not cost per *success*. Nothing in it divides by success rate, so two designs with different pass rates can't actually be compared with it. That's the post's core claim and the math doesn't express it.
- "every extra call has to earn its place with a measured drop in failure." Measured how? No eval set, no sample size, no mention of variance across runs. This is exactly the hand-waving I'd flag in a design review.
- "Comparing defect strings is a crude progress signal." It's worse than crude for anything but a compiler: test output with timestamps, line numbers, or model-generated summaries never repeats exactly, so `seen[obs.Defect]` never fires. Conversely, the same compiler error after a genuinely different edit gets stopped too early. Say what a better signal looks like (normalized error class, or "did the workspace diff change").
- "A supervisor that just asks for another vote has multiplied the context without adding an independent check." Self-consistency voting has real evidence behind it when samples are independent. The claim needs the qualifier "when the voters share the same context."

## Missing for me
- One worked number: e.g. one-shot at 70% pass with a $X recovery versus a verify step at 92%. Without it the cost argument is all frame, no evidence.
- Prompt caching gets one clause ("change what is cached"), but it's the biggest reason lap five does not cost what lap one costs. Worth two sentences.
- The memory section reads as a different post. Most readers on API models don't control KV cache or quantization; either tie it to fan-out concurrency explicitly or cut it.

## Top 3 edits (ranked)
1. Fix the formula so it is cost per successful outcome (divide by success rate, or add a failure term), and add one small worked comparison with numbers.
2. Say how "a measured drop in failure" is measured: a fixed eval set, repeated runs, and comparing pass-rate distributions, not single runs.
3. Qualify the defect-string progress signal and the "another vote" dismissal, and name a stronger progress signal than exact string match.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
