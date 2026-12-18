You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch14.07-extraction-method-selection/post.md. The only other file you may
edit is book/substack/ch14.07-extraction-method-selection/diagram-1.mmd, and only if the diagram must change.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch14.07-extraction-method-selection/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch14.07-extraction-method-selection/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" sections at the end of each review are
   empty on purpose: there are no author notes for this post, and the author has
   approved rewriting without them. Apply the reviewers' edits that fit the post's
   single argument (route each assertion type to the cheapest extraction method that
   meets its contract, rather than choosing one extractor per document) and the
   guidelines. Skip suggestions that would widen the post beyond that argument, and
   do not add claims, numbers or citations that are absent from the book module.
4. book/substack/ch14.07-extraction-method-selection/editor-review.md (if present) — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch14-the-cost-of-context/modules/ch14.07-extraction-method-selection.md — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where
reviewers disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL (never a ```mermaid block) with a one-line caption; if you
change what the diagram shows, edit book/substack/ch14.07-extraction-method-selection/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch14.07-extraction-method-selection/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch14.07-extraction-method-selection for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Route the Assertion, Not the Document
subtitle: <one sentence>
module: ch14.07-extraction-method-selection
mood: professor
scheduled: 2027-03-31
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
