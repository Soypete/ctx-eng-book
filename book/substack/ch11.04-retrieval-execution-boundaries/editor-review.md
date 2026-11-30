## Editor Review — book/substack/ch11.04-retrieval-execution-boundaries/draft.md (Post mode)

### Verdict
ship (after the two cohesion fixes below, which were applied to draft.md)

### Concept trace
Helper output saved in `term-trace.txt`. Merged with a manual read. No cold-read subagent was available in this run, so the trace comes from the helper plus a top-to-bottom read.

| term | first use | explained at | status |
|---|---|---|---|
| support assistant | L8 | L18, tied to "agent" | ok (fixed: L18 now says the assistant in the opening is an agent) |
| agent | L18 | L18 | ok |
| tool | L18 | L18 | ok |
| host | L18 | L18 | ok; used as the single name for the application code throughout (the hook's "the system" is plain prose before the term exists) |
| read grant | L24 | L24 | ok |
| execution grant | L25 | L25 | ok |
| prompt injection | L27 | L27, same sentence | ok, inline definition |
| ranking | L33 | L33 | ok |
| `search_all_company_data(query)` | L39 | L39, by what it delegates | ok |
| idempotency | L52 | L52, parenthetical | ok |
| resource version | L50 | L50 / L75 comment | ok for this audience |
| companion Go example / `Retrieve` / `Executor` / `Commit` | L62 | L62 | ok |
| `Effect`, `a.Effect != e` | L65 | L81 | ok, explained right after the excerpt |
| time-of-check/time-of-use | L93 | L93, parenthetical | ok |
| least privilege | L104 | never | **fixed**: L104 now defines it in a clause |
| credential broker (previous post) | L12 | L12 | ok, one-sentence recap |

Introduction order this piece needs: invented refund failure → series + bridge from credential brokers → thesis → agent / tool / host → read grant vs execution grant → retrieved text is evidence (prompt injection) → ranking and filter-before-rank → scoped tools vs search-everything → re-authorize at commit → diagram → code → completeness of routes → guidelines → bridge to "allowed vs needed".

### Findings (most severe first)
1. [cohesion] L8 / L18: the hook's "support assistant" was never connected to the "agent" vocabulary, so a reader could wonder whether they are different things → added one sentence at L18 saying the assistant is an agent and the host let the proposal through → done (Claude).
2. [cohesion] L104: "least privilege" used in the close without explanation → added an inline clause → done (Claude).
3. [argument] L54, L99, L100: "recipient" comes from the module's general case; the refund story and the example have no recipient field. Readers will follow it, but Astra could tighten to "amount, payment, or task" for consistency with the code → Astra (optional).
4. [altitude] L65–78: the excerpt elides the unknown-payment check that sits before the version check in `main.go`; the comment at L78 says so. As shown, `x.Payments[e.PaymentID].Version` would panic on a missing payment. Acceptable for an excerpt, but if Astra edits the code block, keep the elision note → Astra.
5. [evidence] L93: "how much of your route inventory goes through the enforcement point" is my plain-language rendering of the module's "bypass coverage". No numbers or new claims were added; the hook is explicitly invented → none.

### Cohesion with neighbors
- Series named at L12 with link; bridges from the previous post (credentials in a trusted broker, outside model-readable context) in one sentence that doesn't depend on having read it. The previous draft did not exist yet in this parallel run; the bridge was written from the ch11.03 outline and module, and the hook (a refund triggered by retrieved text) does not repeat its topic (secrets in prompts).
- Points to the next post (ch11.05, allowed vs necessary access) at L104 without naming a chapter.

### What's working
- One argument, stated once at L14 and carried through every section.
- Filter-before-rank (L33–37) explains *why* post-hoc filtering fails rather than asserting it.
- L85 and L91 keep the module's discipline: the example proves the executor enforces a check, not that bypass is impossible.
- Every guideline is testable and traces to a section.

### Next step
Persona reviews (step 5) on draft.md.
