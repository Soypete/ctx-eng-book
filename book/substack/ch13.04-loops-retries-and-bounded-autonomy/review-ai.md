# AI engineer review — Your Agent Loop Needs an Exit Policy

**Would I finish it?** yes — the opening is the exact failure I've debugged, and the switch statement keeps it from drifting into theory.
**Would I share it?** yes — with the people on my team who own our agent harness, especially whoever set `max_iterations=50` and called it done.

## What lands
- "An iteration limit keeps the bill finite. It does not make a loop productive." That's the thesis, and it's right.
- The decision table (model can / software must) is the clearest version of "proposals, not authority" I've seen in a while.
- Separating *no progress* from *iteration limit* as terminal states. That really is the 2 a.m. difference.
- Treating ambiguous side effects as `needs_reconciliation` and not as failures. Most agent frameworks get this wrong.

## Where I got lost or rolled my eyes
- "a validation error went away, or a plan step completed" counts as progress in the prose, but then "The `record` function only counts newly filled required outcomes as progress." Which is it? If a fixed validation error doesn't count, the refund agent that corrects its amount on try two looks stuck.
- "nothing new has been filled in for a bounded number of steps." Research and coding agents often spend many steps reading files or searching before they fill anything. A window of three kills those runs. You need to say how exploration steps fit in, or that this policy is for tasks with a short list of things to check.
- "A model grading its own answer is a signal, not a completion oracle." I agree, but this is a claim with nothing behind it. There's published work on LLM self-correction failing without outside feedback. Cite it.
- Most of the retry section (backoff, jitter, circuit breakers, retry budgets) is standard SRE practice. That's fine, but say so. The new part is that a model's *claim* is never a terminal state. Lead with that so I don't file the post as "retries, relabeled."
- "Then test that the summary didn't drop something the next decision needs." How? This is the hard eval problem, and it gets one sentence.

## Missing for me
- A cheap detector for repeated calls: hash each tool name and its arguments, and exit after N identical proposals. It's the most direct fix for the opening bug, and the post never names it.
- Who confirms that a required outcome holds? A tool result? A deterministic check? The post says "software confirms" but never shows the check.
- The "a human needs to look" exit is in the list but not in the switch. Show the escalation state.

## Top 3 edits (ranked)
1. Make the prose and the code agree on what counts as progress, and say how exploration steps are treated under the no-progress window.
2. Add a duplicate-proposal check next to the no-progress window. Name it as the fix for the refund loop.
3. Back up the self-grading claim with a citation, and say plainly which parts are classic reliability engineering and which part is new.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
