## Editor Review — book/substack/ch12.02-pipes-files-explicit-interfaces/draft.md (Post mode)

### Verdict
ship (after the in-place fixes below; no open cohesion findings)

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| context | L12 | L12 ("everything we put in front of a model so it can do one job") | ok |
| support assistant / policy service | L8 | L8, concrete in the scene | ok (scene vocabulary) |
| pipeline | L10 (was "the pipeline threw it away") | L16 | **fixed**: L10 now says "the system", so the first use of *pipeline* is its definition |
| stage, boundary | L16 | L16 | ok |
| UNIX pipes / byte streams | L12, L18 | L18 (`grep` contrast) | ok for audience |
| provenance | L20 | L20 ("This trail is called provenance") | ok |
| schema version | L21 | L21 | ok |
| purpose, authorization decision | L22 | L22 | ok |
| envelope | L12 (bridge: "pass envelopes, not prose") | L29 | ok: the bridge states the thesis; the term is defined before any section relies on it |
| context-item/v2 / v1 | L33, L51 | L29–41 (the JSON shows it) | ok |
| companion example | L55 | L55 (linked, "a small Go program") | ok |
| `ErrExpired`, typed error | L73 | L60–71 snippet + L73 | ok |
| open(query), lookup/search/traverse/subscribe | L79–83 | L79–83 | ok |
| lifecycle | L83 | never | **fixed**: replaced with "the same rules for errors, deadlines, and cancellation" |
| progressive disclosure | L87 | L87 | ok |
| mounted context | L88 | L88 | ok |
| mount table | L88 | L88 (was never explained) | **fixed**: "the mount table, the list of what a task can see" |
| budget (mount) | L88 | never | **fixed**: "a call or token budget" |
| schema skew | L92 | L92 (was never explained) | **fixed**: "(two stages on different schema versions)"; Guideline 6 now says "mismatched schema versions" |
| replay | L94 | L94 inline | ok |

Introduction order this piece needs: context → the failure (metadata dropped at a handoff) → pipeline/stage/boundary → the four kinds of boundary metadata (provenance, type/schema, purpose/authorization, freshness/status) → envelope → validation before spend (diagram) → code proof → file analogy and its limits (typed operations, progressive disclosure, mounted context) → testing the seams → guidelines → bridge to isolation.

Cold read: no subagent tool was available in this run, so the trace above is from my own read plus `term-trace.txt`. A cold read is still worth doing during persona review.

### Findings (most severe first)
1. [cohesion] L10: "the pipeline" used two paragraphs before *pipeline* was defined (L16) → reword the hook to avoid the term → **applied**.
2. [cohesion] L83: "the lifecycle" was never explained and reads as module shorthand → name what is shared (errors, deadlines, cancellation) → **applied**.
3. [cohesion] L88: "mount table" and "budget" arrived unexplained in the same sentence that introduces mounted context → gloss both inline → **applied**.
4. [cohesion] L92, L104: "schema skew" was jargon without a definition → parenthetical at first use, plain wording in the guideline → **applied**.
5. [evidence] L33–41: the JSON is adapted from the module's example (module shows `refund-v4` with only `effective_at`) so that it matches the opening scene and the Go fixture (`refund-v3`, `expires_at`). No new factual claim; the 50/60/30-day numbers are an invented scenario, and the post presents them as one. → keep, but Astra must not "restore" `refund-v4` without also changing the hook → Astra.
6. [cohesion] L12 bridge: the previous post (ch12.01) had no draft when this was written, so the bridge paraphrases the ch12.01 module's argument (split at enforceable, testable boundaries) without quoting its hook. → when the ch12.01 draft exists, confirm the one-line summary still matches it and that neither post opens on a similar scene → author / Astra.
7. [altitude] L77–88: the "Everything is a file" section carries three ideas (typed operations, progressive disclosure, mounted context). It is the least focused part of the post, but it sets up the next post on namespaces and isolation, so I kept it as two short bullets rather than cutting it. → if the post needs trimming, trim the progressive-disclosure bullet first → author.

### Flow and neighbors
- Series context and bridge from the last post: L12, standalone without it.
- Pointer to the next post (mounts, namespaces, isolation): closing paragraph, phrased as the question the next post answers.
- Argument: title claim ("pipe envelopes, not prose") is established by the hook, the four-metadata list, the diagram, and the code; each guideline traces to a section (G1–3: envelopes/validation/typed errors; G4: file analogy; G5: mounted context; G6: test the seams).

### What's working
- The hook is one concrete failure where nothing crashed, which makes "the boundary dropped it" land.
- The code excerpt (13 lines) is the actual `Validate` from `book/examples/ch12.02-pipes-files-explicit-interfaces/main.go`, with *why* comments, and the tests prove both halves: the prose path calls the model and loses the expiry; the envelope path makes zero model calls.
- The limits paragraph after the code keeps the claim scoped.

### Next step
Run the three persona reviews against `draft.md`.
