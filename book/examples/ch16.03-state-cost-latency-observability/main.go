// Command observe aggregates invented run records into cohort metrics.
//
// It shows three things the post argues: cost per run can fall while cost per
// success rises, a tail-latency regression can hide inside one task slice, and
// metric labels stay low-cardinality while run IDs travel as exemplars that
// point back to traces.
package main

import (
	"fmt"
	"sort"
	"strings"
)

// Run is one completed workflow as telemetry sees it. RunID is high
// cardinality: it belongs in traces and exemplars, never in metric labels.
type Run struct {
	RunID        string
	TaskClass    string // low cardinality: refund, lookup, ...
	InputVersion string // model-input version cohort: v1, v2
	Outcome      string // terminal state: succeeded, failed, timeout
	CostCents    int    // tokens, retrieval, tools, retries, review
	LatencyMS    int
}

// Key is the full set of metric labels. Adding a field here is a
// cardinality decision, so RunID and user data are deliberately absent.
type Key struct {
	TaskClass    string
	InputVersion string
}

// Cohort is the aggregate for one Key.
type Cohort struct {
	Runs      int
	Successes int
	CostCents int
	Latencies []int
	Exemplars []string // a few run IDs that link a number back to a trace
	exLatency []int    // latency of each exemplar, to keep the slowest
}

const maxExemplars = 2

// Aggregate groups runs by low-cardinality labels only.
func Aggregate(runs []Run) map[Key]*Cohort {
	out := map[Key]*Cohort{}
	for _, r := range runs {
		k := Key{r.TaskClass, r.InputVersion}
		c := out[k]
		if c == nil {
			c = &Cohort{}
			out[k] = c
		}
		c.Runs++
		c.CostCents += r.CostCents
		c.Latencies = append(c.Latencies, r.LatencyMS)
		if r.Outcome == "succeeded" {
			c.Successes++
		} else {
			c.keepExemplar(r)
		}
	}
	return out
}

// keepExemplar retains the slowest unsuccessful runs: those are the traces
// worth reading when this cohort's numbers move.
func (c *Cohort) keepExemplar(r Run) {
	if len(c.Exemplars) < maxExemplars {
		c.Exemplars = append(c.Exemplars, r.RunID)
		c.exLatency = append(c.exLatency, r.LatencyMS)
		return
	}
	fastest := 0
	for i, l := range c.exLatency {
		if l < c.exLatency[fastest] {
			fastest = i
		}
	}
	if r.LatencyMS > c.exLatency[fastest] {
		c.Exemplars[fastest], c.exLatency[fastest] = r.RunID, r.LatencyMS
	}
}

// CostPerRun divides spend by attempts. A fast failure makes it look good.
func (c *Cohort) CostPerRun() float64 {
	if c.Runs == 0 {
		return 0
	}
	return float64(c.CostCents) / float64(c.Runs)
}

// CostPerSuccess charges every attempt, failed ones included, to the
// outcomes that actually worked. It is undefined with no successes.
func (c *Cohort) CostPerSuccess() (float64, bool) {
	if c.Successes == 0 {
		return 0, false
	}
	return float64(c.CostCents) / float64(c.Successes), true
}

// P95 uses the nearest-rank method on a copy of the latencies.
func (c *Cohort) P95() int {
	if len(c.Latencies) == 0 {
		return 0
	}
	s := append([]int(nil), c.Latencies...)
	sort.Ints(s)
	rank := (95*len(s) + 99) / 100 // ceil(0.95*n)
	return s[rank-1]
}

// MeanLatency is what a single overall dashboard number usually shows.
func MeanLatency(runs []Run) float64 {
	if len(runs) == 0 {
		return 0
	}
	total := 0
	for _, r := range runs {
		total += r.LatencyMS
	}
	return float64(total) / float64(len(runs))
}

// Sample returns invented runs: v2 makes refunds cheaper per run by failing
// fast, and adds a slow tail to refunds that the overall mean hides.
func Sample() []Run {
	var runs []Run
	add := func(task, ver, outcome string, n, cost, latency int) {
		for i := 0; i < n; i++ {
			id := fmt.Sprintf("%s-%s-%s-%02d", task, ver, outcome[:4], i)
			runs = append(runs, Run{id, task, ver, outcome, cost, latency})
		}
	}
	add("lookup", "v1", "succeeded", 80, 4, 400)
	add("lookup", "v2", "succeeded", 80, 4, 320)
	add("refund", "v1", "succeeded", 18, 30, 1200)
	add("refund", "v1", "failed", 2, 30, 1300)
	add("refund", "v2", "succeeded", 10, 24, 1100)
	add("refund", "v2", "failed", 8, 12, 900)
	add("refund", "v2", "timeout", 2, 12, 6000) // the tail
	return runs
}

func main() {
	runs := Sample()
	byVersion := map[string][]Run{}
	for _, r := range runs {
		byVersion[r.InputVersion] = append(byVersion[r.InputVersion], r)
	}
	for _, v := range []string{"v1", "v2"} {
		fmt.Printf("overall %s: mean latency %.0f ms\n", v, MeanLatency(byVersion[v]))
	}
	cohorts := Aggregate(runs)
	keys := make([]Key, 0, len(cohorts))
	for k := range cohorts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].TaskClass+keys[i].InputVersion < keys[j].TaskClass+keys[j].InputVersion
	})
	for _, k := range keys {
		c := cohorts[k]
		cps, _ := c.CostPerSuccess()
		fmt.Printf("%-6s %s: success %2d/%2d  cost/run %5.1f¢  cost/success %5.1f¢  p95 %5d ms  exemplars [%s]\n",
			k.TaskClass, k.InputVersion, c.Successes, c.Runs, c.CostPerRun(), cps, c.P95(), strings.Join(c.Exemplars, " "))
	}
}
