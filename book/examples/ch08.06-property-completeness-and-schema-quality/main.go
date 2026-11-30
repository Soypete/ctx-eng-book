// Command completeness scores one invented employee record two ways: a
// fill rate over every ontology property, and task-specific completeness.
package main

import "fmt"

// AccessReview needs to know who the person is, where they sit, who approves
// their access, and whether their employment has ended.
var AccessReview = Task{
	Name:          "access-review",
	SchemaVersion: "employee-v3",
	Requires: []Requirement{
		{Property: "employee_id"},
		{Property: "department"},
		{Property: "manager"},
		// An active employment relationship may correctly have no end date.
		{Property: "end_date", AcceptAbsent: []State{Unknown}},
	},
}

// Employee is invented data for the example.
var Employee = map[string]State{
	"employee_id":   Present,
	"department":    Present,
	"manager":       Present,
	"end_date":      Unknown,       // still employed
	"middle_name":   NotApplicable, // none recorded, none needed
	"salary":        Withheld,      // the reviewer may not see it
	"badge_photo":   Absent,
	"office_number": Stale,
}

func main() {
	fmt.Printf("fill rate: %.0f%%\n", 100*FillRate(Employee))
	for _, k := range sortedKeys(Employee) {
		fmt.Printf("  %-13s %s\n", k, Employee[k])
	}
	fmt.Println(Score(AccessReview, Employee))
}
