# Full-stack engineer review — The Right Edge to the Wrong Customer

**Would I finish it?** yes. The roommate example is a bug I could ship next sprint, and the Go snippet showed up just as I was about to skim.
**Would I share it?** yes. I'd send it to the teammate building our support-bot lookup and to whoever owns our "merge duplicate accounts" admin button.

## What lands
- The opening. "The edge was correct. The endpoint was wrong." I don't run a knowledge graph, but I have joined users on `email` in Postgres. That's the same bug.
- The evidence tiers. "Thresholds to route decisions, not to manufacture certainty" is the line I'll quote in a design review.
- The `switch` block. Authorizing on each edge reads like auth middleware for every hop. I understood it right away.
- "A visible edge does not authorize the object it points to" is the IDOR (insecure direct object reference) check I already know, applied to graph hops.

## Where I got lost or rolled my eyes
- "Keep each source record and link it to a domain identity through an **assertion**." I need the schema. Is this a table? What are the columns? Where do my FKs point, at the assertion or at the source row?
- "Question-answering systems often call the first half of this **entity linking** ... *k*." This is the most academic paragraph in the post and doesn't change my code. Cut it or shrink it to a single sentence.
- "maximum depth, paths, nodes, cost, and latency." What are sane numbers? Give me one default, like depth 2 and 50 nodes. Without one I'll just pick something.
- The eval section is a wall of nouns: "false merges and missed matches, unresolved cases, unauthorized expansions, path recall..." By then I'm skimming. I won't build all of it, so tell me the one test to write first.

## Missing for me
- A tiny table for the assertion record: `source_id, entity_id, method, evidence, policy_version, status`. Eight lines of SQL would make it real.
- Where this runs in a request. Does resolution happen at ingest or at query time? Do I cache the resolved identity in the session? How much latency does per-edge auth add?
- My stack. Most of us have Postgres, not a graph database. A recursive CTE with the same allow-list and tenant filter would tell me whether I can do this on Monday without new infra.
- What the model sees from `excluded`. Does it go into the prompt, or only into logs?

## Top 3 edits (ranked)
1. Show the assertion as a concrete schema or struct, plus the revoke operation. The reversibility argument is the core of the post, but it's the only part with no code.
2. Add a short "if you're on Postgres" note: a recursive CTE with relationship-type, tenant, and depth limits, and an example default budget.
3. Cut the eval paragraph down to the three cases to test first (shared email, cross-tenant neighbor, revoked link) and drop the entity-linking/*k* aside.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
