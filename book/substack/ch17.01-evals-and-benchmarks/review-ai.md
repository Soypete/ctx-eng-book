# AI engineer review — A Better Average Is Not Permission to Ship

**Would I finish it?** yes — the opening (best answer, from a document the user couldn't see) is the failure I actually worry about, and the post stays on it.
**Would I share it?** yes — with my eval and platform teammates, as the "why our gate isn't one score" link for anyone pushing a new model on its leaderboard number.

## What lands
- "a failure at an earlier checkpoint invalidates the scores after it" plus `FirstFailure` is the useful idea here. Most eval harnesses I've seen score answer quality on trials that already leaked context.
- Writing thresholds down before the run, and three outcomes including "investigate", is pre-registration for evals. It's rarely written down this plainly.
- The LLM-judge paragraph names the right checks: false accept/reject rates, position and length bias, drift when the judge model changes version. "An opinion with an API" will get quoted.
- The post says plainly that the Go example "counts wins instead of computing confidence intervals". I trust it more for that.

## Where I got lost or rolled my eyes
- "with the same recorded dependency responses (retrieval results, tool replies)". If the candidate *is* a retrieval or reranker change (common), replaying recorded retrieval freezes checkpoint 1 and you're testing nothing. Say when you replay and when you run live.
- "Lexical coverage and authority" / "Semantic correctness" / "Pragmatic authorization". The linguistics labels read like a relabel of retrieval / grounding / policy. "Lexical" for checking whether you picked the *authorized* copy is a stretch. Also, authority (1) and authorization (3) overlap, and the opening failure could sit in either.
- "Quantify uncertainty" is in the recipe, but the only numbers are "0.40 to 1.00" and "three paired cases outright" with no trial count. Three wins on a handful of cases is noise. Give one sentence on how many trials and cases make a margin mean something.
- "The order is diagnostic, not a claim that every system is a straight line". For agents that loop (retrieve, act, retrieve again), what does "first failure" mean when step 3 fails before step 1 on the next turn?

## Missing for me
- How checkpoint results get *produced*. Where does the "authorized" label come from: an ACL snapshot taken at case-creation time? This is the hard part, and the post takes it as given.
- Overfitting to your own eval set: you tune prompts against the same versioned cases you gate on. Contamination isn't only a benchmark problem. You need a held-out split.
- A rough answer on trial count per case at nonzero temperature.

## Top 3 edits (ranked)
1. Fix the paired-comparison sentence: say that recorded dependencies isolate model and prompt changes, and that retrieval or tool changes need live, or re-recorded, dependencies per arm.
2. Add the trial and case counts behind "0.40 to 1.00", plus one line on the minimum sample needed before a win margin counts as evidence.
3. Rename the checkpoints or explain the linguistics framing in one sentence, and make clear which checkpoint the opening failure belongs to: authority (1) or authorization (3).

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
