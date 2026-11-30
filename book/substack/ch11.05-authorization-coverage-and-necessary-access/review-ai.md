# AI engineer review — Allowed Is Not the Same as Needed

**Would I finish it?** yes. The refund opener and the 200 / 3 / 1 output table make a gap I see in real agents easy to see, and the post is short.
**Would I share it?** yes, with the team building our support agent and whoever owns its eval suite. I'd add a note that the metric is context precision with a policy filter.

## What lands
- "Report unauthorized inclusion separately." This is the best idea in the post. A blended score that hides one leaked salary field is exactly the kind of eval bug I've shipped.
- The `switch` ordering (`!p.Allowed` before `plan.Required`) is a concrete, testable way to say "policy beats necessity."
- "A reasoning trace that says 'I only need the last three orders' is not an enforcement mechanism." Correct, and people need to hear it.
- The starved run. Showing that a precision of 1.0 can still be useless keeps the metric honest.

## Where I got lost or rolled my eyes
- "necessary-access precision = authorized and task-necessary included items / included items". This is context precision (RAGAS and others) with a policy filter added. Calling it "my proposed terminology" without naming that link makes it look like a relabel. Say what is actually new: the reviewed plan as ground truth, and the separate count for unauthorized items.
- "The gate drops it, and the scorer lists it as unauthorized." If the gate dropped it, how is it in `included`? Either the test bypasses the gate to check the scorer, or the scorer reads pre-gate items. As written, the two halves of the sentence contradict each other.
- "You can get the first one perfect and still ship 197 fields of exposure per request." The 197 shows up before the reader has seen the example, so it reads like a made-up number.
- "bytes and tokens (as cost, not as quality)". I disagree. Irrelevant context hurts answers through distraction and lost-in-the-middle effects. That is the strongest reason an AI engineer would adopt this, and the post gives it away.

## Missing for me
- What happens with MCP or third-party tools I don't control, where the tool returns the whole record no matter what. Is there a projection step in the host after the call and before the prompt?
- Prompt-injection surface. Every extra free-text field, like an address or an order note, is more attacker-controlled text in context. One sentence would make minimization a security control and not only a tidiness measure.
- How item identity works. If the agent fetches the right fields from the wrong three orders, does precision catch it? A plan slot like "the totals of the three orders in question" needs bound parameters, and the post doesn't show that.

## Top 3 edits (ranked)
1. Fix the gate/scorer contradiction in the payroll test sentence. Say whether the scorer sees pre-gate or post-gate items.
2. Name context precision and recall, then state plainly what this metric adds: plan-derived ground truth and a separate unauthorized count.
3. Replace "as cost, not as quality" with a line that extra context also hurts answer quality and widens the injection surface. Add one sentence on projecting the output of tools you don't own.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
