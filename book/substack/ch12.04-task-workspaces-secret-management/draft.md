---
title: Handles, Not Secrets
module: ch12.04-task-workspaces-secret-management
scheduled: 2027-03-05
mood: professor
---

An agent is asked why last night's ticket sync failed. It has a shell in its working directory, so it does what any of us would do first: it runs `env` to check the configuration. The ticket API token is now in the model's context. It is also in the transcript, the trace, the debug log, and whatever crash report that run produces next.

Then the task finishes, the cleanup job deletes the directory, and everyone feels tidy. The token is still valid. Deleting a folder did not take back any authority.

This is part of my [context engineering series](https://substack.com/@soypetetech), where context means everything we put in front of a model so it can do one job. This stretch of the series borrows old UNIX ideas (files, mounts, processes) and checks where they actually hold for AI systems. The last post argued that a neat directory layout is a naming scheme, not a security boundary: real isolation comes from processes, sandboxes, network policy, and authorization at the backend. This post takes that layout and asks what goes inside it, and, more importantly, what never should.

## What a task workspace is

An **agent** here is a model that proposes tool calls, such as "list open tickets," in a loop. The **host** is the ordinary application code around it that decides which calls actually run. A **task workspace** is the directory and state the host builds for one execution of one task: the inputs, the evidence it retrieved, the tools it may call, the outputs it is drafting, and some scratch space.

I like a layout where each folder says what lifecycle its contents have:

```text
/workspace/
  task/       validated inputs and plan version
  evidence/   authorized context, with where it came from
  tools/      tool descriptions and handles
  output/     proposed and committed artifacts
  scratch/    quota-limited temporary state
  audit/      event references
```

Notice what is missing. There is no `/secrets`. Everything in this tree should be safe for the model to read, because sooner or later it will.

A workspace is a bounded view of context for one run. It is not model memory, and it is not a substitute for authorization at the database or API underneath. It should be disposable, and you should be able to rebuild it from durable workflow state if the run crashes.

## Ownership is part of the contract

The host creates the workspace from an authenticated task, not from whatever the model asks for. That means an unpredictable execution ID (so one task cannot guess its way into another's directory), an explicit owner, quotas, a **mount manifest** (the list of data sources attached to the workspace as read-only or scoped views), and the **policy version**: which revision of the access rules this run was checked against.

Concurrent workers need ownership rules too, so two retries of the same task do not write over each other. And a recycled workspace, a shared temp directory, or a stale mount can mix two tasks' data even when their prompts are completely separate. Separate prompts are not separate state.

## Give executors handles, not secrets

Here is the core move. The **executor** is the process that actually performs a tool call. The model never needs the credential; it needs a way to say "call the ticket API." So the workspace gets a **handle**: an opaque reference, like `h_5e11cc...`, that names a credential **lease**, a grant to use one secret for one task until it is revoked, without containing the secret. A **broker** is the small trusted service that holds the real secret, checks the handle, and attaches the credential at the outbound call.

Environment variables and credential files are how most of us pass secrets to processes, and they are exactly what leaked in the opening story. They spread through child processes, crash dumps, logs, diagnostics, and plain accidental reads. Prefer a trusted proxy, a sidecar, a broker handle, or your platform's built-in workload identity, anything that attaches the credential at the network edge instead of handing it to the process.

Sometimes a tool really does require a credential file or environment variable. Then give it only to the smallest executor process that needs it, never to the model-facing workspace. Restrict inheritance, lifetime, file permissions, and diagnostics. And rotate or revoke it on its own schedule, independent of when the workspace gets deleted.

![The model reads and proposes inside the workspace; the broker attaches the credential only on the outbound call, and cleanup revokes handles before deleting the workspace.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch12.04-task-workspaces-secret-management/diagram-1.png)

*Notice that the secret store connects only to the broker. Nothing with a secret in it ever points at the workspace.*

## The code

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch12.04-task-workspaces-secret-management) builds that workspace, writes a tool description that contains only a handle, and routes calls through an in-process broker. The broker's `Invoke` is where the secret finally appears, and the order of the checks is the point. Here `b` is the broker, `h` the handle, `task` the calling task's ID, and `l` the lease (locking trimmed):

```go
l, ok := b.leases[h]
if !ok {
	return "", ErrUnknownHandle
}
if l.revoked { // revocation does not wait for file deletion
	return "", ErrRevoked
}
if l.task != task { // a handle copied into another workspace is inert
	return "", ErrWrongTask
}
cred := b.secrets[l.secret]
return b.upstream(cred, tool, args) // secret attached at the outbound edge
```

The tests walk every file in the workspace and every audit event and fail if the token value shows up anywhere. They check that a handle copied into another task is rejected, that cleanup revokes every handle before it removes the tree, and that a call after cleanup is denied. Two more cover the cleanup traps: a symlink in `scratch/` pointing outside the workspace must not take the outside file with it, and a workspace root that has drifted outside its base directory must be refused, not deleted.

The example is small on purpose. The broker runs in the same process, so it shows the contract, not the containment; in production it is a separate proxy or identity service so a compromised executor cannot read its memory. There is no real secret manager, sandbox, or model.

## Lifecycle is where leaks hide

Deleting a directory is not cleanup if checkpoints, logs, caches, snapshots, or credential leases still hold the task's data or authority. So write the lifecycle down: create, attach scoped views and handles, run bounded work, checkpoint durable state, promote declared outputs, expire scratch, revoke handles, and record the cleanup.

**Promotion** means copying an output out of the workspace into somewhere durable. Promote only the outputs the task declared, and only regular files. A `debug-dump.txt` the model wrote to `output/` should expire with everything else.

Cleanup code is dangerous code. It must not follow symbolic links or delete paths outside the validated workspace root. An `rm -rf` driven by a path the task could influence is a bad day waiting to happen.

Then make recovery observable. Record workspace creation, mount versions, policy decisions, tool handles, resource use, outputs, cleanup, and checkpoints, without copying secrets or personal data you don't need. Test crash recovery, duplicate workers, orphan cleanup, stale credentials, malicious archives, symlink escape, disk exhaustion, and output promotion after a policy is revoked mid-task. Measure workspace leaks, cleanup failures, cross-task contamination, secret-scan hits, and the difference between what a task proposed and what was actually committed.

One honest limit: UNIX read, write, and execute bits don't map cleanly onto "may retrieve," "may call this tool," or "may remember." File permissions can enforce local file operations. Database, API, and graph restrictions still live at those systems' own boundaries.

## Guidelines

1. **Never mount a model-readable secrets directory.** Scan the workspace and its audit log for secret values in your tests, and fail on any hit.
2. **Pass handles, not credentials.** Bind each handle to one task and test that a copied handle is rejected.
3. **Revoke on cleanup, separately from deletion.** Test that a tool call after cleanup is denied even if the files are still on disk.
4. **Create workspaces from authenticated task state.** Use an unpredictable ID, an explicit owner, quotas, and a recorded policy version.
5. **Promote only declared outputs.** Everything else in the workspace expires.
6. **Make cleanup refuse to follow symlinks or leave the workspace root.** Keep a test with a symlink pointing outside.

The UNIX lesson is not that everything should literally be a file. It is that naming, isolation, and lifecycle should be explicit, and that you use the file analogy where its enforcement is real and stop where it isn't. Next in the [series](https://substack.com/@soypetetech), I'll take the run itself and treat it the same way: most agents are workflows wearing a trench coat, and a plan the model writes is a proposal your code still gets to check.
