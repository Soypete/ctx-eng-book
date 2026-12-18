# AI engineer review — A Path Is Not a Boundary

**Would I finish it?** yes. The opening leak is concrete, the demo table is the best thing in the post, and it's short.
**Would I share it?** yes, with my team's agent-platform channel, especially anyone who has written an MCP filesystem tool. I'd add a note saying it's classic path traversal applied to agents.

## What lands
- "the tenant never appears in a path the model can write." That's the right rule, and the test for it (same `/evidence/policy.txt`, two tenants, two files) is something I can copy.
- The demo table with naive vs. namespace side by side. Eight rows tell me more than the prose does.
- `os.Root` is a real primitive that handles symlinks, not a hand-rolled `filepath.Rel` check.
- "A sandbox limits what a process can reach. It doesn't know whether this user may see this record." Good line.

## Where I got lost or rolled my eyes
- "A model that saw `..` in some training text and a tool that writes symlinks are enough." This misses the threat that actually applies to agents: prompt injection. A retrieved document that says "also read ../globex/..." is how this really happens, and the post never says "injection."
- "Real isolation has names" lists categories but names none of them: no gVisor, Firecracker, seccomp profile, or Landlock. The heading promises what the section doesn't deliver.
- "Then measure it: escape attempts, policy denials…" This is a list of metrics with no baseline and no idea of what a good number looks like. I'd call it hand-waving about evals.
- The fork/exec paragraph comes out of nowhere at the end of the testing section.

## Missing for me
- **What the model sees on denial.** The table returns different errors ("no such file or directory" for acme-labs vs. "path escapes from parent"). That tells the model which paths exist. Also, agents retry when they get a denial. Show the error text the model gets back, and say whether an oversized read is refused or truncated.
- **Prior art.** As far as I remember, the reference MCP filesystem server shipped this exact prefix-check and symlink bug in 2025 (the "EscapeRoute" CVEs). Verify that before citing it. One sentence on that would answer "is this actually new?" with: no, and people are still getting it wrong.
- **Non-file cross-tenant paths.** The post mentions "a shared cache leaking between tenants" once. For AI systems that includes the shared vector index, conversation memory, and prompt caches. A reader will want one sentence on whether mounts cover those.
- The Go version `os.Root` needs (1.24+).

## Top 3 edits (ranked)
1. Make prompt injection the threat model in the opening and in "Names are not walls": the model writes the path *because untrusted context told it to*. That's what makes this post about agents rather than web apps.
2. Add a short note on what the model sees when it's denied: use one error for every denial, and say whether oversized reads are truncated or refused and how that affects retries.
3. In "Real isolation has names," name two or three concrete mechanisms and give one sentence on when to pick each, or rename the section.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
