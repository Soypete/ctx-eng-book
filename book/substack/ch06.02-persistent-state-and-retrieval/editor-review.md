## Editor Review — ch06.02-persistent-state-and-retrieval/post.md (Post mode, Phase 3)

### Verdict

**ship**. I reviewed `post.md` (the Astra rewrite) on 2026-11-29. The Phase 1 review of `draft.md` is replaced by this one.

### Concept trace

`.claude/skills/editor/scripts/term_trace.py post.md` wrote its raw output to `term-trace.txt`. I then read the post top to bottom to catch terms the script misses. No cold-read subagent ran in this pass.

| term | first use | explained at | status |
|---|---|---|---|
| consistency gap | L11 | L11 (one representation changed, another did not) | explained at introduction |
| persistent state / source of truth / write path / read path | L13 | L13 | explained at introduction |
| access pattern | L21 | L21 | explained at introduction |
| derived index / candidates | L23 | L23 | explained at introduction |
| context assembly | L25 | L25 ("the application code that selects material for the model") | explained at introduction |
| proposed state change | L33 | L33 | explained at introduction |
| provenance | L35 | L35 | explained at introduction |
| source revision / transformation version / index generation | L37 | L37, one sentence for each | explained at introduction |
| tenant | L51 | L51 | explained at introduction |
| `allowed` / `deleted` | L51 | L51 | explained before the excerpt |
| full example (`example.py`, `test_example.py`) | L49 | L49 (SQLite tables, stale index, exact-topic matching) | explained at introduction |
| state trajectory | L90 | L90 | explained at introduction |
| index lag / authorized retrieval coverage | L92 | L92, defined as measurements | explained at introduction |

The post introduces concepts in this order: source of truth and the read and write paths, then the access pattern, then the derived index and its candidates, then the proposed write and its provenance and versions, then the scope and eligibility checks (the code), then the meaning of an empty result, then the state trajectory and its measurements.

### Findings (most severe first)

1. [evidence, OK] The post adds no numbers. Its only citation, Orogat and Mansour (arXiv 2605.26252), also appears in the module (L113). The measurements in the last section (index lag, authorized coverage, context-budget exclusions) come from the module's lifecycle measures (L101–111: index freshness, recall within authorization scope, context-budget exclusions, deletion propagation, replay success). The versioning and envelope designs are worded as the author's proposals ("I would"), not as findings.
2. [argument, OK] The post supports its title claim. Search candidates go back to current authority before they become context. Rejecting stale candidates is shown not to guarantee complete results. Required policy is fetched separately from search.
3. [voice, minor, author] The post leans on "I would" and on scope caveats, for example L39 ("These are proposed implementation choices … not fields implemented by the small example") and L80. They keep the claims honest. The post can ship as is, but Miriah may want to cut one or two caveats.
4. [cohesion, OK] The post names its series and links to it. In one line (L13) it bridges from ch06.01 ("The Model Forgot Is Not a Diagnosis"), which ends by promising this topic. It points ahead to ch06.03 (user, session and workflow state), which is the next post.

### What's working

- A concrete, clearly invented opening. The post makes one argument.
- The SQL excerpt (11 lines) and the Python excerpt (4 lines) match `example.py` and `test_example.py` exactly. The tests pass.
- The diagram uses its absolute raw-GitHub URL and has a caption. There is no Mermaid block in the post.
- The `## Guidelines` section has six imperative, testable rules, and each one traces to a section of the post.

### Next step

Mark the post ready.
