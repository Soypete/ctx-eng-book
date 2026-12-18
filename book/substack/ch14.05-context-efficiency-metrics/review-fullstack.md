# Full-stack engineer review — Fewer Tokens Is Not the Goal

**Would I finish it?** yes. The opening (dashboard green, three leaked documents) is a scenario I could actually ship, and the 0.90 → 0.93 floor flip paid it off.
**Would I share it?** yes, with the teammate who owns our LLM cost dashboard and the PM who keeps asking for "one efficiency number."

## What lands
- "Hard constraints are a gate, not a weight." That's the whole post in one line, and I can write a unit test for it.
- The Go excerpt is short and readable: `Infeasible` returns a reason string and the loop skips the policy. I get it right away.
- "A cheap run that ended in human review is not a cheap run." I'm going to quote this in a planning meeting.
- The diagram is placed where I needed it, right after the frontier definition.

## Where I got lost or rolled my eyes
- "After the gate, `full-context` is removed because `scoped-retrieval` is at least as good on every dimension and better on several." I can't check that claim because I never see the numbers. I had to take the dominance step on faith.
- "Three runs in the evaluation also answered with documents the user was not allowed to see." How did the eval know? In my app that's an auth check per retrieved doc ID against the session's user. The post never says how an authorization violation gets *counted*, and that's the hard part for me.
- The resource vector has eleven fields. "human review" and "recovery work" aren't things my service emits today. What do I log, and where?
- The precompute-vs-fetch section feels like a different post. It's a fine point, but it interrupts the instrumentation thread.
- The DSPy paragraph: I skimmed it. Optimizers aren't on my radar; baselining is, and that gets lost behind the citation.

## Missing for me
- A four-row table of the invented policies (success, violations, p95, cost, tokens, review minutes), so I can do the dominance check myself.
- A sample per-run trace record (JSON or a Go struct) with run ID, policy version, per-source timings, cache status, and final outcome. That's my Monday task, and right now it's a sentence-long list.
- One line on detecting authorization violations in eval: compare returned document IDs to the requesting user's ACL.

## Top 3 edits (ranked)
1. Add the policy table before or right after the Go excerpt, so readers can check the gate, the dominance step, and the floor change themselves.
2. Swap the instrumentation paragraph's list for a short example trace record that ties cost to the run's final outcome.
3. Say how the eval counts an authorization violation, then cut or shrink the precompute section to keep the post on its one argument.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
