package main

import "fmt"

// schema declares that ex:supplies links a Vendor to a Product.
var schema = Schema{
	Domain: map[string]string{"ex:supplies": "ex:Vendor"},
	Range:  map[string]string{"ex:supplies": "ex:Product"},
}

// activeVendor is the boundary rule: one tenant, at least one supplied Product.
var activeVendor = Shape{
	TargetClass: "ex:ActiveVendor",
	Properties: []PropertyRule{
		{Path: "ex:tenantId", Min: 1, Max: 1},
		{Path: "ex:supplies", Min: 1, Class: "ex:Product"},
	},
}

// incoming is an invented ingestion proposal. ex:prodcut-17 is a typo:
// no such product exists.
var incoming = Graph{
	{"ex:vendor-42", RDFType, "ex:ActiveVendor"},
	{"ex:vendor-42", "ex:tenantId", "tenant-a"},
	{"ex:vendor-42", "ex:supplies", "ex:prodcut-17"},
	{"ex:product-17", RDFType, "ex:Product"},
	{"ex:product-17", "ex:category", "ex:electronics"},
}

func main() {
	entailed := Entail(incoming, schema)
	fmt.Println("inferred:")
	for _, t := range entailed[len(incoming):] {
		fmt.Printf("  %s %s %s\n", t.S, t.P, t.O)
	}
	fmt.Println("validate asserted graph:", Validate(incoming, activeVendor))
	fmt.Println("validate entailed graph:", Validate(entailed, activeVendor))
	fmt.Println("electronics vendors:", VendorsInCategory(entailed, "ex:electronics", 100))
}
