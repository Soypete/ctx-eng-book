You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch08-knowledge-graphs-and-semantic-context/post.md. The only other file you may
edit is book/substack/ch08-knowledge-graphs-and-semantic-context/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file in the repository.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch08-knowledge-graphs-and-semantic-context/draft.md — the current draft (if
   post.md already exists, rewrite from post.md and use draft.md as the reference for
   Miriah's voice).
3. book/substack/ch08-knowledge-graphs-and-semantic-context/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews (full-stack, AI, and data engineer personas).
4. book/substack/ch08-knowledge-graphs-and-semantic-context/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch08-knowledge-graphs-and-semantic-context/ch08-knowledge-graphs-and-semantic-context.md
   — the book chapter introduction the post is condensed from. Use it to check facts; do
   not copy it wholesale.
6. book/examples/ch08-knowledge-graphs-and-semantic-context/ — the companion Go example
   (main.go, semantic.go, semantic_test.go, README.md). Any code excerpt must come from here.

There are no author notes for this post. The "## Miriah's notes" sections at the end of
each review are empty on purpose: the author has approved this rewrite without notes.
Instead, apply the reviewers' suggested edits that fit the post's single argument (a
knowledge graph is one way to carry meaning; the design problem is meaning — including
the difference between "absent" and "never looked" — not graph storage) and
GUIDELINES.md. Skip reviewer suggestions that would widen the post beyond that one
argument. Do not add any claim, number, citation, or source that is absent from the
module or the draft.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08-knowledge-graphs-and-semantic-context/diagram-1.png;
never a ```mermaid block) with a one-line caption; if you change what the diagram shows,
edit book/substack/ch08-knowledge-graphs-and-semantic-context/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken verbatim from
book/examples/ch08-knowledge-graphs-and-semantic-context/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08-knowledge-graphs-and-semantic-context
for the full program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only. The post must stand
alone (no "as we saw in Chapter N"), and keep the draft's bridge from the previous post
and toward the next one. Length 900–1,600 words.

Start the file with:
---
title: The Graph Is Not the Point
subtitle: <one sentence>
module: ch08-knowledge-graphs-and-semantic-context
mood: confused
scheduled: 2026-12-25
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
