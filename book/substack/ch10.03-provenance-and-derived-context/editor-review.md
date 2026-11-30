## Editor Review — ch10.03-provenance-and-derived-context/draft.md (Post mode)

### Verdict

**ship** (for persona review). Phase 1 pass, 2026-11-29. Six cohesion findings were fixed in the draft; none remain open. Line numbers refer to `draft.md` after the fixes.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. No cold-read subagent was available in this run, so the trace is from a single (contaminated) reader; the persona reviews should act as the cold read.

| term | first use | explained at | status |
|---|---|---|---|
| embedding | L10 | L10 (parenthetical: the vector the search index uses) | fixed (was never explained) |
| support rep (human) vs assistant | L8 | L8 | fixed (was "a different agent", ambiguous with AI agents) |
| context item | L18 | L18 | explained at introduction |
| derived context | L18 | L18 | explained at introduction |
| purpose / retention / tenant | L24–26 | L24–26 | fixed (tenant was used at L28 before the list; list moved above) |
| child / parents | L28 | L28 | fixed (was used without definition) |
| provenance | L32 | L32 | explained at introduction |
| lineage | L34 | L34 ("the stored version of that path") | explained at introduction |
| `transform`, `policy_decision` | L41–42 | L48 | explained right after the record |
| tombstone | L50 (diagram) | L50 | fixed (was defined at L73, after the diagram used it) |
| companion example, `p`, `child`, `ErrMixedTenants`, `intersect` | L58–70 | L58 and inline comments | fixed (`p`/`child` now named before the excerpt) |
| replay | L79 | L81 | fixed ("an assembly" replaced with plain wording) |
| deletion / descendant | L50, L83 | L83 | explained in context |
| orphaned items | L85 | L85 | fixed (was never explained) |

Introduction order: deleted-ticket failure → context item → derived context → purpose/retention/tenant → child/parents → provenance → lineage record → tombstone → diagram → inheritance code → replay → deletion → evaluation → lineage is not proof → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L22–28: "tenant" and "purpose" were used in the inheritance paragraph before the three-term list defined them. The list now comes first.
2. [cohesion, fixed] L50/L73: the diagram shows tombstoning before the post defined "tombstone". Definition moved above the diagram.
3. [cohesion, fixed] L28: "child" and "parents" were used without definition; one sentence now names them.
4. [cohesion, fixed] L10, L81, L85: "embedding", "an assembly", and "orphaned items" were unexplained; each now has a plain-words gloss or rewording.
5. [cohesion, fixed] L8: "a different agent" read as an AI agent in an AI post; now "support rep".
6. [altitude, fixed] L58: the excerpt's `p` and `child` were unnamed; the lead-in sentence now says what they are.
7. [evidence, note] No numbers or citations. The deleted-ticket scenario is explicitly invented; the "30 days" and purpose names are example data from the companion code. The lineage record JSON, inheritance rule, replay/deletion design, test list, and metrics all come from the module. The module's Lexicon/Semantics/Pragmatics framing and its references to "the curriculum" were deliberately dropped as internal context.

### Neighbor check

- Series: L12 names the series and links it.
- Bridge in: L12 summarizes the previous post (ch10.02 scoped hydration: authorization shapes what each store may return before ranking or caching) in one sentence without depending on it. The ch10.02 draft did not exist yet; the bridge and hook were written from its outline and module, and the hook (deletion surviving in derived items) does not reuse ch10.02's subject (unauthorized candidates and caches).
- Bridge out: L100 points to ch10.04 (access vs. use: authorized data used for the wrong purpose), matching its outline.

### Code

`book/examples/ch10.03-provenance-and-derived-context/`: excerpt (L60–71, 11 lines) matches `main.go` verbatim. `gofmt -l .` clean, `go vet .`, `go test .` (4 tests), and `go run .` pass.

### What's working

- One argument from hook to close: derived context keeps its parents' restrictions, and lineage is what lets you delete, correct, and explain it.
- The diagram caption names the two things to notice (purpose not inherited; deletion follows lineage).
- "Lineage is not proof" keeps the module's caution without hedging every section.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Run the three persona reviews on `draft.md`.
