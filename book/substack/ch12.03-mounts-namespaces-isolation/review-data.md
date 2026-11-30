# Data engineer review — A Path Is Not a Boundary

**Would I finish it?** yes. The Acme/Globex leak in the first paragraph is the bug I'm scared of in any shared warehouse, and the demo table proves it in eight lines.
**Would I share it?** yes. I'd send it to the platform and governance folks who think a per-tenant S3 prefix or schema name counts as isolation.

## What lands
- "A string prefix such as `/tenant/acme` is not a security boundary." This is the same lesson as `s3://bucket/tenant=acme/` plus a bucket policy that matches on prefix. The sibling-prefix bullet (`acme-labs`) is exactly the bug I've seen in IAM conditions written with `StringLike`.
- "Keep backend authorization ... even inside a sandbox. A sandbox limits what a process can reach. It doesn't know whether this user may see this record." I'd quote this one. Row-level security doesn't go away because there's a container around the job.
- The test where two tenants ask for the same `/evidence/policy.txt` and get different files. That's a contract test I could actually write.

## Where I got lost or rolled my eyes
- "Each top-level entry is a **mount**: a name that points at some backing store." Every example is a local file. My evidence lives in Postgres, a warehouse table, or an object store, not under `os.Root`. The post says "the backend each have to enforce the part," but never shows what a mount looks like when the backend is a query and not a directory. So I can't tell whether the resolver pattern carries over to me or is only about the filesystem.
- "stale mounts, a shared cache leaking between tenants." These are the two failure modes I own, and they're one item each in a long list. A cache keyed by path and not by (tenant, path) is the most likely real leak in a retrieval system, and it's the one the host-binding rule doesn't catch by itself.
- "side effects nobody reconciled." Reconciled against what? I'd want one sentence on where those effects get logged and who reads that log.

## Missing for me
- One example of a non-file mount, say `/evidence` backed by a SQL view or a vector index filtered by tenant, so I can see where the tenant predicate gets applied and who applies it.
- Provenance. If the host binds the tenant, does each returned item carry that tenant and mount ID so the answer's citations can be audited later? That's my lineage question and the post never touches it.
- Freshness: what does "stale mount" mean? Is it a mount table that outlived a permission revocation?

## Top 3 edits (ranked)
1. Add a short paragraph, or one row in the demo, showing a mount backed by a database or index, with the tenant applied as a query predicate or RLS policy from the host and not from the model.
2. Expand "a shared cache leaking between tenants" into its own sentence or two: key caches and embeddings by the host-bound tenant, and test it the same way as the two-tenant path test.
3. Define "stale mount" in a single clause (for example, a mount table that still grants access after a permission was revoked) and tie it to Guideline 1.

## Miriah's notes

<!-- Add your notes for the rewrite here. Astra reads this section. -->
