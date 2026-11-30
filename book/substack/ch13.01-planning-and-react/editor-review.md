## Editor Review — book/substack/ch13.01-planning-and-react/draft.md (Post mode)

### Verdict
ship (for persona review). The cohesion findings below were fixed in `draft.md` during this pass; nothing worse than minor remains.

### Concept trace
Helper output: `term-trace.txt` (same folder). Line numbers refer to the current `draft.md`.

| term | first use | explained at | status |
|---|---|---|---|
| context | L12 | L12 ("everything we put in front of a model so it can do one job") | ok |
| `publish_summary` / tool call | L8 | L8 (scene shows it is a function the code runs); "tool" defined L16 | ok |
| the loop | L12 (was "the loop that decides which executor runs") | L16 | fixed: L12 now says "the code around the model that decides which tool runs" |
| executor (carried from the previous post) | L12, L29 | never | fixed: removed; L29 now says "Trusted code runs the tool" |
| agent | L16 | L16 | ok |
| tool | L16 | L16 | ok |
| harness | L18 | L18 ("I call that surrounding code the harness") | ok; one name used throughout |
| ReAct | L24 | L24, with citation | ok |
| proposal / proposes | L27 | L27, contrasted with state at L32 | ok |
| observation | L30 | L30 | ok |
| typed (proposal) | L30, L36 | L36 | fixed: L36 now explains a typed proposal as a structured object with fixed fields, not a sentence |
| allowlist | L36 | L36 | ok |
| idempotency key | L36 | L36 | ok |
| `key` (code identifier) | L68 excerpt | L66 | fixed: sentence added before the excerpt |
| step budget | L66 | L66 | fixed: defined inline as a cap on proposals per run |
| plan | L44 | L44 | ok |
| compaction | L44 | L44 | ok |
| plan version / stale | L50 (JSON), L60 | L60 | ok |
| tree search | heading "Plan refinement before tree search" | L105 explains search, but after the heading used the term | fixed: heading renamed "Earn the complexity" |
| evaluator | L105 | L105 ("an evaluator you trust" scoring candidates) | ok |

Introduction order this piece needs: context → agent → tool → harness → ReAct loop → proposal vs observation → typed proposal / allowlist / idempotency key → plan as versioned state → the companion example → refinement vs search → framework checklist → guidelines.

### Findings (most severe first)
1. [cohesion] L12: "the loop that decides which executor runs at all" leaned on the previous post's term "executor" and on "loop" before the agent loop was defined. → Fixed: rephrased to "the code around the model that decides which tool runs at all." → done (Claude)
2. [cohesion] L30/L36: "typed proposal" and "typed observation" were used without saying what typed means, and the whole argument rests on proposal-as-data versus proposal-as-text. → Fixed: one clause at L36. → done
3. [cohesion] L66–L69: the code excerpt used `key` and the narration assumed "step budget" without definition. → Fixed: one sentence each before the excerpt. → done
4. [flow] L101 heading: "Plan refinement before tree search" named a technique before explaining it, and the section also carries the framework checklist and the non-agent paragraph, which the heading did not cover. → Fixed: renamed "Earn the complexity," which covers search, frameworks, and the non-agent note. → done
5. [altitude] L68–L82: the excerpt shows only the replay, dependency, and approval checks; the stale-version and allowlist checks are described in prose to stay within 15 lines. Acceptable; the README lists all seven checks in order. → no action
6. [voice] L109: the framework checklist is a long run-on sentence of seven items. Minor; consider a bulleted list if the post runs short, or let Astra tighten it. → author / Astra
7. [process] Cold-read subagent not run (no subagent available in this batch run). The persona reviews in step 5 will act as the cold read. → substack-prep step 5

### Cohesion with neighbors
- Series framing at L12 ("part of my context engineering series", with link).
- Bridge from ch12.04 (task workspaces and secrets) in one sentence at L12 that does not depend on having read it; the ch12.04 draft did not exist at drafting time, so the bridge was written from its outline and avoids its hook (workspace layout and secret handles).
- Points to ch13.02 (harnesses and state machines) in the close, matching that module's argument.

### Argument and evidence
- Title claim ("Your Agent Is a Workflow in a Trench Coat") is reached: the post defines the harness, shows ReAct as checkpoints, persists the plan as versioned state, and proves the checks in code.
- Only external citation is ReAct (Yao et al., 2022), which matches the module. No numbers beyond the example's own output. The opening contract scenario is invented and framed as "Picture...".
- The outline's conclusion (also applies to extraction and classification) is kept in one sentence near the end.

### What's working
- The opening failure is reused as the code example, so the run log proves the hook wrong line by line.
- "A proposal is not workflow state; an observation is not automatically a success" lands the core distinction early.
- Diagram caption ("the model's box has exactly one exit") tells the reader what to notice.
- Guidelines are each testable and traceable to a section.

### Next step
Run the three persona reviews (substack-prep step 5) on this draft.
