// Command finetunegate shows two decisions that sit around a fine-tuning or
// LoRA run: how to split training data so evaluation cannot leak, and when an
// adapted system has earned a canary instead of a promotion on vibes.
//
// It trains nothing and calls no model. The scores are invented fixtures.
package main

import (
	"fmt"
	"hash/fnv"
	"sort"
)

// Example is one training or evaluation record. Group is the unit that can
// leak: the customer, document family, template, or time period it came from.
type Example struct {
	ID    string
	Group string
}

// Split names the three partitions a training run needs.
type Split struct {
	Train, Dev, Test []Example
}

func bucket(key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))
	return h.Sum32() % 10
}

func assign(s *Split, e Example, b uint32) {
	switch {
	case b < 7:
		s.Train = append(s.Train, e)
	case b < 8:
		s.Dev = append(s.Dev, e)
	default:
		s.Test = append(s.Test, e)
	}
}

// SplitByRow buckets each record on its own ID. It looks random and fair, and
// it lets one customer's records land in both train and test.
func SplitByRow(examples []Example) Split {
	var s Split
	for _, e := range examples {
		assign(&s, e, bucket(e.ID))
	}
	return s
}

// SplitByGroup buckets on the leakage unit, so every record from one group
// lands in the same partition.
func SplitByGroup(examples []Example) Split {
	var s Split
	for _, e := range examples {
		assign(&s, e, bucket(e.Group))
	}
	return s
}

// LeakedGroups returns groups that appear in both training and test data.
func LeakedGroups(s Split) []string {
	inTrain := map[string]bool{}
	for _, e := range s.Train {
		inTrain[e.Group] = true
	}
	seen := map[string]bool{}
	var leaked []string
	for _, e := range s.Test {
		if inTrain[e.Group] && !seen[e.Group] {
			seen[e.Group] = true
			leaked = append(leaked, e.Group)
		}
	}
	sort.Strings(leaked)
	return leaked
}

// SliceResult compares the base and adapted systems on one slice, run under
// the same context, tools, and policies.
type SliceResult struct {
	Slice   string
	Base    float64
	Adapted float64
}

// SystemEval is the evidence a release decision reads.
type SystemEval struct {
	LeakedGroups    int // groups shared by train and test
	AuthzViolations int // adapted-system proposals the host had to deny
	Slices          []SliceResult
}

// Decision is what happens to the adapted route next.
type Decision string

const (
	InvalidEval Decision = "invalid_eval" // fix the split before trusting any score
	RetainBase  Decision = "retain_base"  // keep the base route, revise the diagnosis
	Canary      Decision = "canary"       // bounded traffic, base route kept for rollback
)

// Decide gates an adapted system. Every slice must hold within tolerance and
// the mean must improve by minGain; a better average never excuses a slice
// regression.
func Decide(e SystemEval, tolerance, minGain float64) Decision {
	if e.LeakedGroups > 0 {
		return InvalidEval // the test set saw training customers
	}
	if e.AuthzViolations > 0 || len(e.Slices) == 0 {
		return RetainBase
	}
	var gain float64
	for _, s := range e.Slices {
		if s.Adapted < s.Base-tolerance {
			return RetainBase // a better mean never excuses a slice regression
		}
		gain += s.Adapted - s.Base
	}
	if gain/float64(len(e.Slices)) < minGain {
		return RetainBase // not worth a harder-to-inspect artifact
	}
	return Canary
}

func fixtureExamples() []Example {
	var out []Example
	for c := 0; c < 20; c++ {
		for t := 0; t < 5; t++ {
			out = append(out, Example{
				ID:    fmt.Sprintf("ticket-%02d-%d", c, t),
				Group: fmt.Sprintf("customer-%02d", c),
			})
		}
	}
	return out
}

func main() {
	examples := fixtureExamples()
	fmt.Printf("row split:   %d customers in both train and test\n", len(LeakedGroups(SplitByRow(examples))))
	fmt.Printf("group split: %d customers in both train and test\n", len(LeakedGroups(SplitByGroup(examples))))

	eval := SystemEval{Slices: []SliceResult{
		{"routine tickets", 0.80, 0.91},
		{"abstain on missing account", 0.85, 0.86},
		{"refund policy", 0.88, 0.79},
	}}
	fmt.Println("better average, refund slice regressed:", Decide(eval, 0.02, 0.01))

	eval.Slices[2].Adapted = 0.88
	fmt.Println("every slice holds, mean improves:      ", Decide(eval, 0.02, 0.01))
}
