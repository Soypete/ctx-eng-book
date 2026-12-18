## Editor Review — book/substack/ch08.06-property-completeness-and-schema-quality/post.md (Post mode, Phase 3 re-check after Astra)

### Verdict
ship. No cohesion findings worse than minor. Astra kept every term introduced before use and the bridges to ch08.05 and ch08.07.

Method: `term_trace.py` on `post.md` plus a top-to-bottom read. The prose was checked against the module (`book/chapters/ch08-knowledge-graphs-and-semantic-context/modules/ch08.06-property-completeness-and-schema-quality.md`) and against `go run .` output in `book/examples/ch08.06-property-completeness-and-schema-quality/`. No cold-read subagent was run in this pass.

### Concept trace
| term | first use | explained at | status |
|---|---|---|---|
| cleanup job / loading job | L9, L11 | L9, L11 (in context) | ok: one name for each, both used consistently |
| AI assistant | L11 | L11 | ok |
| graph (bridge) | L15 | L19 | minor: the bridge says "a graph contains the records" four lines before the definition. It reads plainly, so no change needed |
| knowledge graph, entity, property, schema | L19 | L19 | ok |
| fill rate | L21 | L21 | ok |
| competency question | L25 | L25 | ok |
| lifecycle state | L25 | L25 (active, on leave, terminated) | ok |
| property completeness / denominator | L27 | L27 | ok; `3/4 (75%, schema employee-v3)` matches the module's "report the pair" advice |
| seven states | L35–41 | L35–41 | ok |
| `req`, `s`, `r`, `accepts`, `AcceptAbsent` | L61 | L61 | ok |
| companion Go example | L59 | L59 (linked, described) | ok |
| ready | L59 | L82 | minor: "ready" is used at L59 and defined at L82. The L59 sentence explains why the record is ready, so the reader can follow it |
| context serializer | L92 | L92 | ok |

Introduction order: invented cleanup-job failure → series bridge and thesis → knowledge graph, property, schema → fill rate → competency question and applicable denominator → seven states → back to the hook → diagram → scorer excerpt → schema contracts → serializer → answer evaluation → guidelines → next post.

### Findings (most severe first)
1. [evidence] Checked against the module. The seven states, the withheld salary, the unknown end date for active employment, the middle-name example, the test list (complete record, permitted absence, contradictory sources, deprecated property, unit mismatch, unauthorized field), shared labels vs shared identity, "a property only when it changes a query, policy, or decision," and "diagnostic, not a target" all come from the module. The hook is labeled invented. No new numbers. → none.
2. [altitude] L59, L63–77: the excerpt is 13 lines and matches `Score` in `completeness.go`. `3/4 (schema employee-v3)` and ready=true match `go run .`. → none. Re-check if the example changes.
3. [flow] L88–90: the composition paragraph (linking identifier, conflict rule) is brief, but it is tied to employees and leads into "add a property only when…". Astra dropped the `Professor` aside that the draft review had flagged. → none.
4. [cohesion] L15 "graph" and L59 "ready" are used slightly before they are defined (see the trace). → optional author tweak; not blocking.

### Cohesion with neighbors
- Previous (ch08.05, "Count the Paths, Not the Nodes"): bridged at L15 in one sentence that does not depend on it.
- Next (ch08.07, ontology-guided extraction): pointed to in the close (L107).
- The series is named and linked at L15 and L107.

### What's working
- The hook's three "fixes" (fabricated end date, invented middle name, widened salary access) each map to a state, and L51 returns to them after the taxonomy.
- The post claims only what the example shows: it says plainly what the scorer does not implement (L84).
- The final section carries the argument through to the serializer and the answers, and it keeps completeness framed as a diagnostic, as the module does.

### Next step
Mark ready. No Astra rerun needed.
