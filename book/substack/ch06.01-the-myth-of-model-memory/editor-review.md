## Editor Review — ch06.01-the-myth-of-model-memory/draft.md

### Verdict

**ship to Phase 1 persona review** — not a publication-ready or Phase 2 approval. Reviewed 2026-11-29 after the fixes below.

### Concept trace

Ran `.claude/skills/editor/scripts/term_trace.py`; the raw candidate list is in `term-trace.txt`. The table below is the manual concept review. Opening scenes use ordinary language; formal technical definitions are supplied before operational use. Code identifiers are explained with their example.

| term | first technical introduction | explanation | status |
|---|---|---|---|
| parameters | L18 | L18: **Parameters** are the numerical values learned during model training or later weight updates. They encode patterns, but they are not an inspectable transaction log for an individual customer's settings. | explained at introduction |
| invocation context | L20 | L20: **Invocation context** is the working input supplied for one model call: instructions, messages, selected records, and other supported inputs. Something being present in that working set does not mean it has been stored  | explained at introduction |
| durable state | L22 | L22: **Durable state** is data retained outside the model so the application can use it later. That includes account settings, source events, workflow checkpoints, and derived summaries. Each needs an owner and a lifecycle. | explained at introduction |
| provenance | L32 | L32: **Provenance** records where a value came from. **Effective time** records when a value is meant to apply. Neither is the same as the time a search index happened to ingest it. | explained at introduction |
| effective time | L32 | L32: **Provenance** records where a value came from. **Effective time** records when a value is meant to apply. Neither is the same as the time a search index happened to ingest it. | explained at introduction |
| tenant | L34 | L34: A tenant is the organization or workspace boundary within which a user is acting. A current preference might therefore include a user ID, tenant ID, channel, source event, effective time, and version. The read path must  | explained at introduction |
| derived search index | L36 | L36: Then more things can go wrong. The write may fail. A derived search index, a searchable copy built from source records, may lag behind it. The application may retrieve the correct record but omit it from the bounded inpu | explained at introduction |
| episodic/semantic/procedural state | L70 | L70: I find three representation labels useful here. **Episodic state** records what happened, including source observations and outcomes. **Semantic state** records a fact or interpretation the system treats as currently app | explained at introduction |
| companion example | L46 | L46: The [companion Python example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.01-the-myth-of-model-memory) stores invented preferences in SQLite, a local database, using a temporary file. It closes  | explained at introduction |

### Findings (ordered by severity)

1. [cohesion, resolved] Defined tenant before listing tenant ID in the preference record; explained derived search index on first use.
2. [argument] Kept model misuse as a possible fault after correct context delivery. This avoids turning the post’s diagnostic stance into a claim that all errors are storage errors.
3. [evidence] Connection reopen establishes local persistence, not crash durability or model quality. The draft and README delimit deletion to this store and make no claim about backup erasure.

### Evidence and neighbor check

Checked module, outline, ledger “Memory — Agent Memory as Database Workload,” and Orogat/Mansour abstract. Research is attributed as a framing; no new benchmark or product claim. Representation taxonomy is consistent with the module.

Starts from retained execution evidence in ch05.04; ends at the architecture and stale-copy boundaries of ch06.02.

### What’s working

- One argument, an explicitly invented failure, short paragraphs, an executable excerpt, and six testable guidelines.
- No dependence on book chapter references or internal curriculum names. No fabricated experience, publication ID, or Substack scheduling claim.
- Sources and code links are absolute; raw GitHub images target future repository paths and remain local until a separately authorized push.

### Recommended next step

Independent full-stack, AI, and data-engineer persona reviews. Leave Miriah’s notes empty for author annotation; do not run the final rewrite during Phase 1.
