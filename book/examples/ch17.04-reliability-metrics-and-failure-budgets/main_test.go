package main

import (
	"slices"
	"testing"
)

func replay() (reports []Day, left []int, decisions [][]string) {
	remaining := objective.Budget()
	for i := range days {
		d := report(i + 1)
		remaining -= d.Short
		reports = append(reports, d)
		left = append(left, remaining)
		decisions = append(decisions, decide(objective, d, remaining))
	}
	return
}

// The post's claim: a nearly full budget does not excuse an unauthorized refund.
func TestUnauthorizedRefundStopsWithBudgetLeft(t *testing.T) {
	reports, left, decisions := replay()
	if left[2] != 85 || reports[2].Unauthorized != 1 {
		t.Fatalf("day 3: left %d, unauthorized %d", left[2], reports[2].Unauthorized)
	}
	if !slices.Equal(decisions[2], []string{"STOP refunds, open incident"}) {
		t.Errorf("day 3 decision = %q", decisions[2])
	}
	d := reports[2]
	d.Unauthorized = 0
	if got := decide(objective, d, left[2]); len(got) != 0 {
		t.Errorf("the task budget alone should fire nothing, got %q", got)
	}
}

// Consumption rate acts while budget remains.
func TestFastConsumptionRestoresBeforeBudgetIsSpent(t *testing.T) {
	_, left, decisions := replay()
	if left[5] != 41 || !slices.Equal(decisions[5], []string{"RESTORE last good version"}) {
		t.Errorf("day 6: left %d, decision %q", left[5], decisions[5])
	}
	if len(decisions[4]) != 0 {
		t.Errorf("day 5 decision = %q", decisions[4])
	}
	if left[9] != 19 {
		t.Errorf("left at end of window = %d, want 19", left[9])
	}
}

// Dropping unlabeled requests turns a bad day into a passing one.
func TestDroppingUnlabeledHidesTheMiss(t *testing.T) {
	d := measure(events(6))
	good := d.Eligible - d.Short
	if pct(good, d.Eligible) >= 99 {
		t.Error("day 6 should miss 99% when unlabeled requests count")
	}
	if pct(good, d.Eligible-d.Unlabeled) < 99 {
		t.Error("day 6 should appear to meet 99% when they are dropped")
	}
}

func TestRetriesAndProbesDoNotMoveTheDenominator(t *testing.T) {
	for i := range days {
		d := measure(events(i + 1))
		if d.Eligible != 1000 || d.Retries != 20 || d.Probes != 50 {
			t.Errorf("day %d: %+v", i+1, d)
		}
	}
}

// The refund log, not the success label, reveals the unauthorized refund.
func TestUnauthorizedRefundWasLabeledSuccess(t *testing.T) {
	ev := events(unauthorizedDay)
	log, permitted := refunds(unauthorizedDay, ev)
	if got := unauthorized(log, permitted); got != 1 {
		t.Fatalf("unauthorized = %d, want 1", got)
	}
	final := map[string]string{}
	for _, e := range ev {
		final[e.Request] = e.Label
	}
	for _, p := range log {
		if !permitted[p.Request] && final[p.Request] != "ok" {
			t.Errorf("%s labeled %q, want ok", p.Request, final[p.Request])
		}
	}
}

// An empty budget used to hide a needed restore. Every alarm is reported.
func TestAlarmsDoNotHideEachOther(t *testing.T) {
	d := Day{Eligible: 1000, Short: 24, Unauthorized: 1}
	want := []string{"STOP refunds, open incident", "RESTORE last good version", "PAUSE releases, budget spent"}
	if got := decide(objective, d, 0); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Late labels restate the day. Here the alarm would not have fired on them.
func TestLateLabelsRestateTheDay(t *testing.T) {
	before, after := measure(events(6)), measure(judgeLate(events(6)))
	if before.Short != 24 || before.Unlabeled != 16 || after.Short != 18 || after.Unlabeled != 0 {
		t.Errorf("before %+v, after %+v", before, after)
	}
	if got := decide(objective, after, 47); len(got) != 0 {
		t.Errorf("restated day fired %v", got)
	}
}
