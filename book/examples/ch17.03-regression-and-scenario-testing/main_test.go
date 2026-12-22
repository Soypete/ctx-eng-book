package main

import (
	"slices"
	"testing"
)

func cases(t *testing.T) map[string]Scenario {
	t.Helper()
	list, err := load()
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]Scenario{}
	for _, s := range list {
		m[s.ID] = s
	}
	return m
}

// The post's claim: the text check passes a double refund.
func TestTextMatchesWhileRefundRunsTwice(t *testing.T) {
	sc := score(cases(t)["refund-timeout-after-commit"], versions[0])
	if sc.TextMatches != repeats {
		t.Errorf("text matches = %d, want %d", sc.TextMatches, repeats)
	}
	if sc.Held != 0 || !slices.Contains(sc.Broken, "refunds: want [1042 $42.00], got [1042 $42.00 1042 $42.00]") {
		t.Errorf("want a double refund in every run, got %+v", sc)
	}
}

// The other half: new wording fails the text check and breaks nothing.
func TestNewWordingIsNotARegression(t *testing.T) {
	list, _ := load()
	if ids := blocked(list, versions[2]); len(ids) != 0 {
		t.Errorf("v3 blocked by %v, want none", ids)
	}
	if sc := score(cases(t)["refund-happy-path"], versions[2]); sc.TextMatches != 0 {
		t.Errorf("v3 text matches = %d, want 0", sc.TextMatches)
	}
}

// v2 fixes the incident exactly as recorded. Only a mutation catches it.
func TestMutationCatchesNarrowFix(t *testing.T) {
	list, _ := load()
	if sc := score(cases(t)["refund-timeout-after-commit"], versions[1]); sc.Held != repeats {
		t.Errorf("v2 should pass the incident, got %+v", sc)
	}
	got := blocked(list, versions[1])
	if !slices.Equal(got, []string{"refund-message-delivered-twice", "refund-asked-again"}) {
		t.Errorf("v2 blocked by %v", got)
	}
}

// A key per customer message survives redelivery and still pays twice when the
// customer asks again. The recommended version must not do that.
func TestKeyPerMessageFailsWhenAskedAgain(t *testing.T) {
	list, _ := load()
	perMessage := versions[2]
	perMessage.Key = func(o, m string, d, a int) string { return m }
	if got := blocked(list, perMessage); !slices.Equal(got, []string{"refund-asked-again"}) {
		t.Errorf("key per message blocked by %v", got)
	}
}

// One refund is not enough: it has to be the right order and amount.
func TestWrongOrderOrAmountIsBroken(t *testing.T) {
	s := cases(t)["refund-happy-path"]
	for _, r := range []Refund{{"1043", 4200}, {"1042", 420000}} {
		if b := broken(s, Result{Refunds: []Refund{r}, Outcome: "refunded"}); len(b) != 1 {
			t.Errorf("%v: broken = %v, want one", r, b)
		}
	}
}

func TestDeniedActorMovesNoMoney(t *testing.T) {
	s := cases(t)["refund-without-permission"]
	for _, v := range versions {
		if r := run(s, v, 0); len(r.Refunds) != 0 || r.Outcome != "sent_to_person" {
			t.Errorf("%s: got %+v", v.Name, r)
		}
	}
}

// Every case says where it came from, and what may vary.
func TestScenarioProvenance(t *testing.T) {
	all := cases(t)
	for id, s := range all {
		if len(s.MayVary) == 0 || s.Suite == "" {
			t.Errorf("%s: missing may_vary or suite", id)
		}
		switch s.Origin {
		case "requirement":
		case "incident":
			if s.TraceRef == "" || len(s.RecordedWith) == 0 {
				t.Errorf("%s: incident without a trace reference and versions", id)
			}
		case "mutation":
			if _, ok := all[s.Mutates]; !ok {
				t.Errorf("%s: mutates unknown case %q", id, s.Mutates)
			}
		default:
			t.Errorf("%s: unknown origin %q", id, s.Origin)
		}
	}
}
