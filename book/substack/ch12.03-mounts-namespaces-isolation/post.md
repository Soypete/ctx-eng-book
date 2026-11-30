---
title: A Path Is Not a Boundary
subtitle: A task's paths describe what it can reach, but trusted identity and tested controls must enforce that promise.
module: ch12.03-mounts-namespaces-isolation
mood: mean
scheduled: 2027-03-03
---

The assistant works for a customer called Acme, and every file it should read lives under `/tenant/acme/`. The code around the model checks that each requested path starts with that prefix. Then the model asks for `/tenant/acme/../globex/evidence/policy.txt`, the check says yes, and Globex's contract terms land in Acme's answer.

The string started with the right prefix. That is the whole bug. Drawing a tidy tree of customer folders does not turn the folders into walls.

Last time, the problem was a handoff that dropped a policy's source and authorization. This time it is the address used to fetch the data in the first place. I like paths for organizing context: everything we put in front of a model so it can do a job. But I want the permission check to survive whatever path the model proposes. That is the argument: **a namespace names the view; enforcement makes the view true.**

## Names are not walls

An **agent** here is a model that proposes tool calls, such as “read this file,” in a loop. The **host** is the application code that decides which calls run. A **tenant** is a customer whose data must stay separate from other customers' tasks.

A **namespace** is the set of names a task can see. For example, `/task/` holds validated task state, `/evidence/` exposes authorized retrieved items, `/tools/` describes available tools, and `/scratch/` holds disposable working files.

A **mount** connects one of those names to a backing source and the operations allowed there. The task's list of mounts is its **mount table**. The layout tells me where evidence belongs and what I can throw away. It does not enforce either promise.

A prefix check fails in ordinary ways:

- **Traversal:** `/tenant/acme/../globex/...` starts with the allowed prefix but resolves elsewhere.
- **Sibling prefixes:** `/tenant/acme-labs/...` also starts with `/tenant/acme`.
- **Symbolic links:** a file name inside Acme's directory can point outside it. Checking the name does not stop the operating system from following the link.

The model's reason for proposing the path cannot be the security control. The host has to refuse an unauthorized operation even when the request looks plausible.

## Bind identity before resolving the path

My first change would be to take the tenant out of the path the model supplies. Bind tenant and task identity in the host, outside model control, then construct the mount table. The model asks for `/evidence/policy.txt`; the host decides which evidence that authenticated task may read.

The **resolver**, the code that turns a model-visible path into a backing resource, checks the declared mount and permitted operation. For files, it must also prevent traversal and links from escaping the mount. Read-only means writes fail, not that the directory has a polite name.

That is one layer. A **sandbox** applies execution limits around a running tool, such as process, filesystem, and network restrictions. **Backend authorization** is the permission check in the database or service that owns the data. Both still matter after the resolver accepts a path.

![The host builds a mount table from authenticated identity; model-proposed paths pass through a resolver, sandbox, and backend authorization, with denials at each layer.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch12.03-mounts-namespaces-isolation/diagram-1.png)

*Notice that identity enters through the authenticated task, while the model supplies only a proposed path.*

## Put the binding in code

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch12.03-mounts-namespaces-isolation) compares the prefix check with a per-task namespace. All customers and data are invented. Run `go run .` in that directory to see the attempts, and `go test .` to check the assertions.

Here is the mount-building loop. Before it runs, the constructor derives `tenantDir` and the task's `scratch` directory from the host-supplied task. `ns` is the namespace being built. `os.OpenRoot` creates an `os.Root`, a Go file-access handle that confines subsequent operations to a directory, including when resolving symbolic links.

```go
// Bind allowed operations to directories chosen by the host.
for name, m := range map[string]Mount{
	"evidence": {Dir: filepath.Join(tenantDir, "evidence"), Mode: ReadOnly},
	"scratch":  {Dir: scratch, Mode: ReadWrite},
} {
	r, err := os.OpenRoot(m.Dir)
	if err != nil {
		return nil, err
	}
	m.root = r
	ns.mounts[name] = &m
}
```

The example supplies a fixed task to demonstrate the binding; it does not implement authentication. A caller must supply trusted identity. The resolver then rejects unclean or relative paths, undeclared mounts, and writes to read-only mounts. File operations use the opened roots.

These are the demo's outcomes, condensed:

| Attempt as Acme | Prefix check | Per-task namespace |
|---|---|---|
| Read own evidence | Allow | Allow |
| Traverse to Globex | Leak Globex contract terms | Deny: unclean path |
| Use sibling prefix acme-labs | Leak acme-labs pricing | Deny: file not found |
| Follow escaping symbolic link | Leak Globex contract terms | Deny: path escapes root |
| Write to evidence | Write succeeds | Deny: read-only mount |
| Read undeclared mount | Allow | Deny: undeclared mount |
| Read oversized file | Allow | Deny: read exceeds limit |
| Write own scratch | Write succeeds | Write succeeds |

The tests also check tenant binding: the same `/evidence/policy.txt` resolves to different data for different tenants.

The denials above are diagnostic output, not a model-facing response contract. This example has no agent loop or retry policy. Its oversized-read check returns an error and no file content; it does not silently truncate the evidence. It also has no process sandbox, network policy, CPU limit, or backend authorization. Passing these tests proves the demonstrated path controls, not complete isolation.

## Keep the source's rules attached

The same obligation applies when `/evidence` represents a database or service view instead of a directory. The host chooses the view from trusted identity and policy; the backend must enforce which data and operations that identity permits. Renaming a query result `/evidence` cannot supply a missing permission check.

Nor does the path tell you where an item came from or whether it is current. A useful namespace identifies eligible sources with ownership, provenance—the item's origin—freshness, and jurisdiction. Its mount entries describe the view, allowed operations, and consistency guarantees. I want to know what an answer's evidence represents, not merely which folder-shaped label it passed through.

I would test that promise beyond the resolver. Populate a shared cache as Acme, then request the same evidence path as Globex. Check that the cached result does not cross the tenant boundary. Then test a stale mount: for example, a view that remains accessible after its permission has been revoked. A correct initial binding is not evidence that later access remains correct.

These are extensions of the boundary test, not capabilities the file demo implements.

## Test the controls you actually have

For tools that execute code, name the active mechanisms: process separation, filesystem restrictions, network policy, resource limits, and distinct credentials. Choose them for what the tool can do. A sandbox limits what a process can reach. It does not decide whether this user may see this record; backend authorization still has that job.

Make each claim earn its place. Try an undeclared network destination and expect denial. Force oversized output or storage exhaustion and check that the configured limit contains it. Kill a worker during an operation and verify cleanup and external-state recovery.

Capture standard output, standard error, exit status, and committed effects as structured results the host can inspect. A crash is not proof that nothing happened. Record policy denials, resource-limit terminations, leaked mounts, cleanup time, and effects left unreconciled so a failed test points to the control that failed. I care less about a convincing workspace diagram than whether another task inherits the damage.

## Guidelines

1. **Bind identity in the host first.** Test that identical evidence paths resolve to the correct data for different tenants.
2. **Declare only required mounts and operations.** Make evidence read-only; test writes and undeclared mounts for denial.
3. **Confine file operations to their opened roots.** Test traversal, sibling prefixes, escaping links, and oversized reads while preserving legitimate access.
4. **Keep backend permissions and source meaning attached to the view.** Identify provenance, freshness, and jurisdiction; test revoked access and shared-cache leakage.
5. **Name and break each execution control.** Test network denial, resource exhaustion, and worker termination; inspect cleanup and committed effects afterward.

A path makes a task's context easier to understand. I will trust the boundary when trusted identity, source permissions, and execution controls survive the attempts to cross it. Next in the [context engineering series](https://substack.com/@soypetetech): building the per-task workspace, managing its lifecycle, and keeping secrets out of the model's hands.
