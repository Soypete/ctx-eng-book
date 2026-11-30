## Editor Review — book/substack/ch11.05-authorization-coverage-and-necessary-access/draft.md (Post mode)

### Verdict
ship (after the in-place fixes below; no open cohesion findings)

### Concept trace
Helper output: `term-trace.txt` (same folder). No cold-read subagent was available in this run, so the trace below is from a top-to-bottom read plus the helper.

| term | first use | explained at | status |
|---|---|---|---|
| `SELECT *` | L8 | common SQL for the audience | ok |
| context | L12 | L12, "everything we put in front of a model so it can do one job" | ok |
| previous post (read vs. act) | L12 | L12, one-sentence bridge that stands alone | ok |
| agent | L16 | L16 | ok |
| host | L16 | L16 | ok |
| authorization | L20 | L20 | ok |
| least privilege | L20 | L20, same sentence | ok |
| data minimization | L22 | L22 | ok |
| necessary access | L24 | L24 (contrasted with least privilege), formalized L28–33 | ok |
| "the book" | L28 | L28, now "the book this series comes from" | fixed |
| necessary-access precision | L28 | L30–33 formula; flagged as proposed terminology | ok |
| item | L31 | L35 | ok (formula is read as a whole before the definition; acceptable) |
| task plan | L37 | L37 | ok |
| required slots | L37 | L37, parenthetical example | ok |
| unauthorized inclusion | L39 | L39 | ok |
| policy gate | L41 | L41, now defined in place ("the host check that drops any item the policy does not allow") | fixed — was used before explained (first definition only in the diagram) |
| projection | L43 caption, L49 | L37 "field projection", L49 | ok |
| progressive retrieval | L53 | L53 | ok |
| coverage | L61 | L61 | ok |
| safe abstention | L61 | L61 | ok |
| companion Go example | L63 | L63, describes the fixture | ok |
| `p`, `plan`, `r`, `present` in snippet | L74–80 | before the snippet, `p`, `plan`, `r` now named; `present` is self-evident | fixed |
| fixtures | L87 | common testing vocabulary; L93 lists them | ok |
| UNIX | L104 | common; next-post pointer only | ok |

Introduction order this piece needs: concrete over-retrieval → context / series bridge → agent and host → authorization vs. data minimization → necessary access → metric and item → task plan → unauthorized inclusion is separate → policy gate → bound before retrieval (projection, tool design) → coverage → companion example and snippet → what to log → guidelines → next post.

### Findings (most severe first)
1. [cohesion] L41: "policy gate" was used as if known; its only explanation was the diagram. → Define it in one clause where it first appears. → **fixed in draft**.
2. [cohesion] L71–73: the Go excerpt used `p`, `plan`, `r` without saying what they are. → Name them before the fence. → **fixed in draft**.
3. [cohesion] L28: "the book" leaked author context to a Substack reader. → "the book this series comes from". → **fixed in draft**.
4. [evidence] L93: an earlier wording ("cover most of the ways I have seen…") implied an experiential frequency claim the module does not support. → Reworded to a neutral claim. → **fixed in draft**.
5. [evidence, minor] L8, L24, L71: the 50 orders / 200 fields / 197 figures are from the invented example, not research. The module's own number is "a thousand records while a task requires three" (L24 keeps it). → Keep the invented numbers tied to the example; don't present them as measured. → author/Astra.
6. [argument, minor] L87: the example applies projection after the gate on an in-memory list, while the post argues projection belongs in the query. The draft says this explicitly. → Keep that caveat through the rewrite. → Astra.

### What's working
- The hook is concrete and quietly unsettling: nothing broke, and that is the problem.
- The bridge (L12) restates the previous post's point in one sentence and does not reuse its payment/refund-execution hook.
- "Report unauthorized inclusion separately" gets its own beat, its own diagram exit, and its own test — the module's most important rule survives.
- The three-run output (L66–68) makes minimization vs. sufficiency visible without prose.
- The metric is clearly labeled as proposed book terminology, and the limits of the denominator are stated (L87).
- Close points to the next post (small composable systems) without depending on it.

### Next step
Run the three persona reviews on `draft.md`.
