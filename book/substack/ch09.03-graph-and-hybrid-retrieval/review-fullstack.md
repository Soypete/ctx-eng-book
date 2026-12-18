# Full-stack engineer review — Similar Is Not Connected

**Would I finish it?** yes — the payments-db opener is a question my own RAG search box gets wrong, so I wanted to see the fix.
**Would I share it?** yes — with the teammate who wants to add "hybrid search" by turning on every retriever at once.

## What lands
- The opening example. "All three are about payments. None of them answers the question." That's the bug report I'd write about our search feature.
- "Authorization is part of generation, not cleanup." I think in auth middleware, and filtering after ranking is exactly what I'd have shipped. The leak explanation (gaps, counts, positions) changed my mind.
- The RRF result in the example: the postmortem ranks first and `checkout` ties with the billing FAQ. A concrete failure beats any argument.
- The diagram. I stopped there and it told me the order of operations.

## Where I got lost or rolled my eyes
- "Then ask what shape its evidence takes." Who asks? A regex, a classifier, an LLM call? That is the step I'd have to build on Monday, and the post never says how, or what it costs in latency.
- "Start from the validated question: what the user asked, already checked against who is asking..." "Validated question" reads like a term from an earlier post. I needed one more clause.
- The Go snippet scans every edge in `g.Edges` for every node it expands. That's fine for a toy, but I'd copy it. One line saying "in production this is an index lookup or a recursive query" would help.
- The ablation paragraph lists seven metrics in a row. I skimmed it. I don't run eval harnesses, and I didn't learn the smallest version I could run.

## Missing for me
- What the graph actually is in my stack. I don't have a graph database. I have Postgres. Can an `edges(from, to, rel, source)` table plus a recursive CTE do this? Show it, or say yes.
- Where entity resolution comes from. "payments database" to `payments-db` sounds like the hard part, and the post names it and moves on.
- A latency number, even a rough one, for a planned route compared with running all retrievers.

## Top 3 edits (ranked)
1. Show how the router decides evidence shape (rules, a classifier, or a cheap model call) with a small code sketch and its latency cost. Right now the main recommendation has no implementation.
2. Add a Postgres version of the traversal (an edges table and a recursive CTE with depth and relation filters), or a sentence pointing to one, so readers without a graph store can act on it.
3. Give one concrete approach to entity resolution (an alias table, an exact ID match, then fuzzy matching), and define "validated question" where it first appears.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
