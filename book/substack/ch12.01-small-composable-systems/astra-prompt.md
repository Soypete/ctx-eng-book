You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch12.01-small-composable-systems/post.md. The only other file you may
edit is book/substack/ch12.01-small-composable-systems/diagram-1.mmd, and only if the diagram must change.
Do not edit any other file, do not run git commit or push, and do not contact Substack.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch12.01-small-composable-systems/draft.md — the current draft and the
   reference for Miriah's voice.
3. book/substack/ch12.01-small-composable-systems/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews. Each ends with a "## Miriah's notes" section.
   Those sections are EMPTY ON PURPOSE: there are no author notes for this post, and the
   author has approved rewriting without them. Apply the reviewers' edits that fit the
   post's single argument (the draft's thesis that a diagram is not a contract: small
   composable components need explicit contracts, including failure semantics, at each
   boundary) and the guidelines. Skip reviewer suggestions that would widen the post
   into a second argument. Do not add claims, numbers, or citations that are absent
   from the module.
4. book/substack/ch12.01-small-composable-systems/editor-review.md — flow and cohesion
   findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch12-the-unix-philosophy-of-ai-systems/modules/ch12.01-small-composable-systems.md
   — the book module the post is condensed from. Use it to check facts; do not copy it
   wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL (never a ```mermaid block) with a one-line caption — the
current one is
https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch12.01-small-composable-systems/diagram-1.png ;
if you change what the diagram shows, edit
book/substack/ch12.01-small-composable-systems/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch12.01-small-composable-systems/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch12.01-small-composable-systems
for the full program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: A Diagram Is Not a Contract
subtitle: <one sentence>
module: ch12.01-small-composable-systems
mood: confused
scheduled: 2027-02-26
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
