package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrDenied = errors.New("denied")

type Result struct {
	Source, Status string
	Rows           []string
}
type Spec struct {
	Name     string
	Required bool
	Fetch    func() ([]string, error)
}

func fetch(name string, adapter func() ([]string, error)) Result {
	rows, err := adapter()
	switch {
	case errors.Is(err, ErrDenied):
		return Result{Source: name, Status: "denied"}
	case errors.Is(err, context.DeadlineExceeded):
		return Result{Source: name, Status: "timeout"}
	case err != nil:
		return Result{Source: name, Status: "error"}
	case len(rows) == 0:
		return Result{Source: name, Status: "empty"}
	default:
		return Result{Source: name, Status: "ok", Rows: rows}
	}
}
func assemble(specs []Spec) (string, []Result) {
	decision := "answer"
	results := []Result{}
	for _, s := range specs {
		r := fetch(s.Name, s.Fetch)
		results = append(results, r)
		// A required failure must outweigh an optional failure.
		if r.Status != "ok" && r.Status != "empty" {
			if s.Required {
				decision = "stop"
			} else if decision != "stop" {
				decision = "limited_answer"
			}
		}
	}
	return decision, results
}
func main() {
	decision, results := assemble([]Spec{{"orders", true, func() ([]string, error) { return nil, context.DeadlineExceeded }},
		{"history", false, func() ([]string, error) { return nil, nil }}})
	fmt.Println(decision, results)
}
