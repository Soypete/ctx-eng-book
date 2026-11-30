# AI engineer review — Count the Paths, Not the Nodes

**Would I finish it?** yes. The opening (every student has a node, almost none can reach their homework) is a GraphRAG failure I have shipped, and the 25,000 percent example kept me reading.
**Would I share it?** yes, with the team building our GraphRAG retrieval layer, especially whoever owns the "graph completeness" dashboard.

## What lands
- "The diagram proves the path is *allowed*. It says nothing about whether it *exists*." This is the line I'd quote in a design review.
- Splitting population coverage from hydration. We blend these into one retrieval-recall number all the time, and then we can't tell whether to fix the ETL or the query layer.
- "If the source can't tell you how many records *should* be there, report counts... Don't invent a precise percentage." The post admits its metrics are proposals and says what would make them worth keeping.
- The diagram puts each metric on its own arrow, and that does real work.

## Where I got lost or rolled my eyes
- "What homework is due for this student tomorrow?" The code only checks that `g.DueAt[a]` exists. It never checks that the due date falls tomorrow, or after the cutoff at all. A student whose only assignment was due last month counts as answerable.
- "Does each endpoint trace back to a source record?" The loop checks the offering against the source (`valid`), but not the assignment or the due date. The prose promises more than the snippet does.
- "names the first hop that is missing": with two valid offerings, `missing` is reset to `"has_assignment"` on each pass. A student whose first offering gets as far as an assignment with no due date, and whose second offering has no assignments, is reported as `has_assignment`. That's the last hop tried, not the deepest one reached. Small, but readers will copy this loop.
- "A competency question is a question the graph is built to answer." Good definition, but the idea is from Grüninger and Fox (1995). If it's written as if it were new, ontology people will notice, so give it one line of credit.
- "only earn their keep if they predict whether the downstream task succeeds" is the claim I care most about, and the post never shows it.

## Missing for me
- The model's side of the failure. Show one trace in which the agent gets an empty traversal and confidently answers "No homework due." That's the reason path coverage matters for LLMs and not only for BI.
- A link from hydration to the eval metrics I already use (context recall/precision, RAGAS-style), so I know where this fits in my harness.
- One sentence on how "competency-question coverage... with the required evidence" is actually scored. Is it automated, or judged by a person or an LLM?

## Top 3 edits (ranked)
1. Make the code match the claims: filter `due_at` to the question's window, check that the assignment is source-backed, and track the deepest hop reached. Or narrow the prose so it only promises what the code does.
2. Add a short model trace showing the empty-path failure turning into a confident wrong answer, and say how you would check that path coverage predicts task success (even a planned eval is enough).
3. Credit competency questions to Grüninger and Fox, and put hydration next to context recall so AI readers can place it.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
