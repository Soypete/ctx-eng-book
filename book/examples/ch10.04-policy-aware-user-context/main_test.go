package main

import "testing"

func address() FieldPolicy {
	return FieldPolicy{
		Purposes: map[string][]Use{"shipment_support": {UseInContext}},
		Consent:  true,
		Version:  "v7",
	}
}

var support = Binding{"agent-17", "acme", "shipment_support", "v7"}

func TestSamePermissionDifferentPurpose(t *testing.T) {
	if !Decide(support, address(), UseInContext).Allow {
		t.Fatal("address should be usable to resolve a shipment")
	}
	mkt := support
	mkt.Purpose = "marketing"
	if Decide(mkt, address(), UseInContext).Allow {
		t.Fatal("address read for support must not be reused for marketing")
	}
}

func TestInvocationUseIsNotRetention(t *testing.T) {
	if Decide(support, address(), UsePersist).Allow {
		t.Fatal("permitted in context does not mean permitted in memory")
	}
	if Decide(support, address(), UseInfer).Allow {
		t.Fatal("permitted in context does not mean permitted to derive new state")
	}
}

func TestRevokedConsentAndStalePolicyDeny(t *testing.T) {
	p := address()
	p.Consent = false
	if Decide(support, p, UseInContext).Allow {
		t.Fatal("revoked policy basis must deny")
	}
	old := support
	old.PolicyVersion = "v6"
	if Decide(old, address(), UseInContext).Allow {
		t.Fatal("a request bound to an old policy version must deny")
	}
}

func TestUnsupportedEnforcementStops(t *testing.T) {
	pol := map[string]FieldPolicy{"shipping_address": address()}
	items := []Item{{"shipping_address", "123 Example Ln", Unsupported}}
	got, _, err := Assemble(support, pol, items)
	if err == nil || got != nil {
		t.Fatalf("unsupported restriction must fail closed, got %v, %v", got, err)
	}
}

func TestAssembleDropsWithReason(t *testing.T) {
	pol := map[string]FieldPolicy{"shipping_address": address()}
	items := []Item{
		{"shipping_address", "123 Example Ln", Enforced},
		{"household_income_guess", "high", Enforced},
	}
	got, dropped, err := Assemble(support, pol, items)
	if err != nil || len(got) != 1 || got[0].Field != "shipping_address" {
		t.Fatalf("want only the address, got %v err %v", got, err)
	}
	if len(dropped) != 1 {
		t.Fatalf("want one dropped field with a reason, got %v", dropped)
	}
}
