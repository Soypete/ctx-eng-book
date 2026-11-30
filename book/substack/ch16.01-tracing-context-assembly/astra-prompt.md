You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch16.01-tracing-context-assembly/post.md. The only other file you may
edit is book/substack/ch16.01-tracing-context-assembly/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch16.01-tracing-context-assembly/draft.md — the current draft (if
   post.md already exists, rewrite from post.md and use draft.md as the reference for
   Miriah's voice).
3. book/substack/ch16.01-tracing-context-assembly/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews. Each ends with a "## Miriah's notes" section.
   For this post those sections are intentionally empty: there are NO author notes.
   Miriah has explicitly approved this rewrite without her notes. Instead, apply the
   reviewers' suggested edits that fit the post's single argument (trace the
   context-assembly pipeline, not the model's mind) and GUIDELINES.md. Do not add any
   claim, number, tool, standard, or citation that is absent from the module; if a
   reviewer asks for something the module does not support, skip it or phrase it as
   the module does.
4. book/substack/ch16.01-tracing-context-assembly/editor-review.md — flow and cohesion
   findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch16-observability-for-context-systems/modules/ch16.01-tracing-context-assembly.md
   — the book module the post is condensed from (its outline is the sibling
   .outline.md). Use it to check facts; do not copy it wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete, as long as the module
supports it.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch16.01-tracing-context-assembly/diagram-1.png),
never a ```mermaid block, with a one-line caption; if you change what the diagram
shows, edit book/substack/ch16.01-tracing-context-assembly/diagram-1.mmd too; a short
code excerpt (15 lines or fewer, fenced and language-tagged) taken verbatim from
book/examples/ch16.01-tracing-context-assembly/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch16.01-tracing-context-assembly
for the full program (never paste the whole program); and a "## Guidelines" section
of 3–7 imperative rules. Keep the post 900–1,600 words and standalone (no "as we saw
in Chapter N"). Keep any numbers and citations exactly as the module supports them;
do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Trace the Pipeline, Not the Model's Mind
subtitle: <one sentence>
module: ch16.01-tracing-context-assembly
mood: confused
scheduled: 2027-04-14
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
