You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch09.02-vector-and-semantic-retrieval/post.md. The only other file you may
edit is book/substack/ch09.02-vector-and-semantic-retrieval/diagram-1.mmd, and only if the diagram must change.

There are no author notes for this post. The "## Miriah's notes" sections at the end
of the reviews are empty on purpose: the author approved this rewrite without notes.
Apply the reviewers' edits that fit the post's single argument and the guidelines,
and do not add claims, numbers or citations that are absent from the book module.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch09.02-vector-and-semantic-retrieval/draft.md — the current draft and
   the reference for Miriah's voice.
3. book/substack/ch09.02-vector-and-semantic-retrieval/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews. Their "## Miriah's notes" sections are empty
   (see above).
4. book/substack/ch09.02-vector-and-semantic-retrieval/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch09-retrieval-beyond-vector-databases/modules/ch09.02-vector-and-semantic-retrieval.md
   — the book module the post is condensed from. Use it to check facts; do not copy it
   wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete, as long as it stays
within the post's single argument and adds nothing the module does not support.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL (never a ```mermaid block) with a one-line caption; if you
change what the diagram shows, edit book/substack/ch09.02-vector-and-semantic-retrieval/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch09.02-vector-and-semantic-retrieval/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch09.02-vector-and-semantic-retrieval for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: The Nearest Chunk Is Not the Answer
subtitle: <one sentence>
module: ch09.02-vector-and-semantic-retrieval
mood: confused
scheduled: 2027-01-22
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
