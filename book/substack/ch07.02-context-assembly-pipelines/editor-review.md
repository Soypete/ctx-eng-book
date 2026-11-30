## Editor Review — ch07.02-context-assembly-pipelines/draft.md (Post mode)

### Verdict

**ship to Phase 1 persona review** (after the fixes below). Not a publication or Phase 2 approval. Reviewed 2026-11-29.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py`; the raw candidate list is in `term-trace.txt`. Line numbers refer to the fixed draft. No cold-read subagent was available in this run, so the trace is a manual read; the persona reviews serve as the cold read.

| term | first use | explained at | status |
|---|---|---|---|
| token budget | L10 | L10 (share of the input window set aside for retrieved material) | fixed: was used at L10, defined at L20 |
| context assembly pipeline | L14 | L14 (thesis sentence: task → plan → context + manifest) | ok |
| manifest | L14 | L14 gloss ("records how that context was built"), full definition L83 | ok |
| retrieval plan | L14 | L26 | ok: L14 names it inside the thesis, L26 defines it before any use that depends on it |
| required / optional | L26 | L26 (with the refund example) | ok |
| tenant | L31 | L31 (customer organization or workspace) | fixed: was undefined |
| typed outcome (`ok` … `error`) | L45 | L45 | ok |
| top-k | L51 | L51 | ok |
| ranker | L53 | L53 | fixed: now glossed in place |
| `res`, `spec`, `entry` (code) | L58 | L55 | fixed: the excerpt used identifiers the prose never named |
| assembler / pipeline | L55, L100 | — | fixed: "assembler" was a second name for the pipeline; now "pipeline" throughout the prose |
| prompt injection | L75 | L75 | ok |
| access list, allowlist | L79 | L79 (in context) | ok for this audience |

Introduction order the post needs: the concatenation failure → token budget → pipeline thesis (plan, context, manifest) → retrieval plan (required/optional, scope) → typed outcomes and the stop/degrade/proceed decision → role budgets and ranking → serialization as data → the manifest as evidence and a test surface.

### Findings (most severe first)

1. [cohesion, fixed] L10/L20: "token budget" did the work in the hook before it was defined in the next section. The definition moved into the hook.
2. [cohesion, fixed] L31: "tenant" was used without explanation. Glossed in place.
3. [cohesion, fixed] L55–58: the code excerpt used `res`, `spec`, and `entry`, which the reader had never seen. One sentence before the excerpt now names them.
4. [cohesion, fixed] L55/L100: "assembler" and "pipeline" were two names for one thing. The prose now says "pipeline" (the code keeps `assemble`).
5. [argument, fixed] L53: "required sources first" described a priority order the example does not implement; the example uses per-source reservations. The prose now says "a protected share … a capped share", which matches the code and the module.
6. [argument, fixed] L51: the top-k sentence claimed top-k is "how" the hook's failure happened, but the hook's failure was arrival order. It now calls top-k arrival order with a nicer name.
7. [flow, fixed] L75: "That's the defense against prompt injection" pointed at a statement ("documents are untrusted"), not at a defense. Reworded.
8. [evidence] The post adds no numbers beyond the example's own output (limit 80, used 49), which `python3 assembly.py` reproduces. The claims about ranking, metadata routing, access lists, and raw scores come from the module (ch07.02 "Rank, Resolve, and Budget" and "Decide Where Each Piece of Metadata Goes"). The module's internal curriculum anchor (`07_Agentic_Retrieval`) and chapter cross-references are deliberately left out.
9. [altitude, minor] L63: the excerpt's `excluded.append` line is about 100 characters and may wrap on mobile. Acceptable; Astra may shorten it only if the code changes to match.

### Neighbor check

- Previous (ch07.01, "An Empty Result Is Not a Failed Query"): its hook was a timeout turned into an empty list. This post's hook is different (a budget cut drops the policy), and it bridges in one sentence (L14) without depending on that post. Its close promised "an executable context-assembly pipeline that emits both the model's input and a record of how it was built"; this post delivers exactly that.
- Next (ch07.03, freshness, consistency, and partial failure): the close (L102) points to task-defined freshness and consistency and to answering when only some sources respond, which matches the ch07.03 outline.
- Series is named and linked (L14, L102). Length is about 1,480 words, within 900–1,600.

### What's working

- The hook is a concrete failure, and the companion test reproduces it (`test_naive_concatenation_lets_search_crowd_out_policy`).
- The "four different bugs with four different owners" paragraph carries the module's case for a manifest in reader terms.
- Six imperative, testable guidelines, each traceable to a section and most backed by a test in the example.
- The diagram caption tells the reader what to notice (the manifest's three inputs).

### Next step

Run the three independent persona reviews on the draft.
