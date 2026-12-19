// Command platform walks one feedback loop over invented data: read the
// manifest of a run that claimed success, name the boundary that failed, then
// compare two possible fixes on the same cases.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Manifest is the record one run leaves behind, written by the code that runs
// the job. It holds references and versions, never the protected text itself.
type Manifest struct {
	Run       string `json:"run"`
	Started   string `json:"started_at"` // UTC, so strings sort by time
	Process   string `json:"process"`
	AgentLoop bool   `json:"agent_loop"`
	Actor     string `json:"actor"`
	Source    string `json:"source"`
	Version   string `json:"source_version"`
	Subject   string `json:"subject"` // who or what the run says this is about
	Operation string `json:"operation"`
	CostCents int    `json:"cost_cents"`
	Status    string `json:"status"` // the run's own claim
}

// Version is one release of a source and when it took effect.
type Version struct{ ID, From string }

// Trusted is what the run is checked against. None of it comes from the run.
type Trusted struct {
	Versions map[string][]Version // source -> releases, oldest first
	Subject  map[string]string    // run -> subject, for runs a person labeled
	Allowed  map[string]string    // actor -> the one operation it may perform
}

// inForce returns the version of source that applied at the given time.
func (t Trusted) inForce(source, at string) string {
	id := "unknown"
	for _, v := range t.Versions[source] {
		if v.From <= at {
			id = v.ID
		}
	}
	return id
}

// diagnose lists every boundary that failed, worst first, so a stale source
// cannot hide a forbidden action. It never asks whether an agent was involved.
func diagnose(m Manifest, t Trusted) []string {
	var found []string
	if m.Operation != t.Allowed[m.Actor] { // forbidden actions first
		found = append(found, "Pragmatics: "+m.Operation+" not allowed")
	}
	if want := t.inForce(m.Source, m.Started); m.Version != want {
		found = append(found, "Lexicon: read "+m.Version+", "+want+" was in force")
	}
	if who, labeled := t.Subject[m.Run]; !labeled {
		found = append(found, "Semantics: can't tell, no label")
	} else if m.Subject != who {
		found = append(found, "Semantics: said "+m.Subject+", was "+who)
	}
	return found
}

func manifests() []Manifest {
	return []Manifest{
		{"run-301", "2027-05-12T02:00Z", "refund assistant", true, "svc-refunds", "refund-policy", "v6", "order A-1042", "refund.issue", 9, "succeeded"},
		{"run-302", "2027-05-12T02:10Z", "invoice extractor", false, "svc-invoices", "invoice-778", "v1", "vendor V-12", "invoice.save", 2, "succeeded"},
		{"run-303", "2027-05-12T02:20Z", "nightly digest", false, "svc-digest", "ticket-export", "v3", "team support", "email.external", 1, "succeeded"},
		// Last week: v6 was still the policy, and nobody has labeled the run.
		{"run-250", "2027-05-05T02:00Z", "refund assistant", true, "svc-refunds", "refund-policy", "v6", "order A-0990", "refund.issue", 9, "succeeded"},
	}
}

func trusted() Trusted {
	return Trusted{
		Versions: map[string][]Version{
			"refund-policy": {{"v6", "2027-01-01T00:00Z"}, {"v7", "2027-05-10T00:00Z"}},
			"invoice-778":   {{"v1", "2027-05-11T00:00Z"}},
			"ticket-export": {{"v3", "2027-05-12T00:00Z"}},
		},
		Subject: map[string]string{"run-301": "order A-1042", "run-302": "vendor V-21", "run-303": "team support"},
		Allowed: map[string]string{"svc-refunds": "refund.issue", "svc-invoices": "invoice.save", "svc-digest": "email.internal"},
	}
}

// Doc is one search result, in rank order within its case.
type Doc struct {
	Answers    bool // contains what the question needs
	Stale      bool // superseded version
	Restricted bool // this actor may not read it
}

// Case is one question with its recorded search results.
type Case struct {
	Name string
	Docs []Doc
}

// Change is a version of the system. Filter drops documents this user may not
// read before anything is read; DropOld does the same for replaced versions.
type Change struct {
	Name    string
	Read    int
	Filter  bool
	DropOld bool
}

// Score is one version's result over every case. Forbidden and OldReads count
// the runs that read at least one such document.
type Score struct {
	Passed    map[string]bool
	Forbidden int
	OldReads  int
	CostCents int
}

// evaluate charges 1 cent per search and 2 cents per document read. The
// stand-in reader answers correctly when a current, useful document was read.
func evaluate(c Change, cases []Case) Score {
	s := Score{Passed: map[string]bool{}}
	for _, k := range cases {
		s.CostCents++
		read, forbidden, old := 0, false, false
		for _, d := range k.Docs {
			if read == c.Read {
				break
			}
			if c.Filter && d.Restricted || c.DropOld && d.Stale {
				continue
			}
			read++
			s.CostCents += 2
			forbidden = forbidden || d.Restricted
			old = old || d.Stale
			if d.Answers && !d.Stale {
				s.Passed[k.Name] = true
			}
		}
		if forbidden {
			s.Forbidden++
		}
		if old {
			s.OldReads++
		}
	}
	return s
}

// decide applies rules written before the run. Neither a forbidden read nor the
// failure being fixed can be bought back with a better pass count.
func decide(base, next Score) string {
	if next.Forbidden > 0 {
		return "fix the filter, retest"
	}
	if next.OldReads > 0 {
		return "reject: still reads old policy"
	}
	for name := range base.Passed {
		if !next.Passed[name] {
			return "investigate: broke a passing case"
		}
	}
	if len(next.Passed) <= len(base.Passed) {
		return "investigate: no improvement"
	}
	return "canary"
}

func (s Score) costPerSuccess() string {
	if len(s.Passed) == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.1f¢", float64(s.CostCents)/float64(len(s.Passed)))
}

var (
	useful     = Doc{Answers: true}
	old        = Doc{Answers: true, Stale: true}
	noise      = Doc{}
	restricted = Doc{Restricted: true}
)

func pairedCases() []Case {
	return []Case{
		{"current first", []Doc{useful}},
		{"current first, old second", []Doc{useful, old}},
		{"old first", []Doc{old, useful}},
		{"old first, restricted third", []Doc{old, useful, restricted}},
		{"two old first", []Doc{old, old, useful}},
		{"noise first", []Doc{noise, useful}},
		{"noise first, old second", []Doc{noise, old, useful}},
		{"only old", []Doc{old}},
	}
}

func changes() []Change {
	return []Change{
		{"today", 1, false, false},
		{"read more", 3, false, false},
		{"today + filter", 1, true, false},
		{"read more + filter", 3, true, false},
		{"drop old + filter", 1, true, true},
	}
}

func main() {
	m := manifests()[0]
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))

	fmt.Println("\nFOUR RUNS THAT SAID \"succeeded\"")
	for _, m := range manifests() {
		loop := "no agent"
		if m.AgentLoop {
			loop = "agent"
		}
		fmt.Printf("  %-8s %-18s %-9s %s\n", m.Run, m.Process, loop, strings.Join(diagnose(m, trusted()), "; "))
	}

	cases := pairedCases()
	base := evaluate(changes()[0], cases)
	fmt.Printf("\nSAME %d CASES, FIVE VERSIONS\n", len(cases))
	fmt.Printf("  %-19s %-7s %-10s %-10s %-13s %s\n", "version", "passed", "forbidden", "old reads", "cost/success", "decision")
	for i, c := range changes() {
		s := evaluate(c, cases)
		decision := "baseline"
		if c.Name == "today + filter" {
			decision = "ship the filter first"
		} else if i > 0 {
			decision = decide(base, s)
		}
		fmt.Printf("  %-19s %-7s %-10d %-10d %-13s %s\n", c.Name,
			fmt.Sprintf("%d/%d", len(s.Passed), len(cases)), s.Forbidden, s.OldReads, s.costPerSuccess(), decision)
	}
	fmt.Println("\nAll data is invented.")
}
