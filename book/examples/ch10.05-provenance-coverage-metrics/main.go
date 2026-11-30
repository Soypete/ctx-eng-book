package main

import "fmt"

// Sample invented context items for one assembled answer.
func sampleItems() []Item {
	return []Item{
		{ID: "acct-42", Type: "record", Role: "evidence", Fields: map[string]string{
			"source": "billing", "record_key": "acct-42", "snapshot": "2026-11-01", "effective_time": "2026-11-01T00:00Z"}},
		{ID: "refund-policy#s3", Type: "passage", Role: "evidence", Fields: map[string]string{
			"document": "refund-policy", "revision": "r7", "locator": "s3", "published_at": "2026-09-15"}},
		{ID: "faq#intro", Type: "passage", Role: "background", Fields: map[string]string{
			"document": "faq", "revision": "r2", "locator": "intro"}},
		{ID: "acct-42->plan->region", Type: "graph_path", Role: "evidence", Fields: map[string]string{
			"node_ids": "acct-42,plan-pro,us-west", "path": "has_plan/served_in", "dataset_version": "kg-118"}},
		{ID: "acct-42->owner", Type: "graph_path", Role: "evidence", Fields: map[string]string{
			"node_ids": "acct-42,user-9", "path": "owned_by", "dataset_version": "kg-118"}},
		{ID: "summary-acct-42", Type: "derived", Role: "action", Fields: map[string]string{
			"parent_ids": "acct-42,refund-policy#s3", "transform_version": "sum-v3", "lifecycle": "delete-with-parent"}},
	}
}

func main() {
	items := sampleItems()
	cited := 0
	for _, it := range items {
		if HasCitation(it) {
			cited++
		}
	}
	fmt.Printf("naive \"has a citation\": %d/%d\n", cited, len(items))

	r := Measure(items)
	fmt.Printf("item provenance coverage: %s\n", r.Items)
	for _, t := range SortedKeys(r.ByType) {
		fmt.Printf("  %-11s %s\n", t, r.ByType[t])
	}
	fmt.Println("field coverage below 100%:")
	for _, k := range SortedKeys(r.Fields) {
		if f := r.Fields[k]; f.Num < f.Den {
			fmt.Printf("  %-30s %s\n", k, f)
		}
	}
	fmt.Println("assembly outcomes:")
	for _, it := range items {
		fmt.Printf("  %-22s %-17s missing=%v\n", it.ID, Gate(it), Missing(it))
	}
}
