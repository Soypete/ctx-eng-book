package main

import "testing"

func decisions(t *testing.T) map[string]Decision {
	t.Helper()
	out := map[string]Decision{}
	for _, d := range Gate(SampleCases(), ExamplePolicy) {
		out[d.Slice] = d
	}
	return out
}

// The global score clears a 0.90 bar while one high-consequence slice fails.
func TestAggregateHidesFailingSlice(t *testing.T) {
	if got := Aggregate(SampleCases()); got < 0.90 {
		t.Fatalf("global score %.2f; the example needs it to look healthy", got)
	}
	if d := decisions(t)["en+es/amount"]; d.Promote {
		t.Fatalf("code-switched amounts promoted: %+v", d)
	}
}

func TestPassingSlicesPromote(t *testing.T) {
	ds := decisions(t)
	for _, k := range []string{"en/party", "de/party"} {
		if !ds[k].Promote {
			t.Errorf("%s not promoted: %+v", k, ds[k])
		}
	}
}

// A perfect score on six cases is not evidence; too few cases means fallback.
func TestTooFewCasesFallsBack(t *testing.T) {
	d := decisions(t)["ja/date"]
	if d.Passed != d.Total {
		t.Fatalf("expected a perfect small slice, got %+v", d)
	}
	if d.Promote {
		t.Fatalf("slice with %d cases promoted: %+v", d.Total, d)
	}
}

// The same pass rate can promote a low-consequence slice and block a high one.
func TestConsequenceSetsThreshold(t *testing.T) {
	low := append(cases("fr", "topic", false, 20, 18), cases("fr", "iban", true, 20, 18)...)
	got := map[string]bool{}
	for _, d := range Gate(low, ExamplePolicy) {
		got[d.Slice] = d.Promote
	}
	if !got["fr/topic"] || got["fr/iban"] {
		t.Fatalf("want topic promoted and iban blocked at 0.90, got %v", got)
	}
}
