package main

import (
	"strings"
	"testing"
	"time"
)

func TestContractPassesConformingRetrievers(t *testing.T) {
	ix := vectorIndex{latency: 20 * time.Millisecond}
	for _, r := range []Retriever{lexical{latency: 5 * time.Millisecond}, vectorContract{ix}} {
		if v := Contract(r); len(v) != 0 {
			t.Errorf("%s: unexpected violations: %v", r.Name(), v)
		}
	}
}

func TestContractCatchesDropInVector(t *testing.T) {
	v := Contract(vectorDropIn{vectorIndex{latency: 20 * time.Millisecond}})
	want := []string{"outside [0,1]", "outside request scope", "want ErrDeadline"}
	all := strings.Join(v, "\n")
	for _, w := range want {
		if !strings.Contains(all, w) {
			t.Errorf("missing violation %q in:\n%s", w, all)
		}
	}
}

// The failure the post opens with: the drop-in returns an empty, successful
// result on a deadline miss, which reads downstream as "no such policy".
func TestDropInTurnsTimeoutIntoEmptySuccess(t *testing.T) {
	r := vectorDropIn{vectorIndex{latency: 20 * time.Millisecond}}
	got, err := r.Retrieve(Request{Query: "warranty", Budget: time.Millisecond})
	if err != nil || len(got) != 0 {
		t.Fatalf("got %d candidates, err=%v; want 0 and nil (the bug)", len(got), err)
	}
	if _, err := (vectorContract{r.ix}).Retrieve(Request{Query: "warranty", Budget: time.Millisecond}); err != ErrDeadline {
		t.Fatalf("contract adapter err=%v, want ErrDeadline", err)
	}
}
