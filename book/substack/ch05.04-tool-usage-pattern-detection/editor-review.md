## Editor Review — ch05.04-tool-usage-pattern-detection/draft.md

### Verdict

**ship to Phase 1 persona review** — not a publication-ready or Phase 2 approval. Reviewed 2026-11-29 after the fixes below.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py`; the raw candidate list is in `term-trace.txt`. The table below is the manual concept review. Opening scenes use ordinary language; formal technical definitions are supplied before operational use. Code identifiers are explained with their example.

| term | first technical introduction | explanation | status |
|---|---|---|---|
| tool | L16 | L16: A **tool** is an operation exposed by an application, such as searching customers. An **agent** is a model that proposes such operations in a loop. A **trace** records the steps of one execution: what was proposed, which | explained at introduction |
| agent | L16 | L16: A **tool** is an operation exposed by an application, such as searching customers. An **agent** is a model that proposes such operations in a loop. A **trace** records the steps of one execution: what was proposed, which | explained at introduction |
| trace | L16 | L16: A **tool** is an operation exposed by an application, such as searching customers. An **agent** is a model that proposes such operations in a loop. A **trace** records the steps of one execution: what was proposed, which | explained at introduction |
| trajectory | L20 | L20: The unit I care about is the **trajectory**: the ordered sequence of states, decisions, and results in one task attempt. It connects a tool call to the observation before it and the outcome after it. | explained at introduction |
| proposal/validation/authorization/execution | L24 | L24: A proposal is a requested operation; validation checks its arguments; authorization checks permission; execution actually invokes it. Keep those events distinguishable. A rejected call should not look like a successful l | explained at introduction |
| task slice | L28 | L28: A **task slice** groups comparable runs, such as customer resolution under one tool-contract version. The **contract version** identifies the interface and behavior the caller was given. Those labels matter because chang | explained at introduction |
| contract version | L28 | L28: A **task slice** groups comparable runs, such as customer resolution under one tool-contract version. The **contract version** identifies the interface and behavior the caller was given. Those labels matter because chang | explained at introduction |
| SQLite | L42 | L42: The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch05.04-tool-usage-pattern-detection) uses SQLite, a local database, and invented trace events. It needs no model, external s | explained at introduction |
| companion example | L42 | L42: The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch05.04-tool-usage-pattern-detection) uses SQLite, a local database, and invented trace events. It needs no model, external s | explained at introduction |

### Findings (ordered by severity)

1. [flow, resolved] Expanded the distinct proposal, validation, authorization, and execution stages before asking readers to separate them in telemetry.
2. [evidence, resolved] The module’s TwiCal link points to an unrelated morphology paper. The draft links the verified KDD 2012 author-hosted paper and confines the analogy to event representation. See research/source-corrections/2026-11-29-twical.md.
3. [argument] The SQL measures adjacent repeated executed searches, not all loops or proposal failures. The draft names this scope and says production needs the other stages. Keep that limitation with the excerpt.

### Evidence and neighbor check

Checked module, outline, ledger entry “Semantics — Tool Usage Patterns via Event + Time Extraction,” and corrected TwiCal primary source. The ledger’s analogy is not treated as empirical proof of agent optimization.

Moves from ch05.03 recovery traces to contract improvement, then into ch06.01 retained state.

### What’s working

- One argument, an explicitly invented failure, short paragraphs, an executable excerpt, and six testable guidelines.
- No dependence on book chapter references or internal curriculum names. No fabricated experience, publication ID, or Substack scheduling claim.
- Sources and code links are absolute; raw GitHub images target future repository paths and remain local until a separately authorized push.

### Recommended next step

Independent full-stack, AI, and data-engineer persona reviews. Leave Miriah’s notes empty for author annotation; do not run the final rewrite during Phase 1.
