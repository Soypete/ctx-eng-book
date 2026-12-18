You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch08.01-schemas-taxonomies-and-ontologies/post.md. The only other file
you may edit is book/substack/ch08.01-schemas-taxonomies-and-ontologies/diagram-1.mmd,
and only if the diagram must change. Do not edit any other file.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch08.01-schemas-taxonomies-and-ontologies/draft.md — the current draft
   and the reference for Miriah's voice.
3. book/substack/ch08.01-schemas-taxonomies-and-ontologies/review-fullstack.md,
   review-ai.md, review-data.md — three reader reviews.
4. book/substack/ch08.01-schemas-taxonomies-and-ontologies/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch08-knowledge-graphs-and-semantic-context/modules/ch08.01-schemas-taxonomies-and-ontologies.md
   (and its .outline.md) — the book module the post is condensed from. Use it to check
   facts; do not copy it wholesale.

There are no author notes for this post: the "## Miriah's notes" section at the end of
each review is empty on purpose, and Miriah has approved this rewrite without them.
Apply the reviewers' edits that fit the post's single argument (the representation you
choose decides which distinctions survive long enough for the model to see them: a
flat graph edge such as `acme supplies bolt-17` drops the region, dates, identity and
source authority a decision needs, so qualified assertions need their own identity and
the smallest representation that answers the competency question) and the guidelines.
Do not add claims, numbers or citations absent from the module. Where reviewers
disagree, prefer the change that makes the post more concrete.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance.

The post must keep: at least one diagram embedded as a Markdown image link to
https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.01-schemas-taxonomies-and-ontologies/diagram-1.png
(never a ```mermaid block) with a one-line caption; if you change what the diagram
shows, edit diagram-1.mmd too; a short code excerpt (15 lines or fewer, fenced and
language-tagged) taken verbatim from
book/examples/ch08.01-schemas-taxonomies-and-ontologies/ (main.go or main_test.go)
with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.01-schemas-taxonomies-and-ontologies
for the full program (never paste the whole program); and a "## Guidelines" section of
3–7 imperative rules. Keep any numbers and citations exactly as the module supports
them; do not add new ones. Keep the bridge to the previous post (semantics as the
layer between collecting context and acting on it) and the pointer to the next post
(RDF, OWL, SHACL and SPARQL) as the draft has them. Use absolute URLs only.

Start the file with:
---
title: Your Graph Edge Forgot the Contract
subtitle: <one sentence>
module: ch08.01-schemas-taxonomies-and-ontologies
mood: confused
scheduled: 2026-12-28
---
(You may sharpen the title if a reviewer or the editor asks for it; keep it at most 72
characters.) Then the post body in Markdown. When done, reply with a 3-line summary of
what you changed.
