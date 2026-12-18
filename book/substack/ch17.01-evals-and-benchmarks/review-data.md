# Data engineer review — A Better Average Is Not Permission to Ship

**Would I finish it?** yes. The release gate reads like a data-quality gate, with tests marked error rather than warn, and that's how my team already thinks.
**Would I share it?** yes. I'd send it to the ML platform folks who keep asking my team for "eval data" without saying what that means.

## What lands
- "Hard constraints are failures no average can buy back." This is a blocking dbt test, applied to AI. It makes sense to me straight away.
- "Version the cases and their labels, and record where each one came from." This is provenance for the eval set itself. Good.
- "Write the acceptance thresholds ... *before* you look at the results" and "Commit the policy with the cases." A data contract for the release decision. I'd adopt this.
- Calling out stale or contaminated labels and keeping "a record of disagreements" is the kind of honesty about lineage I want.

## Where I got lost or rolled my eyes
- "with the same recorded dependency responses (retrieval results, tool replies)". If the candidate *is* a retrieval change, replaying recorded retrieval results means checkpoint 1 is never exercised. When do you replay and when do you run live? The post doesn't say.
- "did it pick the authoritative, current, *authorized* copy". Authoritative according to what? Current as of when? Authorized under which version of the ACL? Without a point-in-time snapshot of the sources and permissions, the same case gives different answers next month, and the case set quietly rots.
- "Lexical coverage and authority" / "Pragmatic authorization". Lexical, semantic and pragmatic are linguistics labels, and nobody defines them. The descriptions after each one are clear, so the labels just get in the way.
- "at acceptable latency and cost". Cost gets one mention. Cases × slices × trials × two versions, plus an LLM judge, adds up to a real compute bill, and the post never sizes it.

## Missing for me
- What one trial record looks like as data: case ID, case version, slice, source snapshot ID, policy version, the result of each checkpoint, judge model version. Showing that as a table schema would tell me what my platform has to store and join.
- One sentence on where results live over time so you can diff gates across releases (it's a warehouse table, not a dashboard screenshot).

## Top 3 edits (ranked)
1. Explain how replayed dependencies square with evaluating context changes. Say what each case pins: a source snapshot, an ACL snapshot, the label version. Then say when the candidate should hit live retrieval instead.
2. Show the trial or result record as a small schema, so "version the cases" turns into something concrete.
3. Rename or gloss the checkpoint labels in plain words (for example "Found the right sources", "Allowed for this user"), and add a line on the cost of trials.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
