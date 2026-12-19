# AI engineer review — The Agent Is Optional. The Boundaries Aren't.

**Would I finish it?** skim — good opening and good table, but the middle is a three-way `switch` carrying a lot of theory.
**Would I share it?** no — I'd send the posts it summarizes instead.

## What lands
- Three `succeeded` jobs, all wrong, two with no agent. Refreshing in an agent-everything year.
- "A run can't catch its own stale policy, because as far as it knows v6 *is* the policy."
- Rejecting the version with the most passes, by a rule written beforehand.

## Where I got lost or rolled my eyes
- "One of its runs read a document that user isn't allowed to see." Then retrieval isn't filtering by permission. Reading more didn't create that hole; it exposed it. Rejecting the variant and canarying another leaves the hole open, and today's 0 could be luck over eight cases.
- `diagnose` returns the first failure. A run that read an old policy *and* did something forbidden reports only "Lexicon."
- "The old policy version is the line that explains the refund." It's a lead. Maybe v6 and v7 agree on this order. You'd have to rerun with v7 to know.
- "Lexicon," "Semantics," "Pragmatics." With the first post unread, these are new names for stale source, wrong entity, and missing permission. The plain words in guideline 3 work better.

## Missing for me
- Where `t.Subject` comes from at scale. It's a person's label per run, so this check covers only the runs somebody labeled.

## Top 3 edits (ranked)
1. After rejecting "Read more," add a short paragraph: the forbidden read means the permission filter is missing or broken, so fix it before search runs, add that case to the suite, then test "Read more" again.
2. Make `diagnose` collect every failed boundary, or check permission first. Say in one sentence why stopping at the first failure can hide the worst one.
3. Change the caption to say the old version is the first thing to check, and add the confirming step to the text: rerun the same case with v7 and see whether the decision changes. Add that the subject check needs human labels, so it runs on a sample.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
