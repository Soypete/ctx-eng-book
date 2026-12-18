# AI engineer review — Handles, Not Secrets

**Would I finish it?** yes. The `env` opening is a leak I have seen in real agent transcripts, and the broker snippet is short enough to check line by line.
**Would I share it?** yes, with the platform team that runs our tool-calling agents. I'd add a caveat about prompt injection, which the post never raises.

## What lands
- "Deleting a folder did not take back any authority." Most posts on agent sandboxing miss this.
- The order of checks in `Invoke` (unknown, revoked, wrong task, then secret) is a good pattern to copy.
- The test that scans every workspace file and audit event for the token is a cheap eval, and teams can actually run it.
- The symlink and root-drift cleanup tests are failure modes I hadn't seen named before.

## Where I got lost or rolled my eyes
- "if l.task != task { // a handle copied into another workspace is inert". Where does `task` come from? If the caller passes it in, anyone holding a copied handle can pass the copied task ID too, and the check does nothing. The host has to attest it. The post needs to say that.
- "a grant to use one secret for one task until it is revoked". There is no TTL. If the run crashes, cleanup never runs and the lease stays alive forever. "Orphan cleanup" shows up later in a list, but it is never tied back to this.
- "Everything in this tree should be safe for the model to read". `evidence/` holds retrieved content, and that content is untrusted. Keeping the secret out of the model doesn't stop misuse: an injected instruction can still get the agent to call the ticket API with a handle that is valid. The handle is authority. The post treats it as if it were harmless.
- The lifecycle section turns into a laundry list ("Test crash recovery, duplicate workers, orphan cleanup, stale credentials, malicious archives..."). It names eight tests and five metrics but defines none of them. "Secret-scan hits" only counts verbatim matches. A model that base64-encodes or splits the token gets past it.
- Handles plus a broker is credential proxying, much like Vault dynamic secrets or OAuth token exchange. That's fine, but say so. Readers like me will trust the post more if it says what it borrows.

## Missing for me
- How this maps to MCP servers. Is the broker the MCP server? Does the handle go into the tool description the model sees?
- Scoping each handle to a tool and operation (read-only tickets versus write), not just to a task.
- What happens when the upstream response contains a secret and flows back into context.

## Top 3 edits (ranked)
1. Say that the host binds the task ID, never the caller, and give leases a TTL so a crashed run cannot leave live authority behind.
2. Add a paragraph saying a handle is still authority. Cover prompt injection through `evidence/` and how to scope handles per tool and operation to contain it.
3. Cut the lifecycle test and metric list to the two or three that matter, say how the secret scan handles encoded or split values, and add one line on prior art and MCP.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
