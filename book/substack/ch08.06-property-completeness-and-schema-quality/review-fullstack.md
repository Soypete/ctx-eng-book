# Full-stack engineer review — Missing Is Not One State

**Would I finish it?** yes. The salary-leak opening hooked me because I've seen a "make the dashboard green" sprint, and the switch statement shows up before I lose patience.
**Would I share it?** yes. I'd send it to the backend lead who owns our RAG search box and to whoever set our data-quality OKR.

## What lands
- The opening sprint. "A backfill writes today's date into every blank `end_date`" is a bug I can picture in a migration PR.
- The seven states. I can turn "withheld is not a data problem at all" into a code review rule tomorrow.
- `3/4 (schema employee-v3)` instead of `75%` is concrete, and I can actually do it.
- The Go switch is short and reads like real code. It loops over requirements, not fields, and that's the whole idea.
- The serializer point. That's the layer I own, and nobody had told me it's where the leak happens.

## Where I got lost or rolled my eyes
- "The example takes states as input. A real system derives them... which is where most of the work lives." So the hard part is skipped. My data is in Postgres, where a blank is `NULL`. Am I supposed to add a status column per property, a sidecar table, or a JSONB envelope? I don't get one sentence on it.
- "Split `Professor` into `ResearchProfessor` and `AdjunctProfessor`." We were in an employee graph, then a homework `Assignment`, and now academia. Three domains in one post. Keep it to employees.
- `accepts(req, s)` shows up undefined. One line on what it checks (a per-requirement list of allowed states?) would help.
- The dashboard is 38% and the example record is also 38%. Is that the same number? I read it twice.
- "A knowledge graph stores entities..." Most of my readers don't run a graph database. Say once that this applies to plain rows and JSON too, or I'll assume it isn't about me.

## Missing for me
- A storage sketch: a table or type definition that holds a value plus its state, e.g. `{ value, state, source, as_of }`.
- The serializer test from Guideline 7 as code. A ten-line assertion that `salary` isn't in the prompt string is the most copyable thing in the post, and right now it's only described.
- Where `Withheld` is decided at request time: auth middleware, the query layer, or the serializer.

## Top 3 edits (ranked)
1. Add a short storage example (Postgres columns or a TS/Go type) showing how a property carries its state, so "store absence as a state, not a blank" has a concrete form.
2. Show the serializer test as code next to the scorer excerpt, since that's the thing I'd ship on Monday.
3. Swap the Professor example for an employee-domain one, and define `accepts` in a single clause.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
