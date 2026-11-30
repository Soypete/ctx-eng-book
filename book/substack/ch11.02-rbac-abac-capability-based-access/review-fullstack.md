# Full-stack engineer review — OAuth Is Not Least Privilege

**Would I finish it?** yes. The Globex opening describes a bug I could ship next sprint, and the Go snippet pays it off.
**Would I share it?** yes, with the teammate who wired our chat assistant to the API using the user's session token.

## What lands
- The opening: "Every protocol step was correct. The authority was still wrong." It's short, it's concrete, and I'd quote it in a design review.
- The diagram caption, "the model's arrow only reaches the report server." That's the one picture I'd keep.
- The `switch` with empty cases falling through to deny is a nice fail-closed pattern. I'd steal it.
- Guidelines 1 and 4 are written as tests. I know how to act on those on Monday.

## Where I got lost or rolled my eyes
- "Relationship-based policy follows governed relationships". It gets defined and then never comes up again. Either use it in the example or cut it.
- "A capability can be a protected object reference or a cryptographically verifiable token… delegation depth, and quantitative bounds." This section is a wall of terms with no tie to the report server. I skimmed it.
- "Each empty `case` exits the switch". Go devs know this. Anyone coming from C or JS will read it as fallthrough. You explain it, but only after the code. Put one line before the snippet so I don't misread it.
- `s.Broker.grants[token]`: the report server reads the broker's private map directly. In my stack that's a network call (token introspection) with latency and a failure mode, and the post never says so. You mention "availability dependency" in the abstract but not here, where it actually bites.
- Guideline 7 says to log "issuer, subject, audience, scope, policy version, decision ID". The code logs ID, policy version, subject, resource, and outcome. The post contradicts its own example.

## Missing for me
- The request flow in my terms: user request, then the model proposes a tool call, then the host asks the broker for a grant, then the host attaches the grant, then the resource server checks it. The diagram implies this, but I'd like it as five numbered lines or a sequence diagram. Where does `acme` (the tenant) come from, the session or the model's arguments?
- What happens to latency if I mint a grant for every tool call? Do I cache it? Per task or per call?
- What does the model get back on a deny? Does it retry, apologize, or loop?

## Top 3 edits (ranked)
1. Add a five-step request flow (session, then model proposal, then broker mint, then host attaches the grant, then the server checks it). Say explicitly that the tenant comes from the authenticated session and never from the model's arguments. That's the actual fix for the Globex bug, and right now it's only implied.
2. Make Guideline 7 match what the code logs, or extend the `Audit` struct so it does.
3. Cut or shrink the capability-constraints paragraph and the relationship-based policy bullet. Spend those words on what a deny looks like to the model and to the user.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
