You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch07.06-information-extraction-pipelines/post.md. The only other file you may
edit is book/substack/ch07.06-information-extraction-pipelines/diagram-1.mmd, and only if the diagram must change.

There are no author notes for this post. The "## Miriah's notes" sections at the end of
each review are empty on purpose: the author approved this rewrite without notes. In
their place, apply the reviewers' edits (and every editor-review finding) that fit the
post's single argument — an extracted record is a proposal with a source, not a fact,
until validation decides it may be promoted into durable, queryable knowledge — and
that comply with book/substack/GUIDELINES.md. Skip reviewer suggestions that would widen
the post beyond that argument. Do not add any claim, number, citation, or example that
is absent from the module
(book/chapters/ch07-context-is-a-query/modules/ch07.06-information-extraction-pipelines.md)
or the companion code.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch07.06-information-extraction-pipelines/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch07.06-information-extraction-pipelines/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review would be the
   author's direction; here they are empty (see above).
4. book/substack/ch07.06-information-extraction-pipelines/editor-review.md — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch07-context-is-a-query/modules/ch07.06-information-extraction-pipelines.md
   (and its .outline.md beside it) — the book module the post is condensed from. Use it
   to check facts; do not copy it wholesale.
6. book/examples/ch07.06-information-extraction-pipelines/ (main.go, main_test.go,
   README.md) — the companion code. Any excerpt must match it exactly.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch07.06-information-extraction-pipelines/diagram-1.png,
never a ```mermaid block) with a one-line caption; if you change what the diagram shows,
edit book/substack/ch07.06-information-extraction-pipelines/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch07.06-information-extraction-pipelines/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch07.06-information-extraction-pipelines for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only. The post must stand
alone (no "as we saw in Chapter N"), keep the short bridge from the previous post
(public web pages kept as attributed evidence rather than trusting search rank), keep
the closing pointer to the next post (when validated relationships justify an explicit
schema or knowledge graph) without chapter numbers, and stay within the length range in
GUIDELINES.md.

Start the file with:
---
title: An Extracted Fact Is Only a Proposal
subtitle: <one sentence>
module: ch07.06-information-extraction-pipelines
mood: confused
scheduled: 2026-12-23
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
