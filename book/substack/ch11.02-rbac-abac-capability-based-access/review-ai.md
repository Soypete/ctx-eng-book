# AI engineer review — OAuth Is Not Least Privilege

**Would I finish it?** yes. The Globex opening is a failure I have watched happen, and the post is short enough to get through in one sitting.
**Would I share it?** yes, with the platform and security folks who sign off on our agent tool integrations. Probably not with my agent team, because it never gets to the agent-specific hard part.

## What lands
- "The model is the part that proposes. It is not the part that should decide." That is the right line to draw, and the diagram caption reinforces it.
- The ID-token section is short and correct. People do pass ID tokens to tool servers.
- The switch with empty `case`s that fall through to deny is a nice fail-closed pattern, and the explanation under it is clear.
- I appreciate the line "none of them is specific to AI." It's honest about what is new here.

## Where I got lost or rolled my eyes
- "the grant is derived by trusted code from an authenticated actor and a verified task." This is where the whole post is load-bearing, and it never explains how. In an agent, the model is what turns "the Q3 summary" into `acme/q3` or `globex/q3`. If the broker mints a grant for whatever report the model asks for, the capability just approves the bad proposal. Who verifies the task, and against what?
- The opening failure would be caught by the ABAC tenant check alone. As written, I can't tell what the capability adds beyond "check the tenant server-side," so the post's main argument is left unproven.
- "Record issuer, subject, audience, scope, policy version, decision ID, and outcome" (Guideline 7). But the code logs only an ID, policy version, subject, resource, and outcome. Either the guideline or the code is out of step with the other.
- No mention of prompt injection. That is the failure mode that makes this urgent for agents: a retrieved document tells the model to read `globex/q3`.

## Missing for me
- MCP. Its authorization spec is built on OAuth, and that is exactly where readers will try this. One paragraph on where the broker sits relative to an MCP server would make the post feel current.
- Multi-step and multi-agent flows: a grant per call means a broker round-trip on every tool call (what's the latency cost?), and subagent delegation ("delegation depth") is mentioned once and never shown.
- A test or eval that shows an injected instruction getting denied, not just a forged token.

## Top 3 edits (ranked)
1. Add a short paragraph on how the "verified task" gets bound to `acme/q3` without trusting the model, for example by resolving the resource from the user's session and tenant rather than from the tool-call arguments. Without it, the capability argument is circular.
2. Reframe the opening, or add a second example, so that it needs a per-operation grant and not just a tenant check. Prompt injection inside the right tenant (a restricted report, or a write instead of a read) would work.
3. Add one paragraph on MCP authorization, and make Guideline 7 match what the code actually logs.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
