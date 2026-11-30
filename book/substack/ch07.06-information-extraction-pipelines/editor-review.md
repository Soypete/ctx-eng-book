## Editor Review — book/substack/ch07.06-information-extraction-pipelines/draft.md (Post mode)

### Verdict
ship (for persona review). The cohesion findings from the first pass were fixed in the draft and are listed below as resolved.

### Concept trace
Helper output: `term-trace.txt` (same folder). Manual additions merged below.

| term | first use | explained at | status |
|---|---|---|---|
| extractor | L8 | L8, same sentence ("the code that pulls structured records out of text") | ok (fixed; was used at L8/L10 with no explanation) |
| ingestion pipeline | L12 | L12 ("the ingestion pipeline that feeds the model's context") | ok (fixed; was a bare "the pipeline") |
| information extraction | L16 | L16 | ok |
| entities / relations / events | L18 | L18 | ok |
| derived state | L18 | L18 | ok |
| proposed | L20 | L20 (ticket example) | ok |
| mention detection, entity resolution, relation/event extraction | L26–29 | L26–29 | ok |
| triple | L35 | L35 | ok |
| modality, condition, attribution, identity | L37–40 | L37–40, by example | ok |
| provenance, source span | L42 | L42 | ok |
| promote / promotion | L65 | L65 | ok |
| quarantine | L65 | L65 (plain usage: held back, or sent to a human) | ok |
| companion Go example | L75 | L75 (what it does and doesn't do) | ok |
| knowledge graph, edges | L101 | L101 | ok (fixed; "edges" was used without being named) |
| recall | L103 | L103 ("the share of relevant facts a query actually finds") | ok (fixed; added definition) |
| fusion weight | L103 | never | removed (replaced with "score blending") |
| traversal | L103, L116 | implicit | reduced to "query depth" / "graph queries" so no new term is needed |

Introduction order this piece needs: invented failure → extractor → extraction as derived state → proposed vs. established → mention vs. identity → triple loses modality/condition/attribution/identity → provenance and source span → propose vs. promote (diagram) → executable validator → knowledge graph edges and recall ceiling → guidelines.

### Findings (most severe first)
1. [cohesion] L8–10: "extractor" carried the hook before any explanation → define it in the hook sentence → fixed in draft.
2. [cohesion] L12: "inside the pipeline" referred to a pipeline the reader had not been shown → name it as the ingestion pipeline feeding the model's context → fixed.
3. [cohesion] L101–106: "edges," "traversal," "fusion weight," and "recall" appeared together in the graph section with no setup → name edges in the knowledge-graph definition, define recall in a clause, drop fusion weight and traversal jargon → fixed.
4. [evidence] L103: the recall-ceiling claim is the module's architectural inference, not a measured result → kept worded as "my inference" and "not a measured result"; Astra must not upgrade it to a finding → Astra.
5. [evidence] L39: first draft said "Dana is not Acme's board," which the source sentence doesn't support → reworded to "the memo records a claim, not a decision" → fixed.
6. [altitude] L77–93: excerpt is 15 lines and matches `Validate` in `book/examples/ch07.06-information-extraction-pipelines/main.go` (comments synced); `textAt` and `hedged` are named but not shown, and L95–97 explain what they do → keep.
7. [flow] L107: the "aggregate precision hides consequences" paragraph sits after the recall-ceiling argument and reads as a second topic → acceptable as a short coda; if trimming for length, cut this paragraph first → author/Astra.

### Cohesion with neighbors
- Series named and linked at L12; bridge from the previous post (public sources kept as attributed evidence, ch07.05) in one sentence that doesn't depend on having read it, and its hook (search rank vs. authority) is not reused.
- Close points to the next post (ch08 chapter intro: when validated relationships justify a schema or knowledge graph) without naming chapter numbers.
- No "as we saw in Chapter N"; no internal references (curriculum, ledger, research notes) leak into the post. The module's curriculum paragraph (RAG/GraphRAG/RAGAS) was deliberately cut.

### What's working
- The hook is one concrete sentence the whole post keeps returning to: triple, JSON record, validator tests, and thumbnail all use the Dana/Acme/Beta memo.
- The excerpt's limits are stated plainly (crude hedge list; span match proves existence, not support).
- Guidelines are imperative and each maps to a section: proposed status (L65), source span (L42/L61), modality fields (L35–40), unresolved entities (L24–33), versioning/rebuild (diagram caption), per-relation recall (L101–106).

### Not done in this pass
- Cold-read subagent: no subagent tool was available in this run, so the trace above is from the helper plus a manual read only.

### Next step
Send the draft to the three persona reviews.
