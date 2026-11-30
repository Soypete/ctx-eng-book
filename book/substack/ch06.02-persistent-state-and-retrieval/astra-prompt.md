You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch06.02-persistent-state-and-retrieval/post.md. The only other file you
may edit is book/substack/ch06.02-persistent-state-and-retrieval/diagram-1.mmd, and
only if the diagram must change. Do not edit any other file.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch06.02-persistent-state-and-retrieval/draft.md — the current draft
   and the reference for Miriah's voice.
3. book/substack/ch06.02-persistent-state-and-retrieval/review-fullstack.md,
   review-ai.md, review-data.md — three reader reviews.
4. book/substack/ch06.02-persistent-state-and-retrieval/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch06-memory-is-a-database-problem/modules/ch06.02-persistent-state-and-retrieval.md
   (and its .outline.md) — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

There are no author notes for this post: the "## Miriah's notes" section at the end of
each review is empty on purpose, and Miriah has approved this rewrite without them.
Apply the reviewers' edits that fit the post's single argument (persistent state needs
an explicit source of truth, a governed write path, and a read path that knows when a
derived copy such as a search index is insufficient) and the guidelines. Do not add
claims, numbers or citations absent from the module. Where reviewers disagree, prefer
the change that makes the post more concrete.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance.

The post must keep: at least one diagram embedded as a Markdown image link to
https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch06.02-persistent-state-and-retrieval/diagram-1.png
(never a ```mermaid block) with a one-line caption; if you change what the diagram
shows, edit diagram-1.mmd too; a short code excerpt (15 lines or fewer, fenced and
language-tagged) taken verbatim from
book/examples/ch06.02-persistent-state-and-retrieval/ (example.py or test_example.py)
with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.02-persistent-state-and-retrieval
for the full program (never paste the whole program); and a "## Guidelines" section of
3–7 imperative rules. Keep any numbers and citations exactly as the module supports
them; do not add new ones. Keep the bridge to the previous post and the pointer to the
next post as the draft has them. Use absolute URLs only.

Start the file with:
---
title: Your Search Index Is Not the Source of Truth
subtitle: <one sentence>
module: ch06.02-persistent-state-and-retrieval
mood: professor
scheduled: 2026-12-07
---
(You may sharpen the title if a reviewer or the editor asks for it; keep it at most 72
characters.) Then the post body in Markdown. When done, reply with a 3-line summary of
what you changed.
