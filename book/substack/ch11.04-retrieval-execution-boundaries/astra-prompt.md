You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch11.04-retrieval-execution-boundaries/post.md. The only other file you may
edit is book/substack/ch11.04-retrieval-execution-boundaries/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch11.04-retrieval-execution-boundaries/draft.md — the current draft (if
   post.md already exists, rewrite from post.md and use draft.md as the reference for
   Miriah's voice).
3. book/substack/ch11.04-retrieval-execution-boundaries/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews.
4. book/substack/ch11.04-retrieval-execution-boundaries/editor-review.md — flow and cohesion
   findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch11-stop-giving-agents-permissions/modules/ch11.04-retrieval-execution-boundaries.md
   — the book module the post is condensed from. Use it to check facts; do not copy it
   wholesale.

There are no author notes for this post. The "## Miriah's notes" sections at the end of
the reviews are empty on purpose: the author has approved this rewrite without notes.
In their place, apply the reviewers' edits that fit the post's single argument (read
access is not permission to act) and GUIDELINES.md, and skip edits that would widen the
post's scope. Do not add claims, numbers, or citations that are absent from the module.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL (never a ```mermaid block) with a one-line caption; if you
change what the diagram shows, edit
book/substack/ch11.04-retrieval-execution-boundaries/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch11.04-retrieval-execution-boundaries/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.04-retrieval-execution-boundaries
for the full program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Read Access Is Not Permission to Act
subtitle: <one sentence>
module: ch11.04-retrieval-execution-boundaries
mood: mean
scheduled: 2027-02-22
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
