// Command guardrails walks a model-proposed expense payment through named
// boundaries. Each check states what it protects and what happens on failure.
// All data is invented; nothing calls a model or moves money.
package main

import "fmt"

// Outcome is the explicit result of one check. "Allow" is only one of them.
type Outcome string

const (
	Allow   Outcome = "allow"
	Reject  Outcome = "reject"
	Clarify Outcome = "clarify"
	Review  Outcome = "review"
)

// Decision records which boundary decided, and why, for the audit log.
type Decision struct {
	Boundary string
	Outcome  Outcome
	Reason   string
}

// Proposal is what the model is allowed to produce: fields, not effects.
type Proposal struct {
	ReportID string
	Category string
	Cents    int
}

// Report is the host's record of an expense report.
type Report struct {
	ID       string
	Employee string
	Approved bool // a required approval exists
}

// Policy is versioned so a decision can name the rules it used.
type Policy struct {
	Version       string
	LimitCents    map[string]int // allowed categories and their limits
	ApprovalCents int            // at or above this, approval is required
}

// Host owns every transition. The model only proposes.
type Host struct {
	Policy        Policy
	CurrentPolicy func() string                       // version in force right now
	Reports       map[string]Report                   // resolved entities
	MayPay        func(principal, report string) bool // authorization decision
	Pay           func(key string, cents int) error
	Ledger        map[string]int // committed payments by idempotency key
	Audit         []Decision
}

func (h *Host) decide(boundary string, o Outcome, reason string) Decision {
	d := Decision{boundary, o, reason}
	h.Audit = append(h.Audit, d)
	return d
}

// Propose runs the output-boundary checks on a model proposal. It never pays.
func (h *Host) Propose(principal string, p Proposal) Decision {
	limit, known := h.Policy.LimitCents[p.Category]
	if p.ReportID == "" || p.Cents <= 0 || !known {
		return h.decide("output", Reject, "schema: report, positive amount, known category")
	}
	r, ok := h.Reports[p.ReportID]
	if !ok {
		return h.decide("output", Clarify, "unknown report "+p.ReportID)
	}
	if !h.MayPay(principal, r.ID) {
		return h.decide("output", Reject, "principal may not pay this report")
	}
	if h.CurrentPolicy() != h.Policy.Version {
		return h.decide("output", Reject, "stale policy "+h.Policy.Version)
	}
	if p.Cents > limit {
		return h.decide("output", Reject, "amount exceeds "+p.Category+" limit")
	}
	if p.Cents >= h.Policy.ApprovalCents && !r.Approved {
		return h.decide("output", Review, "approval required")
	}
	return h.decide("output", Allow, "proposal valid under "+h.Policy.Version)
}

// Commit is the execution boundary. An earlier Allow is evidence, not authority:
// permission and policy are checked again against current state before the effect.
func (h *Host) Commit(principal string, p Proposal, key string) Decision {
	if !h.MayPay(principal, p.ReportID) || h.CurrentPolicy() != h.Policy.Version {
		return h.decide("execution", Reject, "re-authorization failed at commit")
	}
	if _, done := h.Ledger[key]; !done {
		if err := h.Pay(key, p.Cents); err != nil {
			return h.decide("execution", Review, "payment outcome unknown: "+err.Error())
		}
	}
	// Postcondition: the committed state must match what was approved.
	if h.Ledger[key] != p.Cents {
		return h.decide("postcondition", Review, "ledger does not match proposal")
	}
	return h.decide("postcondition", Allow, "paid "+key)
}

// Run is the whole host loop for one proposal: validate, then commit only on Allow.
func (h *Host) Run(principal string, p Proposal, key string) Decision {
	if d := h.Propose(principal, p); d.Outcome != Allow {
		return d
	}
	return h.Commit(principal, p, key)
}

func newDemoHost() *Host {
	h := &Host{
		Policy: Policy{
			Version:       "travel-2027-01",
			LimitCents:    map[string]int{"travel": 200000, "meals": 15000},
			ApprovalCents: 50000,
		},
		Reports: map[string]Report{
			"R-100": {ID: "R-100", Employee: "emp-7", Approved: false},
			"R-200": {ID: "R-200", Employee: "emp-7", Approved: true},
		},
		Ledger: map[string]int{},
	}
	h.CurrentPolicy = func() string { return h.Policy.Version }
	h.MayPay = func(principal, report string) bool { return principal == "manager-3" }
	h.Pay = func(key string, cents int) error { h.Ledger[key] = cents; return nil }
	return h
}

func main() {
	h := newDemoHost()
	cases := []Proposal{
		{ReportID: "R-100", Category: "meals", Cents: 4200},
		{ReportID: "R-100", Category: "travel", Cents: 90000},
		{ReportID: "R-999", Category: "meals", Cents: 4200},
		{ReportID: "R-200", Category: "spa", Cents: 4200},
	}
	for i, p := range cases {
		d := h.Run("manager-3", p, fmt.Sprintf("pay-%d", i))
		fmt.Printf("%-6s %-5s %-8s %s\n", p.ReportID, p.Category, d.Outcome, d.Reason)
	}
	fmt.Println("payments committed:", len(h.Ledger))
}
