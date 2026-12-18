---
title: Count the Paths, Not the Nodes
module: ch08.05-instance-coverage-and-ontology-population
scheduled: 2027-01-06
mood: confused
---

The schema had a box for every concept in the school. Teachers, students, assignments, tests, grades. The graph had a node for every student. Then someone asked, "What homework is due for this student tomorrow?" and the traversal stopped after one hop.

I hit this on an education project. The source database had all of those records, but it had no classroom: nothing that tied a group of students and a teacher to a subject and a term. That relationship had to be derived from enrollment data, and the pipeline that loaded the graph never derived it. Every student existed. Almost none of them could reach their homework.

In the last post in my [context engineering series](https://substack.com/@soypetetech), I argued that a knowledge graph has to earn its cost against a simpler, source-backed baseline. This post assumes you ran that test and kept the graph. Now the question is whether the graph is actually filled in well enough to answer anything.

## Two jobs that look like one

A **knowledge graph** stores entities as nodes and the relationships between them as edges, so a system can follow connections ("this student is enrolled in this course, which has this assignment"). Its **ontology** is the model of what can exist in it: the **classes** (Student, Assignment) and the relationship types allowed between them. An **instance** is one actual thing of a class, like a particular student.

Designing the ontology and populating it are separate jobs. A whiteboard can show a perfect path from Student to due date while the graph contains none of the edges that path needs. The diagram proves the path is *allowed*. It says nothing about whether it *exists*.

So every class and relationship in the model needs one of three things: an authoritative source, an approved rule for deriving it, or an explicit note that it will stay empty. "We'll figure out classrooms later" is how you end up with a beautiful schema and an empty answer.

## Coverage needs a denominator

The obvious metric is "how complete is the graph?" One formula I have seen proposed for that is populated entities divided by modeled entities. It divides instances by classes. Four classes and a thousand customer records gives you 25,000 percent coverage, which is not a number anyone should put on a dashboard.

A **competency question** is a question the graph is built to answer, written down before you build it. "What homework is due for this student?" is one. It is the closest thing a graph has to a test case.

Coverage only means something against an expected population or a competency question. I use four views:

- **Class population coverage:** of the classes a question needs, how many have a usable population?
- **Source-record coverage:** of the eligible records in the authoritative source, how many made it into the graph?
- **Relationship coverage:** of the relationships a stated rule can derive from the source, how many exist?
- **Competency-question coverage:** of the questions the graph is supposed to answer, how many can it answer with the required evidence?

Each denominator also needs a scope: which version of the rules, which tenant or domain, which cutoff time, and which records count as eligible. If the source can't tell you how many records *should* be there, report counts, samples, or a range. Don't invent a precise percentage. These are metrics I'm proposing as engineering practice, not settled standards, and they only earn their keep if they predict whether the downstream task succeeds.

## Measure the path, not the nodes

Node counts are an operational signal, not a measure of usefulness. A million Student nodes don't answer the homework question if the graph lacks the edges that connect a student to work that is due:

`Student → enrolled_in → CourseOffering → has_assignment → Assignment → due_at → Timestamp`

So I test the path for each eligible student. Does it exist? Does each endpoint trace back to a source record? Does the enrollment point at the offering that is active right now, not last spring's? That's much closer to "ready for this task" than edge density: a dense graph can be full of duplicates, and a sparse one can answer its questions precisely.

The [companion Go example](https://github.com/Soypete/ctx-eng-book/tree/main/book/examples/ch08.05-instance-coverage-and-ontology-population) does this with invented school data. It takes the source enrollments, a populated graph, and a scope (tenant and cutoff date). Students with an active enrollment in that scope form the denominator. For each one, this loop walks the path and names the first hop that is missing. `valid` holds the offerings the source says that student is enrolled in:

```go
missing := "enrolled_in"
for _, off := range g.EnrolledIn[student] {
	if !valid[off] {
		continue // an edge to a stale or out-of-scope offering does not count
	}
	missing = "has_assignment"
	for _, a := range g.HasAssignment[off] {
		missing = "due_at"
		if _, ok := g.DueAt[a]; ok {
			return ""
		}
	}
}
return missing
```

In the sample, every eligible student has a node, and one in four can reach a due date. Two are missing the derived enrollment edge (one has an edge, but it points at an offering the source never enrolled them in), and one has an assignment without a due date. A node count would call that graph complete. The tests also check that a student from another tenant or outside the term never enters the denominator, and that with no eligible records the report returns no percentage at all.

## Population is an ingestion contract

That derived classroom edge is where graphs quietly rot. If the enrollment record behind it is corrected, the edge must change. If the record is deleted under policy, the edge and anything indexed from it must go too.

For every class and relationship a competency question needs, I write down the source or derivation rule, how source IDs map to graph IDs, what's eligible and excluded, which transformation version produced it, how often it refreshes, the expected lag, what happens on deletion, who owns it, and how to rebuild it. Derived edges keep a pointer to the source records and rule version that produced them.

A graph that can't be rebuilt from its sources has quietly become an ungoverned source of truth.

You also don't have to copy every fact into the graph. You can store IDs and relationships and fetch volatile attributes from the source at query time, or copy them in when traversal speed and a consistent snapshot justify duplicate state. Copies go stale; live lookups add a runtime dependency that can fail. Decide that per relationship, not with a slogan.

## Population is not hydration

Once the graph is populated, a second thing still has to go right. At request time, the system queries the graph and assembles the results into the model's context. **Hydration** is my word for that step: did this one attempt get every piece of information (every slot) the model needed? Population coverage is about the graph relative to its sources. Hydration is about a single request relative to what the model needed.

![Source records flow through eligibility into accepted graph paths, then a query result, included context, the model, and the task outcome, with population coverage and hydration measured at different boundaries.](https://raw.githubusercontent.com/Soypete/ctx-eng-book/main/book/substack/ch08.05-instance-coverage-and-ontology-population/diagram-1.png)

*Notice that population coverage and hydration sit on different arrows: each one points at a different subsystem.*

They fail independently. A fully populated graph can still hydrate badly when a runtime query times out. That's an assembly failure. A query can also return every slot it asked for from a graph that never ingested half the eligible records. That's a population failure. Blend them into one "coverage" number and you can't tell which subsystem to fix. Measure each boundary on its own.

## Test the gaps on purpose

Build a small **gold set**, a fixed list of cases with known correct answers, for each competency question. Include the ordinary cases and the awkward ones: a student with no active offering, an assignment with no due date, a corrected enrollment, a course that runs across terms, a record from another tenant. Then check source-to-graph reconciliation, required-path coverage, unresolved IDs, stale edges, deletion and correction propagation, and whether a full rebuild produces the same graph.

## Guidelines

1. **Give every modeled class and relationship a source, a derivation rule, or a declared "unpopulated" status.** Fail review when one has none.
2. **State the denominator's scope.** Every coverage number names its rule version, tenant, cutoff, and eligibility rule, or it reports counts instead of a percentage.
3. **Measure required paths per competency question.** Report path coverage beside node counts, never node counts alone.
4. **Count only source-backed edges.** An edge to an offering the source doesn't back is a gap, not coverage.
5. **Keep derived edges traceable and rebuildable.** Store the source records and rule version behind each one, and test that corrections and deletions propagate.
6. **Report population and hydration separately.** Alert on each at its own boundary.

A useful ontology isn't the one with the most classes, and a useful graph isn't the one with the most nodes. It's ready when the paths your questions need are populated, in scope, and current, and when a missing path shows up in a report instead of being left for the model to guess around. Next in the [series](https://substack.com/@soypetetech), I'll zoom from paths to the properties on each entity, and why "fill rate" rewards a graph for inventing values it should have left blank.
