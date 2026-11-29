package main

import (
	"errors"
	"fmt"
	"sync"
)

type User struct{ ID, Tenant, Preference string }
type Session struct{ ID, UserID, Tenant, SelectedReport string }
type Workflow struct {
	ID, UserID, Tenant, ReportVersion, OperationKey, State, Receipt string
	Version                                                         int
}
type Store struct {
	mu        sync.Mutex
	users     map[string]User
	sessions  map[string]Session
	workflows map[string]Workflow
}

func fixture() *Store {
	return &Store{users: map[string]User{"user-a": {ID: "user-a", Tenant: "tenant-a", Preference: "concise"}},
		sessions:  map[string]Session{"session-a": {ID: "session-a", UserID: "user-a", Tenant: "tenant-a", SelectedReport: "report-v1"}},
		workflows: map[string]Workflow{"execution-a": {ID: "execution-a", UserID: "user-a", Tenant: "tenant-a", ReportVersion: "report-v1", OperationKey: "submit-a", State: "approved", Version: 1}}}
}
func allowed(current, next Workflow) bool {
	// An approval never migrates to a different artifact, principal, or operation.
	if current.ID != next.ID || current.UserID != next.UserID || current.Tenant != next.Tenant || current.ReportVersion != next.ReportVersion || current.OperationKey != next.OperationKey {
		return false
	}
	if current.State == "approved" && next.State == "submitting" {
		return next.Receipt == ""
	}
	if current.State == "submitting" && next.State == "submitted" {
		return next.Receipt != ""
	}
	return false
}
func (s *Store) advance(next Workflow, expected int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.workflows[next.ID]
	if !ok {
		return errors.New("unknown workflow")
	}
	// A stale worker must reload; it cannot overwrite newer progress.
	if current.Version != expected {
		return errors.New("checkpoint conflict")
	}
	if current.State == "submitted" || !allowed(current, next) {
		return errors.New("invalid transition")
	}
	next.Version = current.Version + 1
	s.workflows[next.ID] = next
	return nil
}
func (s *Store) checkpoint(id string) Workflow {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.workflows[id]
}
func (s *Store) expire(id string) { s.mu.Lock(); defer s.mu.Unlock(); delete(s.sessions, id) }
func main() {
	s := fixture()
	w := s.checkpoint("execution-a")
	w.State = "submitting"
	if err := s.advance(w, w.Version); err != nil {
		panic(err)
	}
	w = s.checkpoint(w.ID)
	w.State = "submitted"
	w.Receipt = "receipt-a"
	if err := s.advance(w, w.Version); err != nil {
		panic(err)
	}
	s.expire("session-a")
	fmt.Printf("session expired; workflow=%s receipt=%s\n", s.checkpoint(w.ID).State, s.checkpoint(w.ID).Receipt)
}
