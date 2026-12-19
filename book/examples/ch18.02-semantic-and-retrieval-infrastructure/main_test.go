package main

import (
	"errors"
	"reflect"
	"testing"
)

func entry(t *testing.T, m []Entry, slot string) Entry {
	t.Helper()
	for _, e := range m {
		if e.Slot == slot {
			return e
		}
	}
	t.Fatalf("no entry for %s", slot)
	return Entry{}
}

func check(t *testing.T, e Entry, o Outcome, d Decision) {
	t.Helper()
	if e.Outcome != o || e.Decision != d {
		t.Errorf("%s: got %s/%s, want %s/%s", e.Slot, e.Outcome, e.Decision, o, d)
	}
}

// The post's claim: the lists match and the manifests don't.
func TestSameListDifferentManifest(t *testing.T) {
	a, b := searchList(noNotice, 3), searchList(meaningDown, 3)
	if !reflect.DeepEqual(a, b) || len(a) != 3 {
		t.Fatalf("lists differ: %v vs %v", a, b)
	}
	none := retrieve(plan, supportCanRead, noNotice)
	down := retrieve(plan, supportCanRead, meaningDown)
	check(t, entry(t, none, "safety_notice"), NotFound, Proceed)
	check(t, entry(t, down, "safety_notice"), Timeout, Defer)
	if overall(none) != Proceed || overall(down) != Defer {
		t.Errorf("overall: %s, %s", overall(none), overall(down))
	}
}

func TestNoticeReachesBothWhenRoutesAreUp(t *testing.T) {
	check(t, entry(t, retrieve(plan, supportCanRead, noticeFound), "safety_notice"), Found, Proceed)
	if list := searchList(noticeFound, 3); list[2] != notice.ID {
		t.Errorf("list %v lacks the notice", list)
	}
}

// A slot filled by one route must still report the route that died.
func TestFoundSlotKeepsDeadRouteVisible(t *testing.T) {
	e := entry(t, retrieve(plan, supportCanRead, meaningDown), "policy")
	check(t, e, Found, Degrade)
	if e.Routes["meaning"] != "timeout" || e.Routes["words"] != "finished" {
		t.Errorf("routes = %v", e.Routes)
	}
}

// Word search finds one notice while search by meaning is down: still defer.
func TestSafetySlotNeedsEveryRoute(t *testing.T) {
	rs := routes(returns(as(notice, 6.0), policy), timedOut)
	e := entry(t, retrieve(plan, supportCanRead, rs), "safety_notice")
	check(t, e, Found, Defer)
	if e.Document != notice.ID || e.finished() != 1 {
		t.Errorf("got %+v", e)
	}
}

// The nearest match is not a match.
func TestNearestHitsDoNotFillASlot(t *testing.T) {
	toaster := as(notice, 0.90)
	toaster.ID, toaster.About = "safety-notice-09", "toaster"
	wiki := as(notice, 0.90)
	wiki.Source = "team-wiki"
	for name, hit := range map[string]Candidate{
		"below the cutoff": as(notice, 0.40), "wrong product": toaster, "wrong source": wiki, "wrong kind": as(faq, 0.90),
	} {
		m := retrieve(plan, supportCanRead, routes(plainWords, returns(hit)))
		if e := entry(t, m, "safety_notice"); e.Outcome != NotFound {
			t.Errorf("%s: got %+v", name, e)
		}
	}
}

// Two routes fail differently: report the one a retry won't fix, keep both visible.
func TestTwoFailuresStayVisible(t *testing.T) {
	m := retrieve(plan, supportCanRead, routes(fails(errors.New("bad JSON")), timedOut))
	e := entry(t, m, "safety_notice")
	check(t, e, Invalid, Fail)
	if e.Routes["words"] != "invalid" || e.Routes["meaning"] != "timeout" {
		t.Errorf("routes = %v", e.Routes)
	}
}

func TestPlannedRouteNobodyRanIsInvalid(t *testing.T) {
	m := retrieve(plan, supportCanRead, noNotice[:2])
	check(t, entry(t, m, "safety_notice"), Invalid, Fail)
}

// A slot the caller may not read is refused before its route runs.
func TestUnauthorizedSlotNeverSearches(t *testing.T) {
	calls := 0
	risk := Route{Name: "risk", Search: func() ([]Candidate, error) { calls++; return nil, nil }}
	p := []Slot{{Kind: "risk_note", Source: "risk-desk", Routes: []string{"risk"}}}
	m := retrieve(p, supportCanRead, []Route{risk})
	if calls != 0 {
		t.Errorf("route ran %d times", calls)
	}
	check(t, m[0], Unauthorized, Degrade)
}

func TestStalePolicyDefers(t *testing.T) {
	old := policy
	old.AgeDays = 400
	m := retrieve(plan, supportCanRead, routes(returns(old), returns(notice)))
	check(t, entry(t, m, "policy"), Stale, Defer)
}

func TestEntryReportsTheOldestIndex(t *testing.T) {
	rs := append([]Route(nil), noNotice...)
	rs[1].AsOf = "09:00"
	if e := entry(t, retrieve(plan, supportCanRead, rs), "safety_notice"); e.AsOf != "09:00" {
		t.Errorf("as of %s, want 09:00", e.AsOf)
	}
}
