# Full-stack engineer review — The Graph Is Not the Point

**Would I finish it?** yes. The DPA opener is a bug I could ship next sprint, and the Go snippet showed up before I got bored.
**Would I share it?** yes. With the backend lead who keeps saying "we should put this in Neo4j" and with whoever owns our RAG search box.

## What lands
- The opener. "The store could not say 'I never looked,' so the answer said 'they never signed.'" That is a real prod bug, stated in one line.
- The `Ask` snippet. Three statuses, `yes / no / unknown`, and the comment "Only a covered subject lets absence mean 'no'" is the whole post in one line of code. I can port that to a Postgres query today.
- "What the model is not allowed to decide" works like a code-review checklist. I would paste it into a PR template.
- "If a column with a check constraint answers the question, you do not need an ontology." Thank you.

## Where I got lost or rolled my eyes
- "A **schema** defines the shape… A **taxonomy**… An **ontology**… A **knowledge graph**…" This is four definitions in a row before anything happens. I skimmed it. It reads like a glossary, and the next post is going to cover the same ground anyway.
- "The store also keeps a coverage record: which vendors' sources were processed for which relationship." This is the most important idea in the post, and it gets one sentence. Who writes that record? The ingestion job? What happens when processing fails partway, or a folder gets re-uploaded? I would need to own that table, and I don't know its shape.
- "When I test it, I build the strongest baseline first: … dense retrieval, … BM25, and a reranking model." That reads like a different post, written for AI engineers. For me, the baseline is a SQL join, and that is never mentioned.
- The diagram caption says "a meaning layer." I still don't know where that layer runs in my stack: as middleware, in the retrieval service, or inside the tool the model calls.

## Missing for me
- A Postgres version: an `assertions` table with `source_doc`, `valid_from`, `valid_to`, plus a `coverage(subject, predicate, processed_at)` table, and the query that returns `unknown`. That is what I would actually build.
- What the model receives. Show the JSON or prompt fragment for the `unknown` case, so I can see "pass evidence with the answer" in practice.
- One line on what the UI does with `unknown`. Does it show a badge, or open a "needs review" ticket?

## Top 3 edits (ranked)
1. Expand the coverage record: its shape, who writes it, and how it gets out of sync. Ideally show it as a SQL table next to the Go snippet. This is the Monday change.
2. Cut the definitions paragraph down to one sentence that points to the next post, and move "least elaborate representation" up front.
3. Add a SQL-join baseline to "When does a graph earn its cost?", or shrink that section. Right now it only speaks to retrieval specialists.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
