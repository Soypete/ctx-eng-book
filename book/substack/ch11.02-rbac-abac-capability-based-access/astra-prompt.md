You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch11.02-rbac-abac-capability-based-access/post.md. The only other file you may
edit is book/substack/ch11.02-rbac-abac-capability-based-access/diagram-1.mmd, and only if the
diagram must change.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch11.02-rbac-abac-capability-based-access/draft.md — the current draft and
   the reference for Miriah's voice.
3. book/substack/ch11.02-rbac-abac-capability-based-access/review-fullstack.md, review-ai.md,
   review-data.md — three reader reviews.
4. book/substack/ch11.02-rbac-abac-capability-based-access/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch11-stop-giving-agents-permissions/modules/ch11.02-rbac-abac-capability-based-access.md
   (and its .outline.md beside it) — the book module the post is condensed from. Use it to
   check facts; do not copy it wholesale.
6. book/examples/ch11.02-rbac-abac-capability-based-access/ — the runnable example code.

There are no author notes for this post: the "## Miriah's notes" sections at the end of
each review are intentionally empty, and the author has approved rewriting without them.
Instead, apply the reviewers' edits that fit the post's single argument (OAuth is not least
privilege; agents need access scoped by role, attributes, and capabilities per task) and
GUIDELINES.md. Skip reviewer suggestions that would broaden the post beyond that argument.
Do not add any claim, number, or citation that is absent from the module.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.02-rbac-abac-capability-based-access/diagram-1.png),
never a ```mermaid block, with a one-line caption; if you change what the diagram shows,
edit book/substack/ch11.02-rbac-abac-capability-based-access/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken verbatim from
book/examples/ch11.02-rbac-abac-capability-based-access/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.02-rbac-abac-capability-based-access
for the full program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: OAuth Is Not Least Privilege
subtitle: <one sentence>
module: ch11.02-rbac-abac-capability-based-access
mood: professor
scheduled: 2027-02-17
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
