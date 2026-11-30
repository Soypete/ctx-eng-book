You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch15.02-fine-tuning-and-lora/post.md. The only other file you may
edit is book/substack/ch15.02-fine-tuning-and-lora/diagram-1.mmd, and only if the diagram must change.

There are no author notes for this post. The "## Miriah's notes" sections at the end of
each review are empty on purpose: the author has approved this rewrite without notes.
Apply the reviewers' edits that fit the post's single argument (a LoRA adapter is a
release that needs provenance, a clean held-out evaluation, and a rollback path, not a
shortcut) and the guidelines. Do not add claims, numbers, or citations that are absent
from the book module, even when a reviewer asks for them; if a requested edit needs a
fact the module does not support, leave it out or phrase it as a question for the reader.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch15.02-fine-tuning-and-lora/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch15.02-fine-tuning-and-lora/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review would be the
   author's direction; here they are empty (see above).
4. book/substack/ch15.02-fine-tuning-and-lora/editor-review.md — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch15-when-context-engineering-stops-working/modules/ch15.02-fine-tuning-and-lora.md
   — the book module the post is condensed from. Use it to check facts; do not copy it wholesale.
6. book/examples/ch15.02-fine-tuning-and-lora/ (main.go, main_test.go, README.md) — the
   companion code. Any code excerpt in the post must match it exactly.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch15.02-fine-tuning-and-lora/diagram-1.png;
never a ```mermaid block) with a one-line caption; if you change what the diagram shows,
edit book/substack/ch15.02-fine-tuning-and-lora/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch15.02-fine-tuning-and-lora/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch15.02-fine-tuning-and-lora for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only. The post must stand
alone (no "as we saw in Chapter N") and stay within 900–1,600 words.

Start the file with:
---
title: A LoRA Adapter Is a Release, Not a Shortcut
subtitle: <one sentence>
module: ch15.02-fine-tuning-and-lora
mood: professor
scheduled: 2027-04-07
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
