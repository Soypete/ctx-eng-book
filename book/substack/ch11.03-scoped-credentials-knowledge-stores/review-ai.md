# AI engineer review — Your Agent Doesn't Need the API Key

**Would I finish it?** yes — the opener is a failure I have half-seen in a trace, and the six-step flow is a clean picture of where the line runs between model and host.
**Would I share it?** yes — with the teammate who wires our MCP tool servers, as the "why we don't pass the token through" link.

## What lands
- "The model did not 'steal' anything. It read the text it was given and repeated it." That is exactly the right way to frame it, with no hype about rogue models.
- The broker / handle / grant / executor vocabulary, and refusing to call it a "knowledge store." Good instinct.
- "A one-time token that the API happily accepts twice is a two-time token." That is the honest limit I would have raised myself.
- The test list is concrete: racing goroutines, the outage path, `read_secret` denied without an echo.

## Where I got lost or rolled my eyes
- `!strings.HasPrefix(resource, g.Resource)`: if the grant is `tickets/4`, this lets `tickets/42` through. In a post about tight scoping, the scope check in the code is the first thing I would screenshot. Either match on a path-segment boundary or explain why it's safe here.
- The opener never gets closed. The 401 that echoed headers came from the call that held the credential, so in this design that's the executor. The post doesn't say whether the executor scrubs errors before they become the "scoped result." That is the actual fix for the opening story.
- "That is the product promise: engineered context, not credential memory." That's a slogan, not an argument. Cut it.
- "Workload attestation... can strengthen broker decisions where your platform supports it." It's too vague to act on. Name SPIFFE/SPIRE or cloud workload identity, or drop it.

## Missing for me
- Prior art. This is OAuth token exchange (RFC 8693), audience-bound tokens, and macaroon-style attenuation, applied to agents. Say so. Naming the lineage makes me trust the post more, and it tells me what to search for. Also note that the MCP authorization spec explicitly forbids token passthrough.
- The confused-deputy failure. A prompt-injected document can still get the model to propose "read ticket 43" under the user's authority. The broker narrows that blast radius but doesn't stop it. One sentence would do.
- How the "never appears" test works: a canary secret, then grepping transcripts, traces, and memory? An AI engineer will want to copy that into their eval suite.

## Top 3 edits (ranked)
1. Fix or explain the `HasPrefix` resource check so the code shown can't widen a grant from `tickets/4` to `tickets/42`.
2. Close the opener's loop: state that the executor sanitizes resource-server errors and headers before anything goes back to the model, and add that to Guideline 1.
3. Add two sentences on prior art (RFC 8693 token exchange, macaroons, the MCP no-passthrough rule) and one on prompt injection as the failure mode the broker narrows but does not prevent.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
