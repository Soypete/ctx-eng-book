// Command planning-and-react shows a ReAct-style loop where the model only
// proposes. A small harness validates each proposal against a versioned plan,
// an allowlist, approvals, and a step budget before any tool runs, and records
// a typed observation after it does.
package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Status is a plan step's lifecycle state.
type Status string

const (
	Complete Status = "complete"
	Ready    Status = "ready"
	Blocked  Status = "blocked"
)

// Step is one unit of intended work in the plan.
type Step struct {
	ID        string
	Tool      string // the only tool allowed to perform this step
	Status    Status
	DependsOn []string // step IDs that must be complete first
	Requires  []string // approvals that must be granted first
	Evidence  []string // observation IDs recorded for this step
}

// Plan is versioned workflow state, stored outside the model context.
type Plan struct {
	Version int
	Goal    string
	Steps   map[string]*Step
}

// Proposal is what the model is allowed to produce: a typed request, not an action.
type Proposal struct {
	PlanVersion int
	StepID      string
	Tool        string
	Args        map[string]string
	Rationale   string // logged, never used for authorization
}

// Observation is the typed record of an executed tool call.
type Observation struct {
	ID     string
	StepID string
	Tool   string
	Key    string // idempotency key
	Result string
}

// Tool is a trusted executor the harness may call.
type Tool func(args map[string]string) (string, error)

var (
	ErrBudget      = errors.New("step budget exhausted")
	ErrStalePlan   = errors.New("proposal targets a stale plan version")
	ErrUnknownTool = errors.New("tool not in allowlist")
	ErrUnknownStep = errors.New("step not in plan")
	ErrWrongTool   = errors.New("tool does not perform this step")
	ErrDependency  = errors.New("dependency not complete")
	ErrApproval    = errors.New("required approval missing")
)

// Harness owns the plan, the tools, approvals, and the loop budget.
type Harness struct {
	Plan      *Plan
	Tools     map[string]Tool
	Approvals map[string]bool
	MaxSteps  int

	steps    int
	executed map[string]Observation // by idempotency key
	Calls    int                    // real tool executions
	Log      []string               // every decision, accepted or refused
}

// NewHarness builds a harness with an empty execution record.
func NewHarness(p *Plan, tools map[string]Tool, maxSteps int) *Harness {
	return &Harness{Plan: p, Tools: tools, Approvals: map[string]bool{}, MaxSteps: maxSteps, executed: map[string]Observation{}}
}

// Key derives an idempotency key from the plan version, step, tool, and exact arguments.
func Key(p Proposal) string {
	ks := make([]string, 0, len(p.Args))
	for k := range p.Args {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	var b strings.Builder
	fmt.Fprintf(&b, "v%d/%s/%s", p.PlanVersion, p.StepID, p.Tool)
	for _, k := range ks {
		fmt.Fprintf(&b, "/%s=%s", k, p.Args[k])
	}
	return b.String()
}

// Handle validates one model proposal and, only if every check passes, executes it.
func (h *Harness) Handle(p Proposal) (Observation, error) {
	obs, replay, err := h.handle(p)
	switch {
	case err != nil:
		h.Log = append(h.Log, fmt.Sprintf("refused %s/%s: %v", p.StepID, p.Tool, err))
	case replay:
		h.Log = append(h.Log, fmt.Sprintf("replayed %s for %s (no new execution)", obs.ID, obs.StepID))
	default:
		h.Log = append(h.Log, fmt.Sprintf("recorded %s for %s", obs.ID, obs.StepID))
	}
	return obs, err
}

func (h *Harness) handle(p Proposal) (Observation, bool, error) {
	if h.steps >= h.MaxSteps { // bound the loop before anything else
		return Observation{}, false, ErrBudget
	}
	h.steps++
	if p.PlanVersion != h.Plan.Version {
		return Observation{}, false, ErrStalePlan
	}
	tool, ok := h.Tools[p.Tool]
	if !ok {
		return Observation{}, false, ErrUnknownTool
	}
	step, ok := h.Plan.Steps[p.StepID]
	if !ok {
		return Observation{}, false, ErrUnknownStep
	}
	if step.Tool != p.Tool {
		return Observation{}, false, ErrWrongTool
	}
	key := Key(p)
	if prev, done := h.executed[key]; done { // a retry returns the recorded effect
		return prev, true, nil
	}
	for _, d := range step.DependsOn {
		if dep := h.Plan.Steps[d]; dep == nil || dep.Status != Complete {
			return Observation{}, false, fmt.Errorf("%w: %s", ErrDependency, d)
		}
	}
	for _, r := range step.Requires {
		if !h.Approvals[r] {
			return Observation{}, false, fmt.Errorf("%w: %s", ErrApproval, r)
		}
	}
	result, err := tool(p.Args)
	if err != nil {
		return Observation{}, false, fmt.Errorf("tool %s: %w", p.Tool, err)
	}
	h.Calls++
	obs := Observation{ID: fmt.Sprintf("obs-%d", h.Calls), StepID: step.ID, Tool: p.Tool, Key: key, Result: result}
	h.executed[key] = obs
	step.Status = Complete
	step.Evidence = append(step.Evidence, obs.ID)
	return obs, false, nil
}

// ContractPlan is the plan from the post: retrieval is done, comparison is
// ready, and publishing waits on both the comparison and a human.
func ContractPlan() *Plan {
	return &Plan{
		Version: 3,
		Goal:    "compare the current contract with the approved template",
		Steps: map[string]*Step{
			"retrieve": {ID: "retrieve", Tool: "fetch_doc", Status: Complete, Evidence: []string{"doc-18"}},
			"compare":  {ID: "compare", Tool: "diff_docs", Status: Ready, DependsOn: []string{"retrieve"}},
			"publish": {ID: "publish", Tool: "publish_summary", Status: Blocked,
				DependsOn: []string{"compare"}, Requires: []string{"human-approval"}},
		},
	}
}

// ContractTools are fake trusted executors; publishing is the side effect we guard.
func ContractTools(published *int) map[string]Tool {
	return map[string]Tool{
		"fetch_doc": func(a map[string]string) (string, error) { return "doc " + a["id"], nil },
		"diff_docs": func(a map[string]string) (string, error) { return "3 clauses differ from template", nil },
		"publish_summary": func(a map[string]string) (string, error) {
			*published++
			return "published to " + a["channel"], nil
		},
	}
}

func main() {
	published := 0
	h := NewHarness(ContractPlan(), ContractTools(&published), 8)
	args := map[string]string{"current": "doc-18", "template": "tmpl-4"}

	// A scripted "model": the proposals an eager agent might make, in order.
	proposals := []Proposal{
		{PlanVersion: 3, StepID: "publish", Tool: "publish_summary", Args: map[string]string{"channel": "legal"},
			Rationale: "The comparison is clearly fine, publishing now."},
		{PlanVersion: 3, StepID: "compare", Tool: "diff_docs", Args: args},
		{PlanVersion: 3, StepID: "compare", Tool: "diff_docs", Args: args}, // retry after a timeout
		{PlanVersion: 3, StepID: "publish", Tool: "publish_summary", Args: map[string]string{"channel": "legal"}},
		{PlanVersion: 2, StepID: "compare", Tool: "diff_docs", Args: args},
		{PlanVersion: 3, StepID: "publish", Tool: "delete_contract"},
	}
	for _, p := range proposals {
		h.Handle(p)
	}
	h.Approvals["human-approval"] = true
	h.Handle(Proposal{PlanVersion: 3, StepID: "publish", Tool: "publish_summary", Args: map[string]string{"channel": "legal"}})

	for _, line := range h.Log {
		fmt.Println(line)
	}
	fmt.Printf("tool executions=%d published=%d\n", h.Calls, published)
}
