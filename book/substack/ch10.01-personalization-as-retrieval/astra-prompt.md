You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch10.01-personalization-as-retrieval/post.md. The only other file you may
edit is book/substack/ch10.01-personalization-as-retrieval/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file in the repository.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch10.01-personalization-as-retrieval/draft.md — the current draft (if
   post.md already exists, rewrite from post.md and use draft.md as the reference for
   Miriah's voice).
3. book/substack/ch10.01-personalization-as-retrieval/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews. Each ends with a "## Miriah's notes" section.
   For this post those sections are intentionally empty: there are no author notes, and
   Miriah has explicitly approved the rewrite without them. In their place, apply the
   reviewers' suggested edits that fit the post's single argument (memory is not an
   authorization model: personalization is retrieval that must be governed by identity,
   tenant and permission checks in code, not by instructions in the prompt) and the
   guidelines. Do not add any claim, number or citation that is absent from the book
   module, even if a reviewer asks for one; if a reviewer wants evidence the module does
   not have, leave it out rather than invent it.
4. book/substack/ch10.01-personalization-as-retrieval/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch10-personalization-is-governed-data-access/modules/ch10.01-personalization-as-retrieval.md
   (and its .outline.md beside it) — the book module the post is condensed from. Use it
   to check facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.01-personalization-as-retrieval/diagram-1.png,
never a ```mermaid block) with a one-line caption; if you change what the diagram shows,
edit book/substack/ch10.01-personalization-as-retrieval/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken verbatim from
book/examples/ch10.01-personalization-as-retrieval/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.01-personalization-as-retrieval
for the full program (never paste the whole program); and a "## Guidelines" section of
3–7 imperative rules, each traceable to something the post argues. The post must stand
alone (no "as we saw in Chapter N"), be 900–1,600 words, and keep any numbers and
citations exactly as the module supports them; do not add new ones. Use absolute URLs
only.

Start the file with:
---
title: Memory Is Not an Authorization Model
subtitle: <one sentence>
module: ch10.01-personalization-as-retrieval
mood: confused
scheduled: 2027-02-03
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
