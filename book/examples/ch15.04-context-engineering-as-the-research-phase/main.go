// Command researchgate shows a reversible decision gate: a model intervention
// is credible only after a verified evaluator and controlled ablations at each
// system boundary leave the failure in place. All data is invented.
package main

import (
	"fmt"
	"strings"
)

// Boundary is a part of the system a failure can be assigned to.
type Boundary string

const (
	Lexicon       Boundary = "lexicon"       // which sources are eligible, fresh, authoritative
	Semantics     Boundary = "semantics"     // schemas, identifiers, relationships, definitions
	Pragmatics    Boundary = "pragmatics"    // purpose, authorization, output and tool contracts
	Orchestration Boundary = "orchestration" // state, workflow, context assembly
)

// Required lists the boundaries that must be tested before blaming the model.
var Required = []Boundary{Lexicon, Semantics, Pragmatics, Orchestration}

// Experiment is one entry in the evidence packet: one controlled change,
// what it was expected to move, and what it actually moved on held-out cases.
type Experiment struct {
	Boundary    Boundary
	Changed     string
	Expected    string
	BaselineErr float64 // failure rate on the held-out slice before the change
	AfterErr    float64 // failure rate after the change, everything else fixed
	Uncertain   string
}

// Moved reports whether the change reduced failures by more than tol.
func (e Experiment) Moved(tol float64) bool { return e.BaselineErr-e.AfterErr > tol }

// Decide turns an evidence packet into the next step.
func Decide(evaluatorVerified bool, packet []Experiment, tol float64) string {
	if !evaluatorVerified {
		return "verify the evaluator against human or authoritative judgments first"
	}
	tested := map[Boundary]bool{}
	for _, e := range packet {
		tested[e.Boundary] = true
		// If the failure moves when an input changes, the cause is in the system.
		if e.Moved(tol) {
			return "keep debugging the " + string(e.Boundary) + " boundary"
		}
	}
	var missing []string
	for _, b := range Required {
		if !tested[b] {
			missing = append(missing, string(b))
		}
	}
	if len(missing) > 0 {
		return "test first: " + strings.Join(missing, ", ")
	}
	return "stable capability gap: a model intervention is credible"
}

// Kind is what a candidate training target would teach the model.
type Kind string

const (
	Price          Kind = "price"
	Permission     Kind = "permission"
	CustomerRecord Kind = "customer record"
	PolicyVersion  Kind = "policy version"
	StableBehavior Kind = "stable behavior"
)

// Placement says where a kind of knowledge belongs. Changing, governed facts
// need freshness, provenance, and deletion, which weights cannot give them.
func Placement(k Kind) string {
	if k == StableBehavior {
		return "training candidate"
	}
	return "governed state"
}

func main() {
	packet := []Experiment{
		{Lexicon, "pin refund policy v7 as the only eligible source", "stale-policy answers drop", 0.18, 0.17, "policy v8 not yet published"},
		{Semantics, "add explicit refund_window_days field", "window misreads drop", 0.18, 0.18, "none"},
	}
	fmt.Println("after two experiments:", Decide(true, packet, 0.02))

	packet = append(packet,
		Experiment{Pragmatics, "typed refund tool with authorization check", "unauthorized offers drop", 0.18, 0.17, "none"},
		Experiment{Orchestration, "assemble context from a fixed manifest", "assembly variance drops", 0.18, 0.18, "none"},
	)
	fmt.Println("after all boundaries:  ", Decide(true, packet, 0.02))

	for _, k := range []Kind{Price, PolicyVersion, StableBehavior} {
		fmt.Printf("%-15s -> %s\n", k, Placement(k))
	}
}
