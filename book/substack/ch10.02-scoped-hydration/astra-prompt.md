You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch10.02-scoped-hydration/post.md. The only other file you may
edit is book/substack/ch10.02-scoped-hydration/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file in the repository.

There are no author notes for this post. The "## Miriah's notes" sections at the end
of the three reviews are empty on purpose: Miriah has explicitly approved this rewrite
without notes. In their place, apply the reviewers' suggested edits that fit the post's
single argument (scope must be enforced inside every store before ranking: each adapter
declares a capability contract for the filters it can enforce, stores that cannot
enforce the task's scope are ineligible, and post-filtering a mixed-tenant top-k is
already too late) and the guidelines. Do not add any claim, number or citation that is
absent from the book module, even if a reviewer asks for one; if a reviewer wants
evidence the module does not have, leave it out rather than invent it.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch10.02-scoped-hydration/draft.md — the current draft (if post.md
   already exists, rewrite from post.md and use draft.md as the reference for
   Miriah's voice).
3. book/substack/ch10.02-scoped-hydration/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews. Their "## Miriah's notes" sections are
   empty (see above).
4. book/substack/ch10.02-scoped-hydration/editor-review.md — flow and cohesion
   findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch10-personalization-is-governed-data-access/modules/ch10.02-scoped-hydration.md
   (and ch10.02-scoped-hydration.outline.md beside it) — the book module the post is
   condensed from. Use it to check facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete, as long as it stays
within the post's single argument and adds nothing the module does not support.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.02-scoped-hydration/diagram-1.png,
never a ```mermaid block) with a one-line caption; if you change what the diagram shows,
edit book/substack/ch10.02-scoped-hydration/diagram-1.mmd too; a short code excerpt
(15 lines or fewer, fenced and language-tagged) taken verbatim from
book/examples/ch10.02-scoped-hydration/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.02-scoped-hydration
for the full program (never paste the whole program); and a "## Guidelines" section of
3–7 imperative rules, each traceable to something the post argues. The post must stand
alone (no "as we saw in Chapter N"), be 900–1,600 words, and keep any numbers and
citations exactly as the module supports them; do not add new ones. Use absolute URLs
only.

Start the file with:
---
title: Authorize Before You Rank
subtitle: <one sentence>
module: ch10.02-scoped-hydration
mood: professor
scheduled: 2027-02-05
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
