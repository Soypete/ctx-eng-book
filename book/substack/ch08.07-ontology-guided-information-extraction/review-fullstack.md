# Full-stack engineer review — Your Ontology Is Not a Prompt

**Would I finish it?** yes. The Priya/Sam opener is a bug I have shipped (a "not" that got lost in a JSON field), and the `Decide` snippet showed up before I got bored.
**Would I share it?** yes. I'd send it to the teammate who just wired "extract action items from meeting notes" into our app with a giant system prompt.

## What lands
- The opener. "Every type is valid, the direction is right, and the fact is the opposite of what the note says" is a better argument than any paragraph of theory.
- "Treated as a proposal" maps straight onto how I already handle untrusted input: validate at the boundary, then write. Accept, review and quarantine read like HTTP 200/202/422, and I got them right away.
- The Go snippet is short, real and commented. "Decide never adds a relationship type" is the line I'd put in a PR description.
- The diagram caption ("the model's arrow ends at the checks, not at the graph") is the whole post in one sentence. I'd stop there even if I were skimming.

## Where I got lost or rolled my eyes
- "Source entailment asks whether the span actually asserts the fact." This is the check that actually fixes the opening bug, and the post defines it and then leaves it out "on purpose." I finished knowing exactly how my system fails and nothing about how to catch it besides a keyword tripwire.
- "Compile an extraction contract." What does the compiled thing look like? A JSON Schema I pass as `response_format`? A Go struct? A prompt section? "Compile" sounds like a build step, and I can't tell whether it's code or a doc.
- "because a model was creative on a Tuesday" is good. "the moment text becomes a fact in the graph" plus "promotion decision" plus "candidate" plus "contract" adds up to four new nouns in two sections, though, and I started losing track.
- The "Prove it beat something simpler" section lists six metrics but says nothing about how to measure entailment errors without the checker the post skipped.

## Missing for me
- A 10-line example of the contract artifact itself (JSON or YAML): two relations with domain and range, the qualifier fields, `unknown`/`out_of_scope`, and the version.
- Where the review queue lives in my stack. A Postgres table with a status column? Who works through it, and what's the latency cost of an async human in the loop?
- One sentence on how the contract becomes the model's structured-output schema, so the model can't return the wrong shape to begin with.

## Top 3 edits (ranked)
1. Show the compiled contract as a concrete JSON/YAML block next to the Go snippet, and say in one line how it feeds the model call (structured output or tool schema).
2. Give entailment at least a sketch: a second model call that answers "does this span assert X? yes/no/unclear," or an NLI check, routed to review when the answer isn't yes. Otherwise the opening bug never gets solved.
3. Add a short "Monday" paragraph: store candidates in a table with status and contract_version, write only accepted rows to the graph, and alert when review-queue volume climbs.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
