# Full-stack engineer review — Your Graph Edge Forgot the Contract

**Would I finish it?** yes — the Acme opening is a bug I could ship next sprint, and the Go function pays it off. I skimmed the open-world section, though.
**Would I share it?** yes — with my team's tech lead, the week we start letting the assistant answer "can we do X?" from our own data.

## What lands
- The opening. "The edge was precise, inspectable, and wrong for this question" is the whole post in one line, and it reads like a prod incident, not theory.
- `CanSupply` is short, readable, and puts region and time in the function signature. "The decision depends on region and time, so the lookup does too" is a rule I can apply in code review.
- Schema, taxonomy, and ontology are separated in three bullets with one ticket example. "It adds meetings" made me laugh, and it's true.
- The diagram caption tells me what to look at. I stopped there.

## Where I got lost or rolled my eyes
- "Declare that a supplier must be a vendor, and a reasoner ... may *infer* that whatever appears as a supplier is a vendor instead of rejecting the bad record." I read it twice. I don't run a reasoner, so I can't tell whether this affects me or is a warning for RDF shops.
- "If a question that spans several relationships can already be answered by embedding search plus keyword search plus a reranking model, you have not yet shown that you need a graph." Fair, but my RAG box doesn't have a reranker. That sentence assumes a stack I don't have.
- "When the answer is yes, the model gets `contract:44` to cite." Gets it how? Is `CanSupply` a tool the model calls, or does my service call it before the prompt is built? This is where I'd actually change code, and the post doesn't say.
- `continue // invalid records never become evidence` drops bad rows silently. In prod I'd want a log line or a metric, or nobody learns the data is broken.

## Missing for me
- A Postgres translation. `supply-agreement:981` is a join table with `region`, `effective_from`, `effective_to`, and a `source_contract_id` FK. Three lines of DDL would tell me I can do this Monday without a graph database.
- One sentence on where the check sits in the request path: tool schema, middleware, or pre-prompt lookup.
- What happens when two agreements match. The loop returns the first one.

## Top 3 edits (ranked)
1. Add a short SQL table (or a sentence) after the `supply-agreement` block showing it is a join table with validity dates. Most readers store this in Postgres, not RDF.
2. Say where `CanSupply` sits relative to the model: exposed as a tool, or run before the prompt, and what the model sees on a refusal.
3. Cut or shorten the reasoner example, or add one line saying "if you're not on RDF/OWL, your `Validate` is already closed-world; keep it."

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
