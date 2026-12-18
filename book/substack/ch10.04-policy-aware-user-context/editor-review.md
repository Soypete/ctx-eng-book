## Editor Review — ch10.04-policy-aware-user-context/draft.md (Post mode)

### Verdict

**ship** (to persona review) — Phase 1 editor pass, 2026-11-29. Four cohesion findings were fixed in the draft (below); no open cohesion findings. Two minor notes remain for the author/Astra.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py draft.md`; raw candidates are in `term-trace.txt`. Manual review below. Line numbers refer to `draft.md` after fixes.

| term | first use | explained at | status |
|---|---|---|---|
| provenance (bridge) | L12 | L12 ("recording where each piece of context came from and what was derived from it") | explained at introduction |
| context | L16 | L16 | explained at introduction |
| purpose | L18 | L18 ("why we are using it right now") | explained at introduction |
| Lexicon / Semantics / Pragmatics | L22–24 | L22–24, each with a plain gloss | explained at introduction |
| host | L30 | L30 | explained at introduction |
| principal | L30 | L30 ("who is asking") | explained at introduction |
| consent or policy basis, retention class, policy version | L30 | L30, in context; policy version reappears in the code | acceptable (plain-language list) |
| tool call | L32 | — | fixed: reworded to "a request to one of your tools" |
| agent | L34 | L34, now defined ("a model that proposes actions … and lets the host carry them out") | fixed (was never explained) |
| policy decision point | L34 | L34, now defined ("ordinary code that answers allow or deny from trusted facts") | fixed (was never explained) |
| assembler | L40 | L40, now defined before the adapter sentence uses it | fixed (was used before explained) |
| adapter | L40 | L40 | explained at introduction |
| enforced / unsupported / failed | L40 | L40 | explained in context |
| fail closed | L44 (diagram), L86 | L40, now defined ("when in doubt, deny") | fixed (was never explained) |
| companion example, `b`, `p`, `Decide` | L48 | L48 | explained at introduction |
| in context / persist / infer (uses) | L48 | L48 | explained at introduction |
| derived state / inferred | L72 | L72 | explained in context |
| minimize | L74 | L74 | explained in context |

Introduction order: provenance (bridge) → context → purpose → Lexicon/Semantics/Pragmatics → host → principal and the request contract → agent → policy decision point → assembler/adapter → enforcement statuses → fail closed → diagram → code (uses) → derived state → minimization → transition tests → guidelines.

### Findings (most severe first)

1. [cohesion, fixed] L34: "purchasing agent" used without saying what an agent is. Now defined in the same sentence.
2. [cohesion, fixed] L34/L48: "policy decision point" appeared with no explanation. Now glossed at first use.
3. [cohesion, fixed] L40: "the assembler" was used inside the adapter definition before being introduced. A sentence defining it now precedes the adapter sentence.
4. [cohesion, fixed] L44/L86: "fail closed" appears in the diagram and Guideline 3 but was never explained. L40 now defines it.
5. [voice, note] L20–26: the Lexicon/Semantics/Pragmatics list is the book's framework and is glossed, but it is the most abstract stretch of the post. If persona reviews say it slows the read, cut it to one sentence; the argument stands without it. → author/Astra.
6. [evidence, note] L72–80: the derived-state labels, transition tests, and metrics are all from the module and worded as the author's recommendations; no numbers. The purchasing envelope figures ($500, $2,000, eight hours, $250) match the module's YAML exactly. Keep them unchanged in rewrite.

### Evidence and neighbor check

- Module support: access vs. use (address for shipment vs. income inference/marketing/retention), trusted request binding the model cannot supply, purchasing envelope as proposal enforced at the payment boundary, store-specific enforcement with enforced/unsupported/failed reporting, governed inference and persistence, separate minimization of context and retention, deletion/consent propagation, transition tests and metrics. All present in the module.
- Left out on purpose: the "curriculum" guardrail references (internal context that would leak to readers) and the ABAC discussion (not needed for the single argument).
- Bridges: the ch10.03 draft does not exist yet (parallel run), so the opening bridge was written from the ch10.03 outline (provenance links sources, transformations, and derived descendants). The hook is a reuse-of-authorized-data scenario, not a lineage or multi-parent derived record, so it should not repeat ch10.03's hook. Recheck once that draft lands. The close points to ch10.05 (measuring whether audit evidence survived assembly), matching its outline.
- Code: the 15-line excerpt matches `book/examples/ch10.04-policy-aware-user-context/main.go` verbatim; `gofmt -l .` is clean and `go vet .`, `go test .`, `go run .` pass.
- Length: about 1,400 words, within range.

### What's working

- The hook shows the whole argument in three sentences: the access check passed, and the use was still wrong.
- One argument from hook to close: read permission is necessary but not sufficient; purpose, use, and retention are separate decisions.
- The diagram's two red exits and the code's purpose-and-use loop show the same idea.
- Six imperative, testable guidelines, each traceable to a section.

### Next step

Run the three persona reviews (step 5) on `draft.md`.

---

## Editor Review — post.md (Phase 3, Post mode, 2026-11-30)

### Verdict

**ship** — Astra's rewrite keeps one argument (read permission is not permission for every purpose and use). One cohesion finding fixed; no open findings.

### Concept trace (post.md)

| term | first use | explained at | status |
|---|---|---|---|
| provenance / lineage (bridge) | §intro | same sentence ("recording where each piece of context came from…") | fixed: Astra had dropped the ch10.03 bridge; restored |
| context | §Read permission | same sentence | explained at introduction |
| purpose / use | §Read permission | same paragraph | explained at introduction |
| host | §Bind the purpose | same sentence | explained at introduction |
| principal, tenant | §Bind the purpose | inline glosses | explained at introduction |
| retention class, policy version | §Bind the purpose | next sentence | explained at introduction |
| prompt injection | §Bind the purpose | inline gloss | explained at introduction |
| assembler, adapter | §Make each store report | same paragraph, assembler first | explained at introduction |
| enforced / unsupported / failed | §Make each store report | next sentence | explained at introduction |
| failing closed | §Make each store report | same sentence | explained at introduction |
| policy decision point | §Put the address | same sentence | explained at introduction |
| Binding, FieldPolicy, UseInContext/UsePersist/UseInfer, b/p/use | §Put the address | before the excerpt | explained at introduction |
| source lineage | §Govern what leaves | inline gloss | explained at introduction |

Astra removed the agent/purchasing-envelope example and the Lexicon/Semantics/Pragmatics list (both prior notes), so "agent" no longer needs a gloss.

### Findings

1. [cohesion, fixed] Intro: no bridge from the previous post (ch10.03, provenance). Restored the draft's bridge sentence with the series link.

### Checks

- Front matter (title, subtitle, module, mood, scheduled) present; ~1,500 words; stands alone (no chapter references).
- Diagram: absolute raw GitHub URL with caption; no ```mermaid block; `diagram-1.mmd` and `diagram-1.png` unchanged and committed.
- Code: 15-line excerpt matches `book/examples/ch10.04-policy-aware-user-context/main.go` (doc-comment line + `Decide`); go.mod present; gofmt clean, `go vet`, `go test` pass; post links to the folder.
- `## Guidelines`: 6 imperative, testable rules.
- Links all absolute. Claims (shipment address vs. income/marketing/retention, trusted binding incl. jurisdiction, enforced/unsupported/failed, derived-state labels, separate minimization, deletion to caches/indexes/summaries/eval datasets, transition tests, unsupported-enforcement stops) all appear in the module; no numbers added.
- Miriah's notes: empty in all three reviews (author OK to rewrite without notes).
- git: only `post.md` (new) and `astra-summary.md` changed in the module folder.
- Thumbnail: post.md title matches thumbnail.html; no re-render needed.
- `scripts/substack_draft.py --dry-run` succeeds with a non-empty body.
- Close bridges to ch10.05 (audit evidence surviving assembly).
