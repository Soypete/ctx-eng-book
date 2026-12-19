# Data engineer review — The Agent Is Optional. The Boundaries Aren't.

**Would I finish it?** yes — two of the three broken jobs are ordinary batch jobs, so for once I'm the audience.
**Would I share it?** yes — with my on-call rotation, mostly for the manifest.

## What lands
- "'Succeeded' is the job's opinion of itself." Going on a sticker.
- The invoice and digest jobs. This is run-level lineage, and it applies to everything I schedule.
- Rejecting the version with the most passes because of a rule written beforehand.

## Where I got lost or rolled my eyes
- `case m.Version != t.Current[m.Source]`. The text says trusted records hold "which policy was in force," but the code compares against "current." I'm reading this the morning after. If v7 was published at 6 a.m. and the run was at 2 a.m., v6 was correct and this blames it anyway. The manifest in the picture has no timestamp, so I can't even check.
- `case m.Subject != t.Subject[m.Run]` needs a person's label for every run. Most runs won't have one. A missing label comes back empty in Go, so every unlabeled run gets reported as a Semantics failure.
- `return` on the first mismatch. A run with an old policy *and* a forbidden email reports only the old policy. I'd want the forbidden email first.

## Missing for me
- Who writes the manifest. If the job writes its own, "records the run didn't write" covers only half of the comparison.

## Top 3 edits (ranked)
1. Add a run time to the manifest and compare against the version in force *at that time*. If the code stays as is, say right below it that "current" must mean current when the run happened.
2. Add a "can't tell" result for runs with no trusted label, or a sentence saying the Semantics check only works on the sample a person has labeled.
3. Say that `diagnose` stops at the first failed boundary, and that a real version should list all of them so an old policy can't hide an action that wasn't allowed.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
