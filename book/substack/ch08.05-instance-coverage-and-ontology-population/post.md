---
title: Count the Paths, Not the Nodes
subtitle: Measure graph readiness against the source-backed paths your questions need.
module: ch08.05-instance-coverage-and-ontology-population
mood: confused
scheduled: 2027-01-06
---

The schema had a box for every concept in the school: teachers, students, assignments, tests, grades. Then someone asked, “What homework is due for this student?” The graph couldn't reliably connect the student to the work.

I hit this on an education project. The source database had those records, but no explicit classroom connecting teachers and students to a subject and a term. That relationship had to be derived from enrollment data. Without the derivation, having the student records wasn't enough.

A **knowledge graph** stores entities as nodes and relationships as edges, so a query can follow connections. Here, the missing connection was the whole point of building one. I don't want a dashboard congratulating me on student counts while the homework query comes back empty.

In the last post in my [context engineering series](https://substack.com/@soypetetech), I argued that a knowledge graph has to earn its cost against a simpler, source-backed baseline. This post assumes you ran that test and kept the graph. Now the question is whether it is filled in well enough to answer the questions you built it for.

## A schema is permission, not population

An **ontology** defines the classes of things a graph can contain, such as Student and Assignment, and the relationship types between them. An **instance** is an actual thing belonging to a class, like a particular student.

Designing that model and populating it are separate jobs. A whiteboard can show a perfect path from Student to a due date while the graph contains none of the edges it needs. The diagram proves the path is *allowed*. It says nothing about whether it *exists*.

Every required class and relationship therefore needs an authoritative source, an approved derivation rule, or an explicit declaration that it will remain unpopulated. For the classroom relationship, “we have enrollment records” doesn't finish the job. Someone still has to define and maintain the transformation that turns them into connections.

That is the control I would put in design review: show where each required connection comes from before calling the model ready.

## Coverage needs a denominator

Dividing populated entities by modeled entities mixes instances with classes. Four classes and a thousand customer instances gives you 25,000 percent coverage. Please don't put that on a dashboard.

A **competency question** is a question the graph is intended to answer. “What homework is due for this student?” gives us a concrete requirement against which to measure population.

I use four views, each with its own denominator:

| View | What counts as coverage |
|---|---|
| Class population | Required classes with usable populations, out of the classes the question needs |
| Source records | Represented eligible records, out of eligible records in the authoritative source |
| Relationships | Represented source-backed relationships, out of those derivable under the stated rule |
| Competency questions | Benchmark questions answerable with required evidence, out of the questions being tested |

State the rule version, tenant or domain, cutoff time, and eligibility rule alongside each denominator. A tenant is the customer or organization whose records belong in that scope. If the source can't establish how many records should be there, report counts, samples, or bounds. Don't manufacture a percentage.

These are proposed engineering metrics, not settled standards. I would keep them only if they help explain downstream retrieval and task success.

## Start with the path you need

For the homework question, call the classroom concept a `CourseOffering`: a particular course taught in a particular term. The required path is:

`Student → enrolled_in → CourseOffering → has_assignment → Assignment → due_at → Timestamp`

A million Student nodes cannot compensate for a missing `enrolled_in` relationship. Population monitoring should check that the path exists for eligible students, that its endpoints resolve to authoritative records, and that time conditions select the correct offering.

The [full Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.05-instance-coverage-and-ontology-population) demonstrates a narrower check with invented school data. Its `PathCoverage` function takes source enrollment records, a graph, and a scope containing a tenant and cutoff time. It first builds the denominator from the source, rather than from whichever students happened to load successfully:

```go
for _, e := range src {
	if !active(e, s) {
		continue // outside the tenant or the term: not in the denominator
	}
	if offerings[e.StudentID] == nil {
		offerings[e.StudentID] = map[string]bool{}
		order = append(order, e.StudentID)
	}
	offerings[e.StudentID][e.OfferingID] = true
}
r.Eligible = len(order)
```

Here, `src` holds enrollments, `s` is the scope, and `offerings` records each student's valid offerings. `order` keeps distinct student IDs; `r` holds the report. The `active` helper checks the tenant and the enrollment's start and end times: the cutoff must be at or after the start and before the end. Time lives on the source enrollment in this example, not on the graph edge.

Run `go run .` in that folder to see the report: scope, eligible student nodes, paths reaching a due date, and missing-hop labels per student. The sample includes a missing enrollment edge, an edge to an offering the source doesn't support, and an assignment without a due date. The tests also exclude other tenants and inactive terms and refuse a percentage when the denominator is empty.

This is a structural check, not proof that the homework answer is correct. It validates enrollment edges against the source, but doesn't reconcile assignment or due-date records, filter dates to the question's window, or prove that every assignment was retrieved. Its missing-hop label can also depend on branch order when a student has multiple offerings; it isn't a reliable deepest-gap diagnostic. Keep those limits attached to the report.

## Make the connection rebuildable

An **ingestion contract** records how source data becomes maintained graph data. For the derived enrollment relationship, I would require these entries before relying on its path coverage:

| Contract entry | What to specify for `enrolled_in` |
|---|---|
| Source and identity | Enrollment records, the approved derivation, and mappings from source student and offering IDs to graph IDs |
| Scope and validation | Eligibility and exclusion rules, tenant scope, and transformation and validation versions |
| Freshness | Refresh or event-processing policy, expected lag, and deletion behavior |
| Responsibility and recovery | Owner, authorization scope, reconciliation procedure, and rebuild procedure |

Each derived edge must retain the enrollment records and rule version that produced it. That is its **provenance**: evidence of where the relationship came from.

Suppose an enrollment is corrected to point at a different offering. Use that provenance to locate the derived connection, revise it, and reconcile the result against the corrected source. If the enrollment is deleted under policy, the derived graph data and its indexes must follow. A graph that can't be rebuilt from its sources has quietly become an ungoverned source of truth.

Copying every attribute into the graph doesn't solve this. Copies need freshness and deletion handling. Fetching volatile attributes from the source at query time avoids those copies but introduces a dependency that can fail. Record that tradeoff per relationship.

## Find the boundary that failed

Population coverage measures the graph against its declared sources and questions. **Hydration** is request-time context assembly: did this attempt include every required piece of information, or slot, for the model?

![Enrollment records pass through eligibility into graph paths, then a query result, included context, the model, and the task outcome. Population coverage and hydration label separate boundaries.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.05-instance-coverage-and-ontology-population/diagram-1.png)

*Notice where coverage disappears: population and hydration measure different boundaries.*

A fully populated graph can hydrate badly because a query times out. A query can also return every requested slot from a graph that never ingested half the eligible records. Those failures need different fixes.

I would run source reconciliation and required-path checks after population, and use a fixed **gold set**—cases with known correct answers—as a release check. Include missing due dates, inactive offerings, corrected enrollments, shared courses across terms, and records outside the tenant. For each question, compare the returned answer and supporting evidence with the expected result; a reachable timestamp alone doesn't pass.

Keep that case set versioned, record which failed metric holds a release, and compare path coverage with retrieval and task outcomes on the same cases. Test correction and deletion propagation and rebuild equivalence too. That gives the metrics a chance to earn their keep instead of becoming another green dashboard above an empty answer.

## Guidelines

1. **Require a source, approved derivation, or declared unpopulated status for every required class and relationship.** Reject designs with unexplained gaps.
2. **Publish each denominator's version, scope, cutoff, and eligibility rule.** Use counts when the expected population is unknown.
3. **Report required-path coverage beside node counts.** State which evidence and time checks the measurement actually performs.
4. **Retain source records and rule versions behind derived edges.** Verify that corrections and deletions reach the graph and its indexes.
5. **Measure population and hydration separately.** Locate the failing boundary before choosing a fix.
6. **Gate releases on versioned cases with expected answers and evidence.** Record failures and compare path coverage with downstream task success.

I care whether the paths a question needs are populated, in scope, and current. Counting nodes cannot establish that, and finding a timestamp cannot establish a correct answer. Make the missing connections visible before leaving the model to guess around them. Next in the [context engineering series](https://substack.com/@soypetetech), I'll narrow the same problem to the completeness and quality of properties on each entity.
