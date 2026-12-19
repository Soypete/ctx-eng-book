// Command evidencemanifest asks one invented question of two retrieval
// services. One returns a ranked list. The other returns a manifest: an entry
// for every piece of evidence the plan asked for, including which searches did
// not finish. The search routes are fixed lookups, with no index or model.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// Candidate is one result, typed and traceable to its source.
type Candidate struct {
	ID, Kind, Source string
	About            string // the product it covers; empty means any
	Version          int
	AgeDays          int
	Score            float64 // only comparable within one route
}

// Route is one way of searching.
type Route struct {
	Name     string
	Lookup   bool    // a direct read by ID, not a ranked search
	MinScore float64 // below this, a hit is only the nearest thing, not a match
	AsOf     string  // how current the data behind this route is
	Search   func() ([]Candidate, error)
}

// Slot is one piece of evidence the task needs.
type Slot struct {
	Kind       string
	Source     string // the only source allowed to fill it
	About      string // the product in question; empty means any
	Routes     []string
	MaxAgeDays int
	Required   bool
	NoneIsFine bool // a finished search that finds nothing is an acceptable answer
	EveryRoute bool // one good document is not enough; every route must finish
}

// Outcome says what happened to one slot.
type Outcome string

const (
	Found        Outcome = "found"
	NotFound     Outcome = "not_found"
	Unauthorized Outcome = "unauthorized"
	Stale        Outcome = "stale"
	Timeout      Outcome = "timeout"
	Invalid      Outcome = "invalid"
)

// Decision is what the caller may do, from best to worst.
type Decision int

const (
	Proceed Decision = iota
	Degrade          // answer, and say what was not checked
	Defer            // stop for now: retry or refresh
	Fail             // stop: retrying will not help
)

func (d Decision) String() string { return [...]string{"proceed", "degrade", "defer", "fail"}[d] }

// MarshalText makes a Decision print as a word in JSON.
func (d Decision) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// Entry is one line of the manifest.
type Entry struct {
	Slot     string            `json:"slot"`
	Outcome  Outcome           `json:"outcome"`
	Document string            `json:"document,omitempty"`
	Version  int               `json:"version,omitempty"`
	Via      string            `json:"found_by,omitempty"`
	Score    float64           `json:"score,omitempty"`       // in the units of Via only
	Routes   map[string]string `json:"routes,omitempty"`      // every planned route, even when another one filled the slot
	AsOf     string            `json:"index_as_of,omitempty"` // oldest finished route
	Decision Decision          `json:"decision"`
}

// finished counts the planned routes that completed.
func (e Entry) finished() int {
	n := 0
	for _, status := range e.Routes {
		if status == "finished" {
			n++
		}
	}
	return n
}

type result struct {
	route  Route
	hits   []Candidate
	status string // finished, timeout, or invalid
}

func runRoutes(routes []Route) map[string]result {
	out := map[string]result{}
	for _, r := range routes {
		hits, err := r.Search()
		status := "finished"
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			status = "timeout"
		case err != nil:
			status = "invalid"
		}
		out[r.Name] = result{r, hits, status}
	}
	return out
}

// searchList is the ordinary service: looked-up records first, then the search
// results merged by rank, cut to n. A route that failed contributes nothing.
func searchList(routes []Route, n int) []string {
	points := map[string]float64{}
	for _, r := range routes {
		hits, err := r.Search()
		if err != nil {
			continue // this is where the outage disappears
		}
		for i, c := range hits {
			points[c.ID] += 1 / float64(60+i+1) // reciprocal rank fusion
			if r.Lookup {
				points[c.ID]++ // looked-up records lead
			}
		}
	}
	ids := make([]string, 0, len(points))
	for id := range points {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if points[ids[i]] != points[ids[j]] {
			return points[ids[i]] > points[ids[j]]
		}
		return ids[i] < ids[j]
	})
	if len(ids) > n {
		ids = ids[:n]
	}
	return ids
}

// retrieve fills each slot or says why it could not.
func retrieve(plan []Slot, canRead map[string]bool, routes []Route) []Entry {
	// Drop unauthorized slots first, and run only the routes the rest need.
	need := map[string]bool{}
	for _, s := range plan {
		for _, name := range s.Routes {
			need[name] = need[name] || canRead[s.Source]
		}
	}
	var allowed []Route
	for _, r := range routes {
		if need[r.Name] {
			allowed = append(allowed, r)
		}
	}
	results := runRoutes(allowed)

	var manifest []Entry
	for _, s := range plan {
		e := Entry{Slot: s.Kind, Outcome: Unauthorized}
		if canRead[s.Source] {
			e = fill(s, results)
		}
		e.Decision = decide(s, e)
		manifest = append(manifest, e)
	}
	return manifest
}

// fits decides whether a hit answers the slot or is only the nearest thing found.
func fits(s Slot, c Candidate, r Route) bool {
	return c.Kind == s.Kind && c.Source == s.Source && c.About == s.About && c.Score >= r.MinScore
}

// fill takes the first fresh candidate that fits, and records how every planned
// route ended whether or not the slot was filled.
func fill(s Slot, results map[string]result) Entry {
	e := Entry{Slot: s.Kind, Outcome: NotFound, Routes: map[string]string{}}
	stale := false
	for _, name := range s.Routes {
		res, ran := results[name]
		if !ran {
			res.status = "invalid" // the plan names a route nobody ran
		}
		e.Routes[name] = res.status
		if res.status != "finished" {
			continue
		}
		if e.AsOf == "" || res.route.AsOf < e.AsOf {
			e.AsOf = res.route.AsOf
		}
		for _, c := range res.hits {
			switch {
			case !fits(s, c, res.route) || e.Outcome == Found:
			case c.AgeDays > s.MaxAgeDays:
				stale = true
			default:
				e.Outcome, e.Document, e.Version, e.Via, e.Score = Found, c.ID, c.Version, name, c.Score
			}
		}
	}
	if e.Outcome == Found {
		return e
	}
	// Nothing filled the slot. "Not found" is only true if every route finished.
	for _, status := range e.Routes {
		if status == "invalid" {
			e.Outcome = Invalid // worst first: a retry won't fix this one
		} else if status == "timeout" && e.Outcome != Invalid {
			e.Outcome = Timeout
		}
	}
	if stale && e.Outcome == NotFound {
		e.Outcome = Stale
	}
	return e
}

// decide turns one manifest entry into what the caller may do.
func decide(s Slot, e Entry) Decision {
	allDone := e.finished() == len(s.Routes)
	switch {
	case e.Outcome == Found && allDone, e.Outcome == NotFound && s.NoneIsFine:
		return Proceed
	case e.Outcome == Found && s.EveryRoute:
		return Defer // we have one notice; there may be another
	case e.Outcome == Found, !s.Required:
		return Degrade // answer, and say what wasn't checked
	case e.Outcome == Timeout, e.Outcome == Stale:
		return Defer // retry or refresh first
	default:
		return Fail
	}
}

// overall is the worst decision in the manifest.
func overall(m []Entry) Decision {
	worst := Proceed
	for _, e := range m {
		if e.Decision > worst {
			worst = e.Decision
		}
	}
	return worst
}

// --- invented data: can a customer send back the kettle on order A-1042? ---

var (
	order  = Candidate{"order-A-1042", "order", "orders-db", "", 7, 0, 1}
	policy = Candidate{"return-policy", "policy", "policy-repo", "", 4, 12, 7.2}
	faq    = Candidate{"returns-faq", "faq", "help-center", "", 2, 90, 5.1}
	notice = Candidate{"safety-notice-17", "safety_notice", "safety-desk", "kettle", 1, 3, 0.83}
)

// as returns the same document with another route's score.
func as(c Candidate, score float64) Candidate { c.Score = score; return c }

var plan = []Slot{
	{Kind: "order", Source: "orders-db", Routes: []string{"sql"}, MaxAgeDays: 1, Required: true},
	{Kind: "policy", Source: "policy-repo", Routes: []string{"words", "meaning"}, MaxAgeDays: 30, Required: true},
	{Kind: "safety_notice", Source: "safety-desk", About: "kettle", Routes: []string{"words", "meaning"}, MaxAgeDays: 365,
		Required: true, NoneIsFine: true, EveryRoute: true},
}

var supportCanRead = map[string]bool{"orders-db": true, "policy-repo": true, "safety-desk": true}

func returns(hits ...Candidate) func() ([]Candidate, error) {
	return func() ([]Candidate, error) { return hits, nil }
}

func fails(err error) func() ([]Candidate, error) {
	return func() ([]Candidate, error) { return nil, err }
}

// routes builds the three routes. Each search returns its two best hits.
func routes(words, meaning func() ([]Candidate, error)) []Route {
	return []Route{
		{"sql", true, 0, "10:05", returns(order)},
		{"words", false, 3, "10:00", words},
		{"meaning", false, 0.70, "10:00", meaning},
	}
}

var (
	plainWords = returns(policy, faq) // the notice never says "return"
	timedOut   = fails(context.DeadlineExceeded)

	noticeFound = routes(plainWords, returns(notice, as(policy, 0.79)))
	// The nearest matches come back even when no notice exists.
	noNotice     = routes(plainWords, returns(as(policy, 0.79), as(faq, 0.64)))
	meaningDown  = routes(plainWords, timedOut)
	scenarioList = []struct {
		Name   string
		Routes []Route
	}{
		{"notice on file, all routes up", noticeFound},
		{"no notice on file, all routes up", noNotice},
		{"notice on file, search by meaning down", meaningDown},
	}
)

func main() {
	for _, s := range scenarioList {
		m := retrieve(plan, supportCanRead, s.Routes)
		fmt.Printf("== %s ==\nlist: %s\n", s.Name, strings.Join(searchList(s.Routes, 3), ", "))
		for i, e := range m {
			fmt.Printf("  %-14s %-10s %d/%d routes  %-8s %s\n",
				e.Slot, e.Outcome, e.finished(), len(plan[i].Routes), e.Decision, e.Document)
		}
		fmt.Printf("decision: %s\n\n", overall(m))
	}
	same := reflect.DeepEqual(searchList(noNotice, 3), searchList(meaningDown, 3))
	fmt.Println("last two lists identical:", same)

	down := retrieve(plan, supportCanRead, meaningDown)
	out, err := json.MarshalIndent(down[2], "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nthe safety_notice entry while search by meaning is down:\n%s\n", out)
}
