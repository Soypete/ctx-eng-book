## Editor Review — ch07.02-context-assembly-pipelines/post.md (Post mode, Phase 3)

### Verdict

**ship.** No cohesion findings; nothing worse than minor. Reviewed 2026-11-29 against the Astra rewrite (`post.md`). The Phase 1 draft review is superseded by this one; its fixes all carried through the rewrite.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py post.md` and read the post top to bottom. Line numbers refer to `post.md`. No cold-read subagent in this run; the three persona reviews served as the cold read in Phase 1.

| term | first use | explained at | status |
|---|---|---|---|
| token budget | L11 | L11 (space set aside for retrieved material in the model's input) | ok |
| context assembly pipeline | L15 | L15 (thesis sentence) | ok |
| retrieval plan | L15 | L15 (which sources to request and under what constraints) | ok |
| manifest | L15 | L15 (record of how the context was built) | ok |
| source contract | L17 | L17 (what information may support and what its failure means) | ok: the bridge from ch07.01 explains it in one sentence |
| tenant | L29 | L29 (customer organization or workspace) | ok |
| required / conditional / optional | L30 | L27–30 (with the refund example) | ok |
| idempotent reads | L36 | L36 (reads safe to repeat) | ok |
| typed outcome (`ok` … `error`) | L40 | L40 | ok |
| `stop` / `degrade` / proceed | L42 | L42 | ok |
| top-k | L54 | L54 | ok |
| provenance | L56 | L56 | ok |
| ranker | L56 | L56 | ok |
| budget "by role" | L52 (heading) | L58 (policy, user input, tool definitions, output) | ok, minor: heading precedes its gloss by two short paragraphs |
| `res`, `spec`, `entry`, `spent`, `used`, `limit`, `rec`, `i`, `parts`, `serialize`, `tokens` | L63–73 (code) | L60 | ok: every identifier in the excerpt is named before it |
| prompt injection | L84 | L84 | ok |
| allowlist | L86 | L86 | ok |
| agent | L88 | L88 | ok |
| assembly-policy version vs source version | L96 | L102 | ok: the post distinguishes them explicitly |

Introduction order: concatenation failure → token budget → pipeline thesis (plan, context, manifest) → source contract bridge → the plan (scope, required/optional, failure rules) → typed outcomes and stop/degrade/proceed → freshness evidence → diagram → role budgets and ranking → code → serialization as data → manifest as evidence and test surface → guidelines → close. No term is used before it is explained, and there is one name per thing ("pipeline" in prose; the naive "context builder" in the hook is deliberately the thing being replaced).

### Findings (most severe first)

1. [altitude, minor] L68: the `entry["excluded"].append(...)` line is about 100 characters and may wrap on mobile. It matches `book/examples/ch07.02-context-assembly-pipelines/assembly.py` exactly, so leave it unless the example changes too.
2. [flow, minor] L52/L58: "Budget by role" names the idea in the heading; the roles (policy, user input, tool definitions, output) arrive two paragraphs later. Readable as is.
3. [voice, minor] L86: "this is a boundary rule, not a measured claim about answer quality" is a hedge stacked on an already-qualified sentence. Optional author trim.

### Evidence check

- The only number in the post is "six" support tickets, which matches the module (L129, "six mediocre searches crowd out one required policy") and the example's fixture.
- Checked against the module: plan contents and the rule that a model may propose optional sources but cannot broaden scope or demote a required source (module L18–25); idempotent reads and a whole-assembly deadline (L115); role/criticality budgets and smaller passages (L121–129); ranker inputs, version, cutoff, tie policy (L134–146); agent-requested observations still scoped by the host (L150–152); trace fields and context hash (L176); metadata destinations, access lists, raw scores as ranking signals not probabilities, allowlist serializer (L180–193); testing assembly independently and refusing to assemble until a source recovers or the user clarifies (L197–199). No new claims.
- The code excerpt (12 lines) is a verbatim slice of `assemble()` in the example; the example's 8 tests pass and the stated test behaviors (crowd-out under concatenation, policy surviving reservations, required timeout/denied/stale stopping) match `test_assembly.py`.

### Neighbor check

- Previous (ch07.01): its close promised "an executable assembly pipeline that produces both the model's input and a record of how it was built." L15–17 deliver that and bridge with one sentence on source contracts, without depending on the earlier post.
- Next (ch07.03): the close points to freshness, consistency, and partial failure changing the decision to proceed, which matches the ch07.03 module.
- Series named and linked (L17, L117). Body is about 1,490 words, within 900–1,600.

### What's working

- The hook is a concrete failure the companion test reproduces, and "No meeting required" lands the stance with light humor.
- "Never queried / no match / excluded / used incorrectly" makes the manifest's value concrete before the manifest table appears.
- The post is honest about the example's limits (word-count tokens, list-position indexes, no deadlines) without stacking caveats.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Mark `ready`. Optional author trims for findings 2–3.
