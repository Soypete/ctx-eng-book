package main

import (
	"strings"
	"testing"
)

var (
	policy = Doc{ID: "refund-policy", Version: "v7", Body: "Refunds within 30 days for annual plans."}
	faq    = Doc{ID: "billing-faq", Version: "v2", Body: "Invoices are emailed monthly."}
)

// drop removes ref from one span attribute to simulate a failure at that boundary.
func drop(t Trace, span, attr, ref string) Trace {
	out := Trace{RunID: t.RunID, Sampled: t.Sampled}
	for _, s := range t.Spans {
		c := s
		if s.Name == span {
			c.Attrs = map[string][]string{}
			for k, v := range s.Attrs {
				if k == attr {
					var kept []string
					for _, x := range v {
						if x != ref {
							kept = append(kept, x)
						}
					}
					v = kept
				}
				c.Attrs[k] = v
			}
		}
		out.Spans = append(out.Spans, c)
	}
	return out
}

func TestDiagnoseFindsAssemblyDrop(t *testing.T) {
	got := Diagnose(refundRun(policy, faq), Ref(policy))
	if !strings.HasPrefix(got, "assembly:") {
		t.Fatalf("got %q, want assembly boundary", got)
	}
}

func TestDiagnoseEachBoundary(t *testing.T) {
	p := Ref(policy)
	cases := map[string]Trace{
		"authorization:":  drop(refundRun(policy, faq), "authorize", "eligible", p),
		"retrieval:":      drop(refundRun(policy, faq), "retrieve", "candidates", p),
		"transformation:": drop(refundRun(policy, faq), "transform", "outputs", p),
	}
	for want, tr := range cases {
		if got := Diagnose(tr, p); !strings.HasPrefix(got, want) {
			t.Errorf("got %q, want prefix %q", got, want)
		}
	}
}

func TestStaleVersionIsARetrievalFailure(t *testing.T) {
	old := policy
	old.Version = "v6"
	tr := refundRun(policy, faq)
	// Retrieval returned v6, not the authoritative v7.
	for i, s := range tr.Spans {
		if s.Name == "retrieve" {
			tr.Spans[i].Attrs = map[string][]string{"candidates": {Ref(faq), Ref(old)}}
		}
	}
	if got := Diagnose(tr, Ref(policy)); !strings.HasPrefix(got, "retrieval:") {
		t.Fatalf("got %q, want retrieval boundary", got)
	}
}

func TestAllBoundariesPassPointsToReplay(t *testing.T) {
	tr := refundRun(policy, faq)
	p := Ref(policy)
	for i, s := range tr.Spans {
		switch s.Name {
		case "assemble":
			tr.Spans[i].Attrs = map[string][]string{"admitted": {Ref(faq), p}}
		case "validate":
			tr.Spans[i].Attrs = map[string][]string{"checked_against": {Ref(faq), p}}
		}
	}
	if got := Diagnose(tr, p); !strings.Contains(got, "replay") {
		t.Fatalf("got %q, want replay suggestion", got)
	}
}

func TestUnsampledRunIsUnknownNotAbsent(t *testing.T) {
	tr := Trace{RunID: "run-43", Sampled: false}
	if got := Diagnose(tr, Ref(policy)); !strings.HasPrefix(got, "unknown:") {
		t.Fatalf("got %q, want unknown", got)
	}
}

func TestTraceHoldsReferencesNotContent(t *testing.T) {
	for _, s := range refundRun(policy, faq).Spans {
		for _, vals := range s.Attrs {
			for _, v := range vals {
				if strings.Contains(v, policy.Body) || strings.Contains(v, faq.Body) {
					t.Fatalf("span %s attribute carries document body: %q", s.Name, v)
				}
			}
		}
	}
}
