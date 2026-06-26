package core

import (
	"context"
	"errors"
	"testing"
)

func TestPolicyFiltersPrivateScope(t *testing.T) {
	public := DefaultPolicy()
	if !public.Allows(AccessProfessional, false) {
		t.Fatal("default policy should allow professional context")
	}
	if public.Allows(AccessPrivate, true) {
		t.Fatal("default policy must not allow private note context")
	}
	if !PrivatePolicy().Allows(AccessPrivate, true) {
		t.Fatal("private policy should allow private context")
	}
}

func TestPassphraseProtectionRoundTrip(t *testing.T) {
	provider, err := NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	protected, err := provider.Protect(context.Background(), "private body")
	if err != nil {
		t.Fatal(err)
	}
	if protected == "private body" {
		t.Fatal("protected payload should not equal plaintext")
	}
	revealed, err := provider.Reveal(context.Background(), protected)
	if err != nil {
		t.Fatal(err)
	}
	if revealed != "private body" {
		t.Fatalf("revealed = %q", revealed)
	}
}

func TestContactValidation(t *testing.T) {
	err := (Contact{ID: "contact_1", Kind: ContactPerson, Name: "Ada", Access: AccessProfessional}).Validate()
	if err != nil {
		t.Fatal(err)
	}
	err = (Contact{ID: "contact_1", Kind: "unknown", Name: "Ada", Access: AccessProfessional}).Validate()
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected invalid error, got %v", err)
	}
}
