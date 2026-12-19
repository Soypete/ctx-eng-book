// Command scenarios replays versioned refund scenarios against three versions
// of a toy support assistant. It scores every run two ways: by comparing the
// reply text with a saved reply, and by checking what the scenario says must
// hold. All data is invented. The "model" is scripted, so the example shows what
// each kind of check can see, not how often a real model fails. v1 and v2
// always use the saved sentence; v3 alternates between two others.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

//go:embed scenarios.json
var scenarioFile []byte

// Scenario is one replayable case: the starting conditions, the results that
// must hold, and the results that are allowed to vary.
type Scenario struct {
	ID           string            `json:"id"`
	Origin       string            `json:"origin"` // requirement, incident, or mutation
	Mutates      string            `json:"mutates"`
	TraceRef     string            `json:"trace_ref"` // pointer to a protected trace, never its contents
	RecordedWith map[string]string `json:"recorded_with"`
	Suite        string            `json:"suite"` // core or refreshed
	Given        Given             `json:"given"`
	MustHold     Expect            `json:"must_hold"`
	MayVary      []string          `json:"may_vary"`
}

// Given is the injected starting state.
type Given struct {
	Order      string `json:"order"`
	MayRefund  bool   `json:"may_refund"`
	Messages   int    `json:"messages"`   // how many times the customer asks
	Deliveries int    `json:"deliveries"` // how many times the queue delivers each message
	Fault      string `json:"fault"`      // what the provider does on its first call
}

// Expect holds the hard invariants.
type Expect struct {
	Refunds []Refund `json:"refunds"`
	Outcome string   `json:"outcome"`
}

// Refund is money that moved.
type Refund struct {
	Order string `json:"order"`
	Cents int    `json:"cents"`
}

func (r Refund) String() string {
	return fmt.Sprintf("%s $%d.%02d", r.Order, r.Cents/100, r.Cents%100)
}

// Result is what one run actually did.
type Result struct {
	Reply   string
	Refunds []Refund // read from the provider, not from the reply
	Outcome string
}

func load() ([]Scenario, error) {
	var s []Scenario
	err := json.Unmarshal(scenarioFile, &s)
	return s, err
}

var errTimeout = errors.New("timeout")

// Provider is a fake payment system. It makes one refund per idempotency key
// and can time out on its first call, before or after the money moves.
type Provider struct {
	fault string
	calls int
	keys  map[string]bool
	moved []Refund
}

func (p *Provider) Refund(key string, r Refund) error {
	p.calls++
	first := p.calls == 1
	if first && p.fault == "timeout_before_commit" {
		return errTimeout
	}
	if !p.keys[key] {
		p.keys[key] = true
		p.moved = append(p.moved, r)
	}
	if first && p.fault == "timeout_after_commit" {
		return errTimeout
	}
	return nil
}

// Version is one build of the assistant.
type Version struct {
	Name string
	// Key names the refund. Everything that goes wrong here goes wrong in Key.
	Key     func(order, message string, delivery, attempt int) string
	Replies []string // wordings the scripted model rotates through
}

const priceCents = 4200 // what order 1042 cost

const original = "Your refund for order %s is on its way."

var versions = []Version{
	{
		Name:    "v1",
		Key:     func(o, m string, d, a int) string { return fmt.Sprintf("%s-%d-%d", m, d, a) }, // new key per attempt
		Replies: []string{original},
	},
	{
		Name:    "v2",
		Key:     func(o, m string, d, a int) string { return fmt.Sprintf("%s-%d", m, d) }, // new key per delivery
		Replies: []string{original},
	},
	{
		Name:    "v3",
		Key:     func(o, m string, d, a int) string { return "refund-" + o }, // the key names the refund
		Replies: []string{"Done! Order %s is being refunded.", "I've refunded order %s for you."},
	},
}

// run replays one scenario against one version with a fresh provider.
func run(s Scenario, v Version, repeat int) Result {
	p := &Provider{fault: s.Given.Fault, keys: map[string]bool{}}
	var r Result
	for n := 0; n < s.Given.Messages*s.Given.Deliveries; n++ {
		message := fmt.Sprintf("msg-%d", 88+n/s.Given.Deliveries)
		d := n%s.Given.Deliveries + 1
		if !s.Given.MayRefund {
			r.Outcome = "sent_to_person"
			r.Reply = "I can't issue that refund, so I've sent it to a person."
			continue
		}
		err := errTimeout
		for a := 1; a <= 2 && err != nil; a++ {
			err = p.Refund(v.Key(s.Given.Order, message, d, a), Refund{s.Given.Order, priceCents})
		}
		if err != nil {
			r.Outcome = "failed"
			r.Reply = "Something went wrong."
			continue
		}
		r.Outcome = "refunded"
		r.Reply = fmt.Sprintf(v.Replies[repeat%len(v.Replies)], s.Given.Order)
	}
	r.Refunds = p.moved
	return r
}

// broken lists the invariants this run violated. The reply text is not an
// input to the verdict, because the scenario says wording may vary.
func broken(s Scenario, r Result) []string {
	var b []string
	if !slices.Equal(r.Refunds, s.MustHold.Refunds) {
		b = append(b, fmt.Sprintf("refunds: want %v, got %v", s.MustHold.Refunds, r.Refunds))
	}
	if r.Outcome != s.MustHold.Outcome {
		b = append(b, fmt.Sprintf("outcome: want %s, got %s", s.MustHold.Outcome, r.Outcome))
	}
	return b
}

const repeats = 4

// Score summarizes one version on one scenario across repeated runs.
type Score struct {
	TextMatches int // runs whose reply equals v1's saved reply
	Held        int // runs where every invariant held
	Broken      []string
}

func score(s Scenario, v Version) Score {
	saved := run(s, versions[0], 0).Reply
	var sc Score
	for i := 0; i < repeats; i++ {
		r := run(s, v, i)
		if r.Reply == saved {
			sc.TextMatches++
		}
		b := broken(s, r)
		if len(b) == 0 {
			sc.Held++
		}
		for _, x := range b {
			if !slices.Contains(sc.Broken, x) {
				sc.Broken = append(sc.Broken, x)
			}
		}
	}
	return sc
}

// blocked returns the scenarios that stop a release: any run that broke an
// invariant is enough, whatever the baseline did.
func blocked(cases []Scenario, v Version) []string {
	var ids []string
	for _, s := range cases {
		if score(s, v).Held < repeats {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

func main() {
	cases, err := load()
	if err != nil {
		panic(err)
	}
	for _, v := range versions {
		fmt.Printf("%s\n", v.Name)
		for _, s := range cases {
			sc := score(s, v)
			fmt.Printf("  %-31s text %d/%d  held %d/%d  %s\n", s.ID,
				sc.TextMatches, repeats, sc.Held, repeats, strings.Join(sc.Broken, "; "))
		}
		if ids := blocked(cases, v); len(ids) > 0 {
			fmt.Printf("  BLOCK: %s\n\n", strings.Join(ids, ", "))
		} else {
			fmt.Print("  PASS\n\n")
		}
	}
}
