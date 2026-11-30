You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch09.01-lexical-and-relational-retrieval/post.md. The only other file you may
edit is book/substack/ch09.01-lexical-and-relational-retrieval/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file in the repository.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch09.01-lexical-and-relational-retrieval/draft.md — the current draft
   (if post.md already exists, rewrite from post.md and use draft.md as the reference
   for Miriah's voice).
3. book/substack/ch09.01-lexical-and-relational-retrieval/review-fullstack.md,
   review-ai.md, review-data.md — three reader reviews.
   NOTE: The "## Miriah's notes" section at the end of each review is intentionally
   empty. There are no author notes for this post; the author has approved rewriting
   without them. Apply the reviewers' suggested edits that fit the post's single
   argument and book/substack/GUIDELINES.md, and skip ones that would widen the
   argument or need claims the module does not support. Do not add any claim, number,
   or citation that is absent from the module.
4. book/substack/ch09.01-lexical-and-relational-retrieval/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch09-retrieval-beyond-vector-databases/modules/ch09.01-lexical-and-relational-retrieval.md
   — the book module the post is condensed from. Use it to check facts; do not copy
   it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch09.01-lexical-and-relational-retrieval/diagram-1.png),
never a ```mermaid block, with a one-line caption; if you change what the diagram
shows, edit book/substack/ch09.01-lexical-and-relational-retrieval/diagram-1.mmd too; a
short code excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch09.01-lexical-and-relational-retrieval/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.01-lexical-and-relational-retrieval
for the full program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Don't Search for What You Can Look Up
subtitle: <one sentence>
module: ch09.01-lexical-and-relational-retrieval
mood: confused
scheduled: 2027-01-20
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
