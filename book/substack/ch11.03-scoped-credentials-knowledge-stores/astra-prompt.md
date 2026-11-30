You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch11.03-scoped-credentials-knowledge-stores/post.md. The only other file you may
edit is book/substack/ch11.03-scoped-credentials-knowledge-stores/diagram-1.mmd, and only if the
diagram must change.

There are no author notes for this post. The "## Miriah's notes" sections at the end
of each review are empty on purpose: Miriah explicitly approved this rewrite without
her notes. Apply the reviewers' and editor's edits that fit the post's single argument
(the model sees an interface and a scoped result, never the credential; credentials live
with a broker and executor outside the model's context) and book/substack/GUIDELINES.md.
Do not add any claim, number, citation, or prior-art reference that is absent from the
book module below; if a reviewer asks for something the module does not support, skip it.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch11.03-scoped-credentials-knowledge-stores/draft.md — the current draft
   (if post.md already exists, rewrite from post.md and use draft.md as the reference for
   Miriah's voice).
3. book/substack/ch11.03-scoped-credentials-knowledge-stores/review-fullstack.md,
   review-ai.md, review-data.md — three reader reviews. Their "## Miriah's notes"
   sections are empty (see above).
4. book/substack/ch11.03-scoped-credentials-knowledge-stores/editor-review.md — flow and
   cohesion findings; fix every one, and introduce each concept before it is used.
5. book/chapters/ch11-stop-giving-agents-permissions/modules/ch11.03-scoped-credentials-knowledge-stores.md
   — the book module the post is condensed from. Use it to check facts; do not copy it
   wholesale.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch11.03-scoped-credentials-knowledge-stores/diagram-1.png)
(never a ```mermaid block) with a one-line caption; if you change what the diagram
shows, edit book/substack/ch11.03-scoped-credentials-knowledge-stores/diagram-1.mmd too; a
short code excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch11.03-scoped-credentials-knowledge-stores/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch11.03-scoped-credentials-knowledge-stores
for the full program (never paste the whole program), and a "## Guidelines" section of
3–7 imperative rules. Keep any numbers and citations exactly as the module supports
them; do not add new ones. Use absolute URLs only.

Start the file with:
---
title: Your Agent Doesn't Need the API Key
subtitle: <one sentence>
module: ch11.03-scoped-credentials-knowledge-stores
mood: professor
scheduled: 2027-02-19
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
