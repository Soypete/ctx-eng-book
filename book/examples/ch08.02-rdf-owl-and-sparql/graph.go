// Package main is a toy triple graph that keeps three jobs apart:
// RDFS-style entailment (open world: adds statements, never rejects),
// SHACL-style shape validation (closed world at a boundary: rejects),
// and a bounded graph-pattern query. It is a teaching model, not an RDF
// library: no IRIs are parsed, and only rdfs:domain and rdfs:range are
// interpreted.
package main

import "sort"

// RDFType is the predicate that assigns a class to a node.
const RDFType = "rdf:type"

// Triple is one subject-predicate-object statement.
type Triple struct{ S, P, O string }

// Graph is a set of statements. Order carries no meaning.
type Graph []Triple

// Has reports whether the graph asserts the statement.
func (g Graph) Has(t Triple) bool {
	for _, x := range g {
		if x == t {
			return true
		}
	}
	return false
}

// Schema holds RDFS domain and range declarations, keyed by predicate.
type Schema struct {
	Domain map[string]string
	Range  map[string]string
}

// Entail returns the graph plus the rdf:type statements that rdfs:domain
// and rdfs:range imply. It never reports an error: under the open-world
// assumption, a missing type is something to infer, not a defect.
func Entail(g Graph, s Schema) Graph {
	out := append(Graph{}, g...)
	add := func(t Triple) {
		if !out.Has(t) {
			out = append(out, t)
		}
	}
	for _, t := range g {
		if c, ok := s.Domain[t.P]; ok {
			add(Triple{t.S, RDFType, c})
		}
		if c, ok := s.Range[t.P]; ok {
			add(Triple{t.O, RDFType, c})
		}
	}
	return out
}

// PropertyRule is one SHACL-like property constraint. Max 0 means unbounded.
// Class, if set, requires every value to be typed with that class.
type PropertyRule struct {
	Path     string
	Min, Max int
	Class    string
}

// Shape targets every node typed with TargetClass.
type Shape struct {
	TargetClass string
	Properties  []PropertyRule
}

// Violation is one row of a validation report.
type Violation struct{ Focus, Path, Message string }

// Validate checks the graph exactly as given. Which graph you pass, asserted
// or entailed, is part of what "valid" means.
func Validate(g Graph, sh Shape) []Violation {
	var report []Violation
	for _, focus := range subjects(g, RDFType, sh.TargetClass) {
		for _, r := range sh.Properties {
			vals := objects(g, focus, r.Path)
			if len(vals) < r.Min {
				report = append(report, Violation{focus, r.Path, "too few values"})
			}
			if r.Max > 0 && len(vals) > r.Max {
				report = append(report, Violation{focus, r.Path, "too many values"})
			}
			for _, v := range vals {
				if r.Class != "" && !g.Has(Triple{v, RDFType, r.Class}) {
					report = append(report, Violation{focus, r.Path, v + " is not a " + r.Class})
				}
			}
		}
	}
	return report
}

// Row is one binding of ?vendor and ?product.
type Row struct{ Vendor, Product string }

// VendorsInCategory matches the pattern
//
//	?vendor rdf:type ex:Vendor ; ex:supplies ?product .
//	?product ex:category <category> .
//
// ordered by vendor then product, and capped at limit rows.
func VendorsInCategory(g Graph, category string, limit int) []Row {
	var rows []Row
	for _, v := range subjects(g, RDFType, "ex:Vendor") {
		for _, p := range objects(g, v, "ex:supplies") {
			if g.Has(Triple{p, "ex:category", category}) {
				rows = append(rows, Row{v, p})
			}
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Vendor != rows[j].Vendor {
			return rows[i].Vendor < rows[j].Vendor
		}
		return rows[i].Product < rows[j].Product
	})
	if len(rows) > limit {
		rows = rows[:limit]
	}
	return rows
}

func subjects(g Graph, p, o string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range g {
		if t.P == p && t.O == o && !seen[t.S] {
			seen[t.S] = true
			out = append(out, t.S)
		}
	}
	sort.Strings(out)
	return out
}

func objects(g Graph, s, p string) []string {
	var out []string
	for _, t := range g {
		if t.S == s && t.P == p {
			out = append(out, t.O)
		}
	}
	return out
}
