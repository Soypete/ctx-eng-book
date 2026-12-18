# AI engineer review — A Green Span Is Not a Receipt

**Would I finish it?** yes. The five-way breakdown of why a document was missing is the most useful part. I've watched teams retune a reranker when the doc actually got cut by the budget.
**Would I share it?** yes. I'd send it to whoever owns our agent tracing, along with a note that it's OpenTelemetry GenAI spans plus OpenLineage-style provenance under a new name.

## What lands
- Keeping "candidate generation" separate from "admission" and recording an outcome for every candidate. Most RAG eval harnesses only log the top-k, so you can't tell "removed by budget" apart from "below cutoff."
- "Ambiguous" as a first-class state for timeouts, plus keying lineage by operation instead of by process. The rolling-deploy example is concrete and correct.
- The digest caution: "a hash of a short, guessable value like an account number is not a secret." Good, and people often get it wrong.

## Where I got lost or rolled my eyes
- "The receipt is the provider's confirmation that it accepted or completed the operation." With MCP or any third-party tool server, the tool result *is* the only confirmation I get. So what separates "the call into the application returned" from a receipt when I don't own the provider? The opening incident only works if the reader can tell those two apart in their own stack.
- "score the captured candidates with a new ranker." Replaying captured candidates can't surface documents the old retriever never returned, so a better recall stage looks like no change. The post sells replay as a diagnostic and never names this selection bias.
- The `Classify` snippet checks `Receipt` before `Authorized`. That means an unauthorized call that still got a receipt is reported as plain `Succeeded`. That's probably the right effect state, but it's also a security incident, and the post doesn't flag it.
- Nothing says whether this is new. Tracing vendors already capture prompt templates and retrieval docs. Tell me what they miss (rejected candidates, effect state) in one sentence.

## Missing for me
- Multi-turn agents. A tool's output becomes the next call's input. Does the manifest point at the earlier tool attempt's lineage record? Agent debugging lives on that edge.
- Replay with a nondeterministic model. Do you pin temperature or seed, or compare distributions?
- An example manifest row (role, source, version, policy decision) as JSON, so I can map it onto my span attributes.

## Top 3 edits (ranked)
1. Define a receipt for tools you don't own (MCP, SaaS APIs): what counts, and what to do when the provider has no idempotency or lookup endpoint you can reconcile against.
2. Add one sentence saying candidate replay only evaluates ranking and admission, not recall.
3. Show the edge from a tool result to the manifest so lineage chains across agent steps, and say in one line how this differs from what existing LLM tracing tools already record.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
