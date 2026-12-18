You are rewriting a technical Substack post for Miriah Peterson (@soypetetech).
Work in the repository at /Users/soypete/code/misc/ctx-eng-book. Write the final post to book/substack/ch17.01-evals-and-benchmarks/post.md. The only other file you may
edit is book/substack/ch17.01-evals-and-benchmarks/diagram-1.mmd, and only if the diagram must change.

There are no author notes for this post. The "## Miriah's notes" sections at the end of
each review are empty on purpose: the author has approved this rewrite without notes.
Apply the reviewers' edits that fit the post's single argument (an eval result is a
bounded claim about the whole path from context to outcome, so report the checkpoints
separately and let a release gate with pre-set rules, not a better average, decide
whether to ship) and the guidelines. Do not add claims, numbers, or citations that are
absent from the book module, even when a reviewer asks for them; if a requested edit
needs a fact the module does not support, leave it out or phrase it as a question for
the reader.

Read, in this order:
1. book/substack/GUIDELINES.md — the style and required elements. These are hard
   requirements.
2. book/substack/ch17.01-evals-and-benchmarks/draft.md — the current draft (if post.md already exists,
   rewrite from post.md and use draft.md as the reference for Miriah's voice).
3. book/substack/ch17.01-evals-and-benchmarks/review-fullstack.md, review-ai.md, review-data.md — three
   reader reviews. The "## Miriah's notes" section at the end of each review would be the
   author's direction; here they are empty (see above).
4. book/substack/ch17.01-evals-and-benchmarks/editor-review.md — flow and cohesion findings;
   fix every one, and introduce each concept before it is used.
5. book/chapters/ch17-evaluating-ai-systems/modules/ch17.01-evals-and-benchmarks.md
   — the book module the post is condensed from. Use it to check facts; do not copy it wholesale.
6. book/examples/ch17.01-evals-and-benchmarks/ (gate.go, gate_test.go, main.go, README.md) — the
   companion code. Any code excerpt in the post must match it exactly.

Rewrite the draft so it works for all three readers at once: keep the full-stack
reader's path to code, the AI engineer's demand for evidence and failure modes, and
the data engineer's concern for provenance, freshness and governance. Where reviewers
disagree, prefer the change that makes the post more concrete.

The post must keep: at least one diagram embedded as a Markdown image link to its
absolute raw GitHub URL
(https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch17.01-evals-and-benchmarks/diagram-1.png;
never a ```mermaid block) with a one-line caption; if you change what the diagram shows,
edit book/substack/ch17.01-evals-and-benchmarks/diagram-1.mmd too; a short code
excerpt (15 lines or fewer, fenced and language-tagged) taken from
book/examples/ch17.01-evals-and-benchmarks/ with a link to
https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch17.01-evals-and-benchmarks for the full
program (never paste the whole program), and a "## Guidelines"
section of 3–7 imperative rules. Keep any numbers and citations exactly as the
module supports them; do not add new ones. Use absolute URLs only. The post must stand
alone (no "as we saw in Chapter N") and stay within 900–1,600 words.

Start the file with:
---
title: A Better Average Is Not Permission to Ship
subtitle: <one sentence>
module: ch17.01-evals-and-benchmarks
mood: professor
scheduled: 2027-04-21
---
Then the post body in Markdown. When done, reply with a 3-line summary of what you
changed.
