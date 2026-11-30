package main

import (
	"errors"
	"reflect"
	"testing"
)

func seed() *Store {
	s := NewStore()
	s.AddSource(Item{ID: "ticket:18#p4", Tenant: "acme", Purposes: []string{"resolve_support_case"}, Retention: 30, Content: "ticket"})
	s.AddSource(Item{ID: "order:91@v7", Tenant: "acme", Purposes: []string{"resolve_support_case", "billing"}, Retention: 365, Content: "order"})
	return s
}

func TestMultiParentChildIsAtLeastAsRestrictive(t *testing.T) {
	s := seed()
	c, err := s.Derive("ctx-44", "summary", "support-summary-v3", "sum", "ticket:18#p4", "order:91@v7")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.Purposes, []string{"resolve_support_case"}) {
		t.Fatalf("purposes widened: %v", c.Purposes)
	}
	if c.Retention != 30 {
		t.Fatalf("retention = %d, want shortest parent (30)", c.Retention)
	}
	if s.Usable("ctx-44", "acme", "billing") {
		t.Fatal("billing inherited from one parent only; summary must not allow it")
	}
}

func TestMixedTenantsRejected(t *testing.T) {
	s := seed()
	s.AddSource(Item{ID: "ticket:7", Tenant: "globex", Purposes: []string{"resolve_support_case"}, Retention: 30})
	if _, err := s.Derive("bad", "summary", "v3", "x", "ticket:18#p4", "ticket:7"); !errors.Is(err, ErrMixedTenants) {
		t.Fatalf("err = %v, want ErrMixedTenants", err)
	}
	if _, ok := s.items["bad"]; ok {
		t.Fatal("rejected child was stored")
	}
}

func TestDeleteReachesGrandchildren(t *testing.T) {
	s := seed()
	s.Derive("ctx-44", "summary", "v3", "sum", "ticket:18#p4", "order:91@v7")
	s.Derive("ctx-45", "fact", "v1", "fact", "ctx-44")
	got := s.Delete("ticket:18#p4")
	if !reflect.DeepEqual(got, []string{"ctx-44", "ctx-45"}) {
		t.Fatalf("tombstoned %v, want both descendants", got)
	}
	for _, id := range got {
		if s.Usable(id, "acme", "resolve_support_case") || s.items[id].Content != "" {
			t.Fatalf("%s still usable or still holds content", id)
		}
	}
	if !s.Usable("order:91@v7", "acme", "billing") {
		t.Fatal("unrelated parent should survive")
	}
	if _, err := s.Derive("ctx-46", "summary", "v3", "x", "ctx-44"); err == nil {
		t.Fatal("deriving from a tombstoned item should fail")
	}
}

func TestAuditSeesLineageNotContent(t *testing.T) {
	s := seed()
	s.Derive("ctx-44", "summary", "support-summary-v3", "secret summary", "ticket:18#p4", "order:91@v7")
	v, ok := s.Audit("ctx-44")
	if !ok || v.Transform != "support-summary-v3" || len(v.Parents) != 2 {
		t.Fatalf("audit view missing lineage: %+v", v)
	}
	if reflect.TypeOf(v).NumField() != 5 {
		t.Fatal("AuditView gained a field; check it does not expose content")
	}
}
