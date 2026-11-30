You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to
book/substack/ch15.03-distillation-and-specialized-models/post.md. The only other file you may
edit is book/substack/ch15.03-distillation-and-specialized-models/diagram-1.mmd, and only if the
diagram must change. Do not edit any other file in the repository.

Author notes: there are none for this post. The "## Miriah's notes" sections at the end
of the three reviews are empty on purpose; the author approved this rewrite without
notes. Apply the reviewers' edits and the editor-review findings that fit the post's
single argument and GUIDELINES.md. Skip reviewer suggestions that would widen the post
into a second argument. Do not add claims, numbers, or citations that are not in the
module.

Read, in this order:
1. book/substack/GUIDELINES.md: the style and required elements. These are hard
   requirements.
2. book/substack/ch15.03-distillation-and-specialized-models/draft.md: the current draft
   and the reference for Miriah's voice.
3. book/substack/ch15.03-distillation-and-specialized-models/review-fullstack.md, review-ai.md,
   review-data.md: three reader reviews (full-stack, AI, and data engineer personas).
4. book/substack/ch15.03-distillation-and-specialized-models/editor-review.md: flow and cohesion
   findings. Fix every one, and introduce each concept before it is used.
5. book/chapters/ch15-when-context-engineering-stops-working/modules/ch15.03-distillation-and-specialized-models.md:
   the book module the post is condensed from. Use it to check facts; do not copy it
   wholesale.
6. book/examples/ch15.03-distillation-and-specialized-models/ (main.go, main_test.go, README.md):
   the companion code. Any code excerpt must match it exactly.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete. The post must stand
alone for a reader who has not seen the book or the previous post (no "as we saw in
Chapter N"); keep a one-line bridge from the previous post (fine-tuning and LoRA
adapters as releases) and keep it 900 to 1,600 words.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.03-distillation-and-specialized-models/diagram-1.png
(never a ```mermaid block) with a one-line caption; if you change what the diagram
shows, edit book/substack/ch15.03-distillation-and-specialized-models/diagram-1.mmd too; a short
code excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch15.03-distillation-and-specialized-models/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.03-distillation-and-specialized-models
for the full program (never paste the whole program), and a "## Guidelines" section
of 3–7 imperative, testable rules, each traceable to something the post argues. Keep
any numbers and citations exactly as the module supports them; do not add new ones.
Use absolute URLs only.

Start the file with:
---
title: Promote the Cheapest Model That Passes
subtitle: <one sentence>
module: ch15.03-distillation-and-specialized-models
mood: professor
scheduled: 2027-04-09
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
