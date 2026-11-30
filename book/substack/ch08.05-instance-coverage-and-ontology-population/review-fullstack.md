# Full-stack engineer review — Count the Paths, Not the Nodes

**Would I finish it?** yes. The homework-traversal opener is a bug I've basically shipped, and the Go loop showed up before I got bored.
**Would I share it?** yes, with the teammate who owns our graph/RAG ingestion job and keeps reporting "row counts look good."

## What lands
- The opener. "Every student existed. Almost none of them could reach their homework" is a prod incident in two sentences.
- "The diagram proves the path is *allowed*. It says nothing about whether it *exists*." I'd put that line in a design-review template.
- The 25,000 percent example killed the bad metric faster than any argument would have.
- The code is short, readable, and does something real. The `continue // an edge to a stale or out-of-scope offering does not count` comment teaches the idea by itself.
- The diagram caption, which tells me which arrow belongs to which subsystem. That's what I need when I'm deciding who to page.

## Where I got lost or rolled my eyes
- "it had no classroom: nothing that tied a group of students and a teacher to a subject and a term." Then the path uses `CourseOffering` and never says "classroom" again. Is a CourseOffering the classroom? I had to guess.
- "Two are missing the derived enrollment edge (one has an edge, but it points at an offering the source never enrolled them in)". I read it three times. Two students with no valid edge, one of them because the edge is stale? Say it as a short list.
- "For every class and relationship a competency question needs, I write down the source or derivation rule, how source IDs map to graph IDs, what's eligible and excluded, ..." That's nine fields packed into one sentence. It's a config file pretending to be prose.
- "One formula I have seen proposed for that". Proposed by whom? It reads like a strawman unless there's a link.
- "Test the gaps on purpose" lists eight checks and shows none of them. That's where the post goes back to theory.

## Missing for me
- **Where this runs.** CI gate on the ingestion PR? Nightly job with an alert threshold? A health endpoint? The post never answers "what do I change on Monday."
- **The report output.** Show what the example prints: denominator, path coverage, and first-missing-hop counts. That's the thing I'd paste into a dashboard.
- **The ingestion contract as a YAML/table snippet** for the classroom edge, one row filled in.
- The function signature around the loop, so I know what `valid` and `g` are without opening the repo.

## Top 3 edits (ranked)
1. Add the example's actual output and one sentence on where to run it (CI check or scheduled job that alerts on path coverage). That turns the post from "a good idea" into "a check I can add."
2. Make the ingestion contract a small table or YAML block for the derived classroom/enrollment edge instead of the nine-item sentence.
3. Tie "classroom" to `CourseOffering` explicitly in the opener or the path line, and rewrite the "two are missing..." sentence as a three-bullet breakdown of the four sample students.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
