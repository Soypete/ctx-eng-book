# Full-stack engineer review — Make Your Knowledge Graph Earn Its Keep

**Would I finish it?** yes. The stale-graph opening is a prod incident I can picture, and the "should you build it at all?" framing reads like it's on my side against a shiny migration.
**Would I share it?** yes. I'd send it to the tech lead who keeps pitching Neo4j for our service catalog, and to whoever owns our RAG search box.

## What lands
- "A clean path makes people act." That's the whole risk in one line. A stale cache that looks healthy is worse than a 500.
- "it is **derived state**". This puts it in my terms. It's a cache with no TTL and no invalidation story, and I already know how those go wrong.
- The `Decide` function. Short, readable, and the second branch (rebuild must restore precision) is the guard I'd have forgotten.
- "Recursive SQL handles a modest dependency graph." Good. Tell me Postgres is probably enough before you tell me it isn't.

## Where I got lost or rolled my eyes
- "One study of generating SPARQL ... ([Allemang & Sequeda, 2024])". I skimmed this whole paragraph. RDF, SPARQL, ontology, and reasoner all land in one block, and none of them is in my stack. The point I actually needed ("a labeled graph doesn't need formal logic") gets buried.
- "Measure path precision and recall, identity errors, freshness lag, unauthorized expansion ... operator effort". That's eight metrics with no units and no hint about how I'd collect them. Which one should I wire up first?
- "graph algorithms need a named decision". I read this twice. The idea under it (don't stuff latency, confidence, and permission into one edge weight) is good, but "named decision" means nothing to me yet.
- The "Count the whole bill" paragraph is one long comma-separated list. It's hard to scan, so I lost track of it.

## Missing for me
- The recursive SQL baseline itself. One `WITH RECURSIVE` query over a `service_dependencies` table would be the Monday-morning takeaway, and it would make "strong baseline" concrete.
- What "stamp every projection with a source version" looks like in a request: a `source_version` field on the tool response? An `as_of` timestamp the agent shows the user?
- Where the authorization check goes. Do I filter each hop, or the final result set? "Unauthorized expansion" is the scariest item here and it gets half a sentence.

## Top 3 edits (ranked)
1. Add a 6-8 line `WITH RECURSIVE` Postgres query as the baseline, next to the Go `Decide` snippet. It shows the "you may not need a graph" exit in code.
2. Cut the ontology/SPARQL paragraph down to two sentences, or move it to a footnote. Keep "traversal doesn't require formal logic" and drop the study details for this audience.
3. Turn the eight metrics and the "whole bill" list into bullets, and mark the two to start with (I'd guess freshness lag and unauthorized expansion).

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
