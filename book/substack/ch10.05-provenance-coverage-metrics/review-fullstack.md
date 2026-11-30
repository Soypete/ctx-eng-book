# Full-stack engineer review — Cited Is Not the Same as Traceable

**Would I finish it?** yes. The delete-my-account opening is a ticket I've actually gotten, and the `6/6` vs `2/6` output made me want to see what my own app would score.
**Would I share it?** yes, with the teammate who owns our RAG search box and the one who handles GDPR deletion requests.

## What lands
- "A citation is a pointer, not a lineage." I'll remember that line. The per-type bullet list (row needs key + snapshot, passage needs revision + locator) is a checklist I can use.
- The field-coverage printout. `graph_path.assertion_sources 0/2` shows why a blended average hides problems better than any paragraph could.
- `Gate` as a switch on role. That code is short enough to drop into an assembly step.
- "An authoritative record doesn't need a confidence score." Good. It stops people from adding fields just to look rigorous.

## Where I got lost or rolled my eyes
- "Write it down." Write it down where? A Go struct, a JSON schema, a YAML file? The post says "provenance contract" over and over but never shows one, so `Missing(it)` is a black box.
- "record the result in the **assembly manifest**". This is defined in one clause and never shown. Is it a log line, a table row per request, a span attribute? This is the part I'd actually build on Monday.
- "default: return Exclude // evidence the answer can't cite". So what does the user see? If every evidence item is excluded, does the request fail, return a weaker answer, or say "I couldn't find a source"? That's a product decision and the post skips it.
- The opening problem never gets an answer. Seven guidelines in, I still don't know how to find the summaries built from the deleted row. I'd guess a `parent_ids` column with a reverse index and a cascade job, but the post should say so.
- "query fingerprints" comes up once in the sensitivity paragraph and is never explained.

## Missing for me
- A concrete contract for one type (say, the derived summary) as a struct or table: `parent_ids`, `transform_version`, `policy_decision_id`, `lifecycle`.
- A three-row example of an assembly manifest.
- One sentence on where a release gate runs: a CI test over a fixture set, or a check against production manifests?
- The cost question: does validating at assembly add latency I'll notice?

## Top 3 edits (ranked)
1. Show one provenance contract and the `Missing` function it drives, right after "Write it down." That turns the central idea into code.
2. Close the deletion loop: a short paragraph or snippet showing how `parent_ids` plus the lifecycle rule lets you find and delete every derived summary. Then the opening pays off.
3. Show a tiny assembly manifest entry and say what the user gets when evidence is excluded or an action is blocked.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
