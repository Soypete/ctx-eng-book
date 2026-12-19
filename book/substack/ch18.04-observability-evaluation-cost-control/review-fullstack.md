# Full-stack engineer review — The Agent Is Optional. The Boundaries Aren't.

**Would I finish it?** yes — three jobs that "succeeded" and were all wrong is a strong opening, and the ending is warm without being mushy.
**Would I share it?** yes — with my team lead, mainly for the rejected "read more" option.

## What lands
- "'Succeeded' is the job's opinion of itself."
- Rejecting the version with the most passes. I'd use that table in a planning meeting.
- "Which boundary does it make stronger, and which number would show it?"

## Where I got lost or rolled my eyes
- "which policy was in force" is how the text describes the trusted record. The code compares with `t.Current[m.Source]`. Those aren't the same. If I follow guideline 1, "Pick one from last week," and the policy changed yesterday, a correct run gets blamed for reading an old version. I need the version in force *when the run happened*, and this manifest has no timestamp to look it up with.
- "a person's label for who the document was really about." So `diagnose` needs a human to have already checked the run. That's fine for investigating a known bad one. It can't find bad runs among thousands, and the post doesn't say which job it's for.
- The `switch` returns the first failure. A run with a stale policy *and* a forbidden action gets reported as "Lexicon" only, and I'd fix the less scary half.

## Missing for me
- How this relates to the logs and traces I already have. Is a manifest a new table, or a summary row built from them?

## Top 3 edits (ranked)
1. Add a start time to the manifest and compare with the version in force at that time. If the example stays simple, say under the code that `Current` means "current when this run started" and that a real lookup needs the timestamp.
2. Say when `diagnose` runs: on a run someone already flagged or sampled for review. Then note which checks can run on every job without a person (version and permission) and which can't (subject).
3. Add one sentence after the code saying it stops at the first failed boundary, and that a real report should list every one.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
