---
title: A Path Is Not a Boundary
module: ch12.03-mounts-namespaces-isolation
scheduled: 2027-03-03
mood: mean
---

The assistant works for a customer called Acme, and every file it can read lives under `/tenant/acme/`. The code around the model checks that each requested path starts with that prefix before it opens anything. Then the model asks for `/tenant/acme/../globex/evidence/policy.txt`, the check says yes, and Globex's contract terms land in Acme's answer.

Nobody broke in. The string started with the right prefix. That is the whole bug, and it is easy to draw into a "multi-tenant agent workspace" diagram: a tidy tree of folders, one per customer, drawn as if the folders were walls.

This is part of my [context engineering series](https://substack.com/@soypetetech), where context means everything we put in front of a model so it can do one job. The last post argued that context should move between stages in typed envelopes, and that "mounting" a source is a useful picture only if the mount keeps the backend's real rules. This one asks what that picture actually protects. My answer: on its own, nothing.

## Names are not walls

Some vocabulary first. An **agent** here is a model that proposes tool calls, such as "read this file," in a loop. The **host** is the application code around it that decides which calls actually run. A **tenant** is one customer whose data must never reach another customer's task.

A **namespace** is the set of names a task can see. For an agent, a clean one might look like this:

```text
/task/       validated task state
/evidence/   authorized retrieved items
/tools/      tool descriptions, not credentials
/scratch/    disposable working files
```

Each top-level entry is a **mount**: a name that points at some backing store, with rules about what you can do there. The list of mounts for one task is its **mount table**.

I like this layout. Paths make ownership and lifecycle visible: you can tell at a glance that `/scratch` is throwaway and `/evidence` is what the answer will cite. But visible is not enforced. A path is a string, and a string prefix such as `/tenant/acme` is not a security boundary. It holds only if every piece of code that turns the path into data binds it to a trusted identity and a policy, and the cheap version of that code doesn't.

The naive check fails in at least three ordinary ways:

- **Traversal.** `/tenant/acme/../globex/...` starts with the right prefix and resolves somewhere else.
- **Sibling prefixes.** `/tenant/acme-labs/...` also starts with `/tenant/acme`.
- **Symlinks.** A file inside Acme's folder can be a link to a file outside it, planted by a buggy or compromised tool. The prefix check reads the link's name, and the operating system follows it anyway.

None of these needs a clever attacker. A model that saw `..` in some training text and a tool that writes symlinks are enough.

## Let the host bind the tenant

The fix starts with one rule: **the tenant never appears in a path the model can write.** The host learns the tenant and task ID from authentication, before the model runs, and builds the mount table from them. The model sees `/evidence/policy.txt`. The host knows that, for this task, `/evidence` means Acme's evidence directory, read-only, and nothing else.

Then the resolver, the host code that turns a model-visible path into a real file, refuses anything it can't account for: paths that aren't clean, mounts that weren't declared for this task, writes to read-only mounts, and links that lead outside the mount. It also caps how much a single read can return, so one oversized file can't flood the model's context.

That covers the namespace. It is still only one layer. The namespace names the view; the host, the operating system's **sandbox** (the process, file, and network limits wrapped around a running tool), the network, and the backend (the database or service that owns the data) each have to enforce the part of the boundary they actually control.

![An authenticated task gives the host a mount table; the model's proposed path goes through the resolver, then the sandbox, then backend authorization, and any layer can deny.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch12.03-mounts-namespaces-isolation/diagram-1.png)

*Notice that the tenant enters from the authenticated task on the left, never from the model's path, and that three different layers can send a request to "deny."*

## Real isolation has names

When the agent runs code or tools, not just reads files, you need actual isolation, chosen for your threat model: separate processes, containers or other sandboxes, the operating system's own filesystem and user namespaces (Linux's way of giving a process a private view of files and users, a lower-level cousin of the namespace above), network policy, system-call filtering, resource limits, and distinct credentials per task. These are ordinary infrastructure controls. They have different guarantees, and each has its own escape risks.

So when someone says "the workspace is isolated," ask which of those are on. The phrase means nothing until it names its mechanisms.

Two more rules I'd tape to the monitor. Deny network destinations the task didn't declare, and mount only what the task needs, read-only where you can. And keep **backend authorization**, the permission check inside the database or service that owns the data, even inside a sandbox. A sandbox limits what a process can reach. It doesn't know whether this user may see this record.

Resource limits matter too: CPU, memory, wall time, process count, storage, output size, and tool-call count. Capture standard output, standard error, exit status, and committed effects as structured results the host can check. A crashed tool can still exhaust a shared pool or corrupt external state; process separation contains only the resources you actually isolated.

## The demo

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch12.03-mounts-namespaces-isolation) runs the same attempts, as tenant Acme, against the naive prefix check and against a per-task namespace. All tenants and data are invented.

```text
attempt (tenant acme)      naive prefix check                     per-task namespace
read own evidence          allow                                  allow
traversal to globex        LEAK: globex: INTERNAL contract terms  deny (path is not clean and absolute)
sibling prefix acme-labs   LEAK: acme-labs: INTERNAL pricing      deny (no such file or directory)
symlink escape             LEAK: globex: INTERNAL contract terms  deny (path escapes from parent)
write to evidence          wrote                                  deny (mount is read-only)
undeclared mount           allow                                  deny (no such mount)
oversized read             allow                                  deny (read exceeds limit)
write own scratch          wrote                                  wrote
```

The core of the resolver is short. `ns` is the task's namespace and `p` is the path the model proposed. Each mount opens through `os.Root`, a Go standard-library type that opens files relative to one directory and won't follow `..` or symlinks out of it:

```go
// The tenant is never in p: the host built ns.mounts from the authenticated task.
if !strings.HasPrefix(p, "/") || path.Clean(p) != p {
	return nil, "", ErrBadPath // "..", "//", and friends never reach the disk
}
name, rel, ok := strings.Cut(p[1:], "/")
m, declared := ns.mounts[name]
switch {
case !ok || rel == "":
	return nil, "", ErrBadPath
case !declared:
	return nil, "", ErrUndeclared // /billing was never mounted for this task
case write && m.Mode != ReadWrite:
	return nil, "", ErrReadOnly
}
// m.root is an os.Root: it refuses symlinks that point outside the mount.
```

The tests also check the part that matters most: two tasks for different tenants asking for the same `/evidence/policy.txt` get different files, because the tenant came from the host.

Be clear about what this example is not. It is path resolution, one layer. There is no process sandbox, no network policy, no CPU limit, and no backend authorization in it. It shows why a prefix isn't a boundary; it doesn't make anything safe by itself.

## Test the boundary, not the diagram

A workspace diagram is a claim. Treat it like one and try to break it: cross-tenant traversal, symlink escape, calls to undeclared network destinations, fork bombs, disk exhaustion, oversized output, stale mounts, a shared cache leaking between tenants, and writes through an adapter that is supposed to be read-only. Kill the worker in the middle of an operation and check that cleanup runs and external state recovers.

Then measure it: escape attempts, policy denials, resource-limit terminations, leaked mounts, cleanup time, noisy-neighbor impact (one task slowing down the others), and side effects nobody reconciled. One analogy to resist: the agent's propose-call-observe loop is not `fork`/`exec`. It is a workflow that needs durable state and supervision. The process picture is useful for containment and lifecycle, and that's where I'd stop using it.

## Guidelines

1. **Bind tenant and task identity in the host, from authentication.** Test that the same model-visible path resolves to different data for two tenants.
2. **Never accept a tenant or backing directory from a model-written path.** Reject paths that aren't clean and absolute before touching the disk.
3. **Declare a mount table per task, with a mode on each mount.** Deny undeclared mounts and writes to read-only ones, and test both.
4. **Resolve inside a root that refuses traversal and symlink escape.** Add a fixture with a planted symlink and a `..` path and expect a denial.
5. **Name the isolation mechanisms that are actually on.** Write down which of process, filesystem, network, syscall, resource, and credential isolation each workspace uses.
6. **Keep backend authorization inside the sandbox.** Test that a sandboxed task still gets a denial from the service for a record its user can't see.
7. **Break the boundary on purpose and measure the result.** Run traversal, exhaustion, and kill-mid-operation tests and track denials, terminations, leaked mounts, and unreconciled effects.

A namespace makes the context a task can reach visible, and that's valuable. Isolation is what makes it true, and only the layers you've named and tested count. Next in the [series](https://substack.com/@soypetetech), I'll turn this into a concrete per-task workspace: what goes in it, how it's created and cleaned up, and why the model should hold handles to secrets rather than the secrets themselves.
