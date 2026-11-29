# AI engineer review — Your Most Popular Tool Might Be Your Worst Interface

**Would I finish it?** yes — the denominator and executed-versus-proposed distinctions reward careful reading.
**Would I share it?** yes — with teams treating tool-call reduction as an agent quality metric.

## What lands
- “A smaller repeated-call rate could mean the interface improved.” The following counterexamples correctly resist optimizing a proxy.
- The SQL preserves run boundaries and includes completed runs with no events, two easy measurement errors.

## Where I got lost or rolled my eyes
- “Evaluate the change against the old contract on comparable tasks, including ambiguous names and cases with no authorized match.” This leaves the central evaluation underspecified. Who labels the correct customer, how is clarification judged, and which model/prompt settings stay fixed? A terminal `completed` label is not a correctness label.
- “There is a useful representation analogy in Ritter and colleagues' TwiCal work”: the draft explicitly disclaims direct applicability, so this paragraph adds little evidence for the proposed intervention.

## Missing for me
- A tiny before/after evaluation table with adjudicated identity correctness, clarification rate, and repeat rate on the same task set.
- A note that adjacent identical tool names detect only one pattern: search/read/search loops are missed, while useful successive searches can be counted.

## Top 3 edits (ranked)
1. Define ground truth and acceptance criteria for the proposed interface experiment; hold model and task distribution fixed or report their changes.
2. Show two trajectories that the SQL flags differently and explain its false positives and blind spots.
3. Replace the TwiCal analogy with a concrete rollback rule tied to wrong-customer actions.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
