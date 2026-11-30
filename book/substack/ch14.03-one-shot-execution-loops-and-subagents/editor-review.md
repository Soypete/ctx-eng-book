## Editor Review — book/substack/ch14.03-one-shot-execution-loops-and-subagents/draft.md (Post mode)

### Verdict
ship (after the in-place fixes below; the draft was **revise** on first pass)

Line numbers refer to the fixed draft. Raw helper output: `term-trace.txt` (run on the
pre-fix draft). No cold-read subagent was available in this run, so the trace below is a
single read; the persona reviews are the first outside read.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| agent | L8 | L10 (one sentence: model proposes action, sees result, loops) | ok (same paragraph as the hook) |
| context | L10 | L10 (parenthetical: everything the model reads on that call) | fixed — was unexplained |
| one-shot | L18 | L18 ("a single model call per task") | fixed — was defined at L36, after first use |
| expected step executions / recovery / human review cost | L22 formula | L28 | ok (formula then gloss) |
| traces | L28 | L28 (parenthetical) | fixed — was unexplained |
| bounded loop / progress rule | L34 | L38–40 | ok |
| `attempt`, `Observation` | L46 | L46 | ok |
| the companion Go example | L46 | L46 (says it has no model, links folder) | ok |
| parent / workers / subagents | L69 | L69 | ok |
| provenance | L73 | L73 | ok |
| `Merge` | L75 | L75 | ok |
| tree (delegation tree) | L77 | L77 ("a parent with workers... forms a tree") | fixed — was used without setup |
| external effects | L77 | L77 (writes, messages, payments) | fixed |
| attenuation | L77 | L77 | ok |
| quantization | L83 | L83 (parenthetical) | fixed — AI jargon, unexplained |
| tail latency | L85 | L85 | ok |
| API (model) | L96 | — | ok for the audience |

No two-names-for-one-thing issues: "worker" is used throughout after "(often called
subagents)" at L69. No internal references leak (the module's "Chapter 13's progress and
terminal-state controls" was replaced by the post's own progress rule).

Introduction order this piece needs: agent → context → one-shot → expected run cost
(steps, recovery, review) → loop + progress → validation as the exit (diagram) → code →
parent/workers → provenance → merge rule → tree budget + attenuation → memory kinds →
capacity/load testing.

### Findings (most severe first)
1. [cohesion] L18 (was L18/L36): "one-shot" used in the cost section before its definition in the next section → define it at first use. **Fixed.**
2. [cohesion] L77: "Budget the whole tree" assumed the reader pictures parent + workers as a tree → one sentence setting up the tree before the budget list. **Fixed.**
3. [cohesion] L10, L28, L83: "context," "traces," and "quantization" used as terms of art without a gloss → short parentheticals added. **Fixed.**
4. [flow] L81–87: the memory section is the module's third beat and is less tied to the loop/delegation argument than the rest; the opening sentence of L81 now bridges it ("longer contexts and more concurrent workers both consume serving memory"). If personas find it a detour, Astra could trim it to one paragraph → author/Astra.
5. [evidence] L85 originally ended "can fall over at fifty," a number not in the module → replaced with "under real traffic." **Fixed.** All cost numbers live only in the example and are labeled invented in its README.
6. [altitude] L46–63: the excerpt is 14 lines and readable without the full program; `prev` is passed but its use is only visible in the tests. Acceptable; Astra could add "`prev` lets the next attempt see the last defect" if a reviewer trips on it.

### Cohesion with neighbors
- Bridge from previous (ch14.02, retrieval/tool/latency costs; draft not yet written, bridge
  built from its outline): L14 in one sentence, without depending on it; the hook (a looping
  agent) does not reuse ch14.02's deadline framing.
- Series named with a link at L14; next post (ch14.04, local models and routing) pointed to at L96.

### What's working
- The hook is concrete and pays off twice: in the progress rule (L40) and in the test that stops on the repeated `undefined: parseConfig`.
- The post argues against both lazy defaults (endless loops and "just do it in one call"), which is the module's argument.
- "A worker's fluent paragraph is not a merge rule" and the two-to-one MIT/GPL example make the delegation point testable.
- Guidelines are imperative and each traces to a section.

### Next step
Run the three persona reviews on this draft.
