You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch10.00-guardrails-and-ontology-based-validation/post.md. The only other file you may
edit is book/substack/ch10.00-guardrails-and-ontology-based-validation/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file: other agents are working on other modules in this
repository at the same time.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch10.00-guardrails-and-ontology-based-validation/draft.md — the current draft
   (if post.md already exists, rewrite from post.md and use draft.md as the reference for
   Miriah's voice).
3. book/substack/ch10.00-guardrails-and-ontology-based-validation/review-fullstack.md,
   review-ai.md, review-data.md — three reader reviews.
4. book/substack/ch10.00-guardrails-and-ontology-based-validation/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch10-personalization-is-governed-data-access/modules/ch10.00-guardrails-and-ontology-based-validation.md
   (and its .outline.md alongside it) — the book module the post is condensed from. Use it to
   check facts; do not copy it wholesale.

There are no author notes for this post. The "## Miriah's notes" sections at the end of each
review are empty on purpose: the author has approved this rewrite without notes. In their
place, apply the reviewers' edits that fit the post's single argument and GUIDELINES.md, and
skip any edit that would widen the post beyond that argument. Do not add claims, numbers,
citations, or examples that are absent from the module.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch10.00-guardrails-and-ontology-based-validation/diagram-1.png;
never a ```mermaid block) with a one-line caption; if you change what the diagram shows, edit
book/substack/ch10.00-guardrails-and-ontology-based-validation/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch10.00-guardrails-and-ontology-based-validation/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch10.00-guardrails-and-ontology-based-validation
for the full program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only. Length 900–1,600 words.
The post must stand alone (no "as we saw in Chapter N").

Start the file with:
---
title: Every Guardrail Needs an Address
subtitle: <one sentence>
module: ch10.00-guardrails-and-ontology-based-validation
mood: broken
scheduled: 2027-02-01
---
Then the post body in Markdown. (You may sharpen the title if a reviewer or the editor review
calls for it, but keep it short.) When done, reply with a 3-line summary of what you changed.
