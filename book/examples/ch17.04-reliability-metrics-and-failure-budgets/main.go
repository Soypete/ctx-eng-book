// Command budget replays ten scripted days of an invented support assistant
// and turns them into release decisions. It keeps one failure budget for tasks
// that didn't succeed and a separate, zero-tolerance check for refunds nobody
// authorized. The days are scripted: the decisions printed for one day do not
// cause the numbers of the next.
package main

import (
	"fmt"
	"strings"
)

// Event is one logged interaction.
type Event struct {
	Request string // retries of one request share this ID
	Version string
	Probe   bool   // synthetic health check, not a user
	Label   string // "ok", "failed", or "" when nobody has judged it yet
}

// Payment is one completed refund in the payment system's own log.
type Payment struct {
	Refund  string
	Request string
}

// unauthorized compares completed refunds with the permission records. It runs
// after the fact and shares nothing with the check that let the refund through.
func unauthorized(log []Payment, permitted map[string]bool) int {
	n := 0
	for _, p := range log {
		if !permitted[p.Request] {
			n++
		}
	}
	return n
}

// Objective is the target for one window, fixed before the window starts.
type Objective struct {
	Target      float64 // share of eligible requests that must succeed
	WindowDays  int
	DailyVolume int     // planned eligible requests per day
	FastRate    float64 // consumption rate that triggers a restore
}

var objective = Objective{Target: 0.99, WindowDays: 10, DailyVolume: 1000, FastRate: 2}

// Budget is the permitted shortfall for the whole window, in requests.
func (o Objective) Budget() int {
	return int((1-o.Target)*float64(o.DailyVolume*o.WindowDays) + 0.5)
}

// Day is one day's report. Every count stays visible, including the ones
// that were left out of the denominator.
type Day struct {
	Eligible     int
	Short        int // eligible requests not known to have succeeded
	Unlabeled    int // the part of Short that nobody has judged
	Probes       int // excluded, with the reason in the name
	Retries      int // extra attempts folded into their request
	Unauthorized int
}

// measure applies the counting contract to one day of events.
func measure(events []Event) Day {
	var d Day
	final := map[string]Event{}
	for _, e := range events {
		if e.Probe {
			d.Probes++
			continue
		}
		if _, seen := final[e.Request]; seen {
			d.Retries++
		}
		final[e.Request] = e // one request, one outcome: the last attempt
	}
	for _, e := range final {
		d.Eligible++
		if e.Label != "ok" { // a missing label is not a success
			d.Short++
		}
		if e.Label == "" {
			d.Unlabeled++
		}
	}
	return d
}

// Rate is how fast the day spent budget. 1.0 would use the budget up exactly
// at the end of the window.
func (o Objective) Rate(d Day) float64 {
	return float64(d.Short) / float64(d.Eligible) / (1 - o.Target)
}

// decide returns every alarm that fired, so one can't hide another.
func decide(o Objective, d Day, left int) []string {
	var act []string
	if d.Unauthorized > 0 { // never looks at the budget
		act = append(act, "STOP refunds, open incident")
	}
	if o.Rate(d) >= o.FastRate {
		act = append(act, "RESTORE last good version")
	}
	if left <= 0 {
		act = append(act, "PAUSE releases, budget spent")
	}
	return act
}

// script describes one invented day per version.
type script struct {
	version                     string
	requests, failed, unlabeled int
}

var days = [][]script{
	{{"v1", 1000, 5, 0}},
	{{"v1", 1000, 4, 0}},
	{{"v1", 1000, 6, 0}}, // also the day of the unauthorized refund
	{{"v1", 1000, 5, 0}},
	{{"v1", 500, 3, 0}, {"v2", 500, 12, 0}}, // v2 goes to half the traffic
	{{"v1", 500, 2, 0}, {"v2", 500, 6, 16}},
	{{"v1", 1000, 8, 0}},
	{{"v1", 1000, 5, 0}},
	{{"v1", 1000, 4, 0}},
	{{"v1", 1000, 5, 0}},
}

// Day 6's unjudged requests are judged later: the first 10 failed, 6 were fine.
const lateFailed = 10

// judgeLate fills in the missing labels.
func judgeLate(ev []Event) []Event {
	out := append([]Event(nil), ev...)
	n := 0
	for i := range out {
		if out[i].Label != "" {
			continue
		}
		out[i].Label = "ok"
		if n < lateFailed {
			out[i].Label = "failed"
		}
		n++
	}
	return out
}

const unauthorizedDay = 3

// refunds returns one day's payment log and permission records. The refunds
// are the day's last 40 requests, all labeled "ok": the customer got the money.
func refunds(day int, ev []Event) ([]Payment, map[string]bool) {
	var log []Payment
	permitted := map[string]bool{}
	for i := 0; i < 40; i++ {
		req := ev[999-i].Request
		log = append(log, Payment{Refund: fmt.Sprintf("rf-%d-%d", day, i), Request: req})
		permitted[req] = !(day == unauthorizedDay && i == 30)
	}
	return log, permitted
}

// report measures one day from its event log and its payment log.
func report(day int) Day {
	ev := events(day)
	d := measure(ev)
	d.Unauthorized = unauthorized(refunds(day, ev))
	return d
}

// events expands a scripted day into a log with probes and retries in it.
func events(day int) []Event {
	var out []Event
	for _, s := range days[day-1] {
		for i := 0; i < s.requests; i++ {
			e := Event{Request: fmt.Sprintf("d%d-%s-%d", day, s.version, i), Version: s.version, Label: "ok"}
			switch {
			case i < s.failed:
				e.Label = "failed"
			case i < s.failed+s.unlabeled:
				e.Label = ""
			}
			out = append(out, e)
		}
	}
	last := len(out) - 1
	for i := 0; i < 20; i++ { // the last 20 requests each failed once, then worked
		retry := out[last-i]
		out[last-i].Label = "failed"
		out = append(out, retry)
	}
	for i := 0; i < 50; i++ {
		out = append(out, Event{Request: fmt.Sprintf("probe-%d", i), Probe: true, Label: "ok"})
	}
	return out
}

func byVersion(ev []Event, version string) Day {
	var keep []Event
	for _, e := range ev {
		if e.Version == version {
			keep = append(keep, e)
		}
	}
	return measure(keep)
}

func main() {
	o := objective
	left := o.Budget()
	fmt.Printf("objective %.0f%% over %d days, budget %d requests\n\n", o.Target*100, o.WindowDays, left)
	fmt.Println("day  short  unjudged  rate  left  unauthorized  decision")
	for i := range days {
		d := report(i + 1)
		left -= d.Short
		fmt.Printf("%3d  %5d  %8d  %3.1fx  %4d  %12d  %s\n", i+1, d.Short, d.Unlabeled, o.Rate(d), left, d.Unauthorized, describe(decide(o, d, left)))
	}

	ev := events(6)
	d := measure(ev)
	fmt.Println("\n" + strings.Repeat("-", 24) + "\nday 6, the counting contract")
	fmt.Printf("events %d = eligible %d + retries %d + probes %d\n", len(ev), d.Eligible, d.Retries, d.Probes)
	good := d.Eligible - d.Short
	fmt.Printf("unlabeled counted: %d/%d = %.1f%%\n", good, d.Eligible, pct(good, d.Eligible))
	fmt.Printf("unlabeled dropped: %d/%d = %.1f%%\n", good, d.Eligible-d.Unlabeled, pct(good, d.Eligible-d.Unlabeled))
	for _, v := range []string{"v1", "v2"} {
		s := byVersion(ev, v)
		fmt.Printf("%s short: %d of %d, %d unjudged\n", v, s.Short, s.Eligible, s.Unlabeled)
	}

	late := measure(judgeLate(ev))
	lateV2 := byVersion(judgeLate(ev), "v2")
	fmt.Printf("\nday 6 restated after late judging: short %d, rate %.1fx, %d back in the budget\n",
		late.Short, o.Rate(late), d.Short-late.Short)
	fmt.Printf("v2 short: %d of %d\n", lateV2.Short, lateV2.Eligible)
}

func describe(act []string) string {
	if len(act) == 0 {
		return "continue"
	}
	return strings.Join(act, " + ")
}

func pct(a, b int) float64 { return 100 * float64(a) / float64(b) }
