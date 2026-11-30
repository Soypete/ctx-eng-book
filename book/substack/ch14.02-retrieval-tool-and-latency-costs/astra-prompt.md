You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch14.02-retrieval-tool-and-latency-costs/post.md. The only other file you
may edit is book/substack/ch14.02-retrieval-tool-and-latency-costs/diagram-1.mmd, and
only if the diagram must change. Do not edit any other file.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch14.02-retrieval-tool-and-latency-costs/draft.md — the current draft
   and the reference for Miriah's voice.
3. book/substack/ch14.02-retrieval-tool-and-latency-costs/review-fullstack.md,
   review-ai.md, review-data.md — three reader reviews.
4. book/substack/ch14.02-retrieval-tool-and-latency-costs/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch14-the-cost-of-context/modules/ch14.02-retrieval-tool-and-latency-costs.md
   (and its .outline.md) — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

There are no author notes for this post: the "## Miriah's notes" section at the end of
each review is empty on purpose, and Miriah has approved this rewrite without them.
Apply the reviewers' edits that fit the post's single argument (a correct result
delivered after its deadline is not reliable for a latency-sensitive task: retrieval
and tools spend two budgets at once, the task's deadline and the system's lifecycle
cost, and both must be managed on purpose) and the guidelines. Do not add claims,
numbers or citations absent from the module. Where reviewers disagree, prefer the
change that makes the post more concrete.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance.

The post must keep: at least one diagram embedded as a Markdown image link to
https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch14.02-retrieval-tool-and-latency-costs/diagram-1.png
(never a ```mermaid block) with a one-line caption; if you change what the diagram
shows, edit diagram-1.mmd too; a short code excerpt (15 lines or fewer, fenced and
language-tagged) taken verbatim from
book/examples/ch14.02-retrieval-tool-and-latency-costs/ (main.go or main_test.go)
with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.02-retrieval-tool-and-latency-costs
for the full program (never paste the whole program); and a "## Guidelines" section of
3–7 imperative rules. Keep any numbers and citations exactly as the module supports
them; do not add new ones. Keep the bridge to the previous post and the pointer to the
next post as the draft has them. Use absolute URLs only.

Start the file with:
---
title: Correct, Late, and Still Wrong
subtitle: <one sentence>
module: ch14.02-retrieval-tool-and-latency-costs
mood: broken
scheduled: 2027-03-19
---
(You may sharpen the title if a reviewer or the editor asks for it; keep it at most 72
characters.) Then the post body in Markdown. When done, reply with a 3-line summary of
what you changed.
