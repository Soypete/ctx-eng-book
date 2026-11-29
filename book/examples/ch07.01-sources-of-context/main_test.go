package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []string
		err  error
		want string
	}{
		{"empty", nil, nil, "empty"}, {"ok", []string{"order-a"}, nil, "ok"},
		{"denied", nil, fmt.Errorf("wrapped: %w", ErrDenied), "denied"},
		{"timeout", nil, context.DeadlineExceeded, "timeout"},
		{"error", []string{"partial data"}, errors.New("secret connection details"), "error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := fetch("orders", func() ([]string, error) { return tc.rows, tc.err })
			if r.Status != tc.want {
				t.Fatal(r)
			}
			if tc.err != nil && len(r.Rows) > 0 {
				t.Fatal("partial data exposed")
			}
			if strings.Contains(fmt.Sprint(r), "secret") {
				t.Fatal("internal error exposed")
			}
		})
	}
}
func TestRequiredAndOptional(t *testing.T) {
	good := func() ([]string, error) { return []string{"order-a"}, nil }
	bad := func() ([]string, error) { return nil, context.DeadlineExceeded }
	for _, tc := range []struct {
		required bool
		want     string
	}{{true, "stop"}, {false, "limited_answer"}} {
		d, _ := assemble([]Spec{{"orders", true, good}, {"history", tc.required, bad}})
		if d != tc.want {
			t.Fatal(d)
		}
	}
	d, _ := assemble([]Spec{{"orders", true, func() ([]string, error) { return nil, nil }}})
	if d != "answer" {
		t.Fatal("successful empty lookup treated as failure")
	}
	d, _ = assemble([]Spec{{"orders", true, bad}, {"history", false, bad}})
	if d != "stop" {
		t.Fatal("optional failure overrode required stop")
	}
}
