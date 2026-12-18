# Full-stack engineer review — An Ontology Is Not a Validator

**Would I finish it?** yes. The `prodcut-17` typo hook got me: "the reasoner made my bug a fact" is a prod incident I can picture. I skimmed the standards list and the benchmark paragraph, though.
**Would I share it?** yes, with the teammate who keeps pitching "let's put a knowledge graph behind the chat feature."

## What lands
- The opening. A rule that *creates* data where I expected it to *reject* data is the opposite of how a Postgres constraint works, and it stuck with me.
- "Same data, same shape, opposite answers." The two `Validate` calls are the best part of the post. That's a bug I can actually test for.
- The diagram caption ("rejection is its own path with a report, not a silent drop") is the kind of thing I'd copy into a design doc.
- The "smallest stack" checklist. "A foreign key and a parameterized join answer it? Use them." That's my Monday answer.

## Where I got lost or rolled my eyes
- "It's four (five, counting the one people forget)." I got a five-item glossary before any reason to care about items 2–4. I bailed on OWL until the inference section pulled me back.
- "That's a transactional acceptance rule, and it needs a check whose failure behavior is explicit." Right, but I live in that world already. Say "this is what a NOT NULL or FK constraint does for you in Postgres" and I'm with you in one sentence.
- "Real SHACL validators let you choose whether to apply RDFS inference before validating." Which ones? What's the flag called? Without a name I can't go check my own setup.
- The Allemang & Sequeda paragraph: "72% overall accuracy, 8% 'I don't know,' and a 20% error rate." I skipped it. It's hedged so carefully that I can't tell what I'm supposed to take from it.

## Missing for me
- Where this runs in *my* service. Is the SHACL check in the ingest worker, the API handler, or the triple store? A request/ingest sequence would tell me where the code goes.
- What "quarantine" looks like: a table, a dead-letter queue, a status field?
- Guideline 6 ("Reject queries that traverse a property in the wrong direction") has no code. Show me ten lines that check an LLM-generated query against domain/range before it runs. That's the LLM part I'd actually build.

## Top 3 edits (ranked)
1. Add a short snippet for Guideline 6 that checks the direction of a generated SPARQL query against the schema. It's the most LLM-specific promise in the post and the only one with no code.
2. Put the foreign-key comparison right after the typo story ("in Postgres an FK rejects this; RDFS range infers it") so app developers get the point before the glossary.
3. Name a real validator and its inference setting (or link the repo test that pins the order), and cut the benchmark paragraph down to one sentence.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
