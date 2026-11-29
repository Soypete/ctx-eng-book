package main

import "testing"

func TestSessionExpiryPreservesReceipt(t *testing.T) {
	s := fixture()
	w := s.checkpoint("execution-a")
	w.State = "submitting"
	if err := s.advance(w, 1); err != nil {
		t.Fatal(err)
	}
	w = s.checkpoint(w.ID)
	w.State = "submitted"
	w.Receipt = "receipt"
	if err := s.advance(w, 2); err != nil {
		t.Fatal(err)
	}
	s.expire("session-a")
	if len(s.sessions) != 0 || s.checkpoint(w.ID).Receipt != "receipt" || s.users["user-a"].Preference != "concise" {
		t.Fatal("state lifetimes collapsed")
	}
	w = s.checkpoint(w.ID)
	w.State = "submitting"
	if s.advance(w, 3) == nil {
		t.Fatal("terminal workflow reopened")
	}
}
func TestStaleWorker(t *testing.T) {
	s := fixture()
	a := s.checkpoint("execution-a")
	b := a
	a.State = "submitting"
	b.State = "submitting"
	if err := s.advance(a, 1); err != nil {
		t.Fatal(err)
	}
	if s.advance(b, 1) == nil {
		t.Fatal("stale update accepted")
	}
}
func TestApprovalBoundToReport(t *testing.T) {
	s := fixture()
	w := s.checkpoint("execution-a")
	w.State = "submitting"
	w.ReportVersion = "report-v2"
	if s.advance(w, 1) == nil {
		t.Fatal("changed report accepted")
	}
}
func TestReceiptRequired(t *testing.T) {
	s := fixture()
	w := s.checkpoint("execution-a")
	w.State = "submitting"
	if err := s.advance(w, 1); err != nil {
		t.Fatal(err)
	}
	w = s.checkpoint(w.ID)
	w.State = "submitted"
	if s.advance(w, 2) == nil {
		t.Fatal("missing receipt accepted")
	}
}
