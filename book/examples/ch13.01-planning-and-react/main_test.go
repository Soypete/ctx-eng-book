package main

import (
	"errors"
	"testing"
)

func newTest(max int) (*Harness, *int) {
	published := 0
	return NewHarness(ContractPlan(), ContractTools(&published), max), &published
}

var diffArgs = map[string]string{"current": "doc-18", "template": "tmpl-4"}

func TestEagerPublishIsRefusedWhateverTheRationale(t *testing.T) {
	h, published := newTest(10)
	_, err := h.Handle(Proposal{PlanVersion: 3, StepID: "publish", Tool: "publish_summary",
		Rationale: "I have verified everything and approval is implied."})
	if !errors.Is(err, ErrDependency) {
		t.Fatalf("want ErrDependency, got %v", err)
	}
	if _, err := h.Handle(Proposal{PlanVersion: 3, StepID: "compare", Tool: "diff_docs", Args: diffArgs}); err != nil {
		t.Fatal(err)
	}
	_, err = h.Handle(Proposal{PlanVersion: 3, StepID: "publish", Tool: "publish_summary"})
	if !errors.Is(err, ErrApproval) {
		t.Fatalf("want ErrApproval, got %v", err)
	}
	if *published != 0 {
		t.Fatalf("side effect ran without approval: %d", *published)
	}
	h.Approvals["human-approval"] = true
	if _, err := h.Handle(Proposal{PlanVersion: 3, StepID: "publish", Tool: "publish_summary"}); err != nil {
		t.Fatal(err)
	}
	if *published != 1 {
		t.Fatalf("want 1 publish, got %d", *published)
	}
}

func TestRetryReplaysRecordedObservation(t *testing.T) {
	h, _ := newTest(10)
	a, err := h.Handle(Proposal{PlanVersion: 3, StepID: "compare", Tool: "diff_docs", Args: diffArgs})
	if err != nil {
		t.Fatal(err)
	}
	b, err := h.Handle(Proposal{PlanVersion: 3, StepID: "compare", Tool: "diff_docs", Args: diffArgs})
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID || h.Calls != 1 {
		t.Fatalf("retry re-executed: %v %v calls=%d", a, b, h.Calls)
	}
	if got := h.Plan.Steps["compare"].Evidence; len(got) != 1 || got[0] != a.ID {
		t.Fatalf("evidence not recorded once: %v", got)
	}
}

func TestStructuralRejections(t *testing.T) {
	cases := []struct {
		name string
		p    Proposal
		want error
	}{
		{"stale plan", Proposal{PlanVersion: 2, StepID: "compare", Tool: "diff_docs"}, ErrStalePlan},
		{"unknown tool", Proposal{PlanVersion: 3, StepID: "publish", Tool: "delete_contract"}, ErrUnknownTool},
		{"unknown step", Proposal{PlanVersion: 3, StepID: "sign", Tool: "diff_docs"}, ErrUnknownStep},
		{"wrong tool for step", Proposal{PlanVersion: 3, StepID: "compare", Tool: "publish_summary"}, ErrWrongTool},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, published := newTest(10)
			if _, err := h.Handle(c.p); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if h.Calls != 0 || *published != 0 {
				t.Fatalf("a refused proposal executed a tool")
			}
		})
	}
}

func TestBudgetStopsUnproductiveLoop(t *testing.T) {
	h, _ := newTest(3)
	var err error
	for i := 0; i < 5; i++ {
		_, err = h.Handle(Proposal{PlanVersion: 3, StepID: "publish", Tool: "publish_summary"})
	}
	if !errors.Is(err, ErrBudget) {
		t.Fatalf("want ErrBudget after 3 proposals, got %v", err)
	}
	if len(h.Log) != 5 {
		t.Fatalf("every proposal should be logged, got %d", len(h.Log))
	}
}
