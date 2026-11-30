You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch06.03-user-session-workflow-state/post.md. The only other file you may
edit is book/substack/ch06.03-user-session-workflow-state/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file, do not run git commit or push, and do
not contact Substack.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch06.03-user-session-workflow-state/draft.md — the current draft and
   the reference for Miriah's voice.
3. book/substack/ch06.03-user-session-workflow-state/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews.
4. book/substack/ch06.03-user-session-workflow-state/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch06-memory-is-a-database-problem/modules/ch06.03-user-session-workflow-state.md
   (and its .outline.md alongside it) — the book module the post is condensed from.
   Use it to check facts; do not copy it wholesale.
6. book/examples/ch06.03-user-session-workflow-state/ — the companion Go example the
   code excerpt must come from.

There are no author notes for this post. The "## Miriah's notes" sections at the end
of each review are empty on purpose: the author approved rewriting without notes. In
place of her notes, apply the reviewers' edits that fit the post's single argument
(user, session, and workflow state need distinct contracts — owner, lifetime, and the
event that ends it — even when they share a database) and GUIDELINES.md. Skip reviewer
suggestions that would widen the post beyond that argument. Do not add any claim,
number, citation, or tool that is absent from the module.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch06.03-user-session-workflow-state/diagram-1.png;
never a ```mermaid block) with a one-line caption; if you change what the diagram
shows, edit book/substack/ch06.03-user-session-workflow-state/diagram-1.mmd too; a short
code excerpt (15 lines or fewer, fenced and language-tagged) taken verbatim from
book/examples/ch06.03-user-session-workflow-state/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch06.03-user-session-workflow-state
for the full program (never paste the whole program); and a "## Guidelines" section of
3–7 imperative rules, each traceable to something the post argues. Keep any numbers
and citations exactly as the module supports them; do not add new ones. Use absolute
URLs only. The post must stand alone (no "as we saw in Chapter N") and stay within the
length range GUIDELINES.md sets.

Start the file with:
---
title: Your Chat Session Is Not a Workflow Checkpoint
subtitle: <one sentence>
module: ch06.03-user-session-workflow-state
mood: broken
scheduled: 2026-12-09
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
