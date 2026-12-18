# Full-stack engineer review — A Path Is Not a Boundary

**Would I finish it?** yes. The opening bug is one I could write myself this afternoon, and the demo table proves it in eight rows.
**Would I share it?** yes. I'd send it to the teammate who built our "upload docs and ask questions" feature, and to whoever reviews our tool-call handlers.

## What lands
- The opener. `/tenant/acme/../globex/...` passing a `startsWith` check is the same bug as an unsanitized `req.params.path` in Express. I know it, and seeing it in an agent made the whole thing real.
- "the tenant never appears in a path the model can write." This is the Monday change: take tenant from the session or JWT in middleware, the same way I'd never trust `tenant_id` from a request body.
- The naive-versus-namespace table. I stopped scrolling there. Each row is a test case I can copy.
- "A sandbox limits what a process can reach. It doesn't know whether this user may see this record." That is a good line for a design review.

## Where I got lost or rolled my eyes
- "separate processes, containers or other sandboxes, the operating system's own filesystem and user namespaces ..., network policy, system-call filtering, resource limits, and distinct credentials per task." This reads like a list of things to buy. I run on a managed platform like Fly, Vercel, or ECS. Which of these do I already get, and which one should I add first?
- "Resource limits matter too: CPU, memory, wall time, process count..." and the whole "Test the boundary" section are two more long lists with nothing concrete behind them. The post loses speed here after the demo.
- "the agent's propose-call-observe loop is not `fork`/`exec`." This appears in the second-to-last paragraph, nothing sets it up, and I couldn't tell what mistake it was warning me about.
- Most of my data is in Postgres or S3, not on a filesystem. The post never maps `/evidence` onto a row-level-security policy or an S3 prefix, so I had to work out the translation myself. (An S3 prefix has the same sibling-prefix bug.)

## Missing for me
- A short snippet of the host side: middleware that reads tenant and task from auth and builds `ns.mounts`. The resolver snippet shows the check but not where the trusted input comes from, and that part is the main lesson.
- A sentence on what to do in TypeScript or Python, where `os.Root` doesn't exist (for example `realpath`, then compare against the root plus a trailing separator, or `openat2` with `RESOLVE_BENEATH`).
- A ranked "if you only do two things" list. Seven guidelines with equal weight is hard to act on.

## Top 3 edits (ranked)
1. Show the host binding step in code (auth context to mount table) next to the resolver. That is the actual fix and it is the only part of the defense the reader can't see.
2. Turn the isolation-mechanisms list into a short table of mechanism, what it stops, and a typical way to get it (container, seccomp profile, egress allowlist, per-task DB role), and say which to do first.
3. Add one paragraph that applies the idea beyond files: S3 prefixes, Postgres RLS keyed on the session's tenant, and object-store signed URLs. Then cut or set up the `fork`/`exec` aside.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
