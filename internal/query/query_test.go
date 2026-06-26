package query

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/storage/sqlite"
)

func TestSearchOmitsPrivateNotesWithoutPrivateScope(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + "/meshycrm.sqlite"
	store, err := sqlite.Open(ctx, path, provider)
	if err != nil {
		t.Fatal(err)
	}
	contact := core.Contact{ID: "contact_1", Kind: core.ContactPerson, Name: "Ada", Access: core.AccessProfessional, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveNote(ctx, core.Note{ID: "note_public", ContactID: contact.ID, Title: "Public", Body: "public body", Access: core.AccessProfessional, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveNote(ctx, core.Note{ID: "note_private", ContactID: contact.ID, Title: "Private", Body: "secret body", Private: true, Access: core.AccessPrivate, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	withoutProvider, err := sqlite.Open(ctx, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer withoutProvider.Close()
	results, err := New(withoutProvider).SearchContacts(ctx, "Ada", core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %d", len(results))
	}
	if len(results[0].Notes) != 1 || results[0].Notes[0].Body != "public body" {
		t.Fatalf("private note leaked or public note missing: %#v", results[0].Notes)
	}
}

func TestSearchMatchesPermittedNoteBody(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	contact := core.Contact{ID: "contact_1", Kind: core.ContactPerson, Name: "Ada", Access: core.AccessProfessional, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveNote(ctx, core.Note{ID: "note_1", ContactID: contact.ID, Title: "Context", Body: "met at analytical engines", Access: core.AccessProfessional, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	results, err := New(store).SearchContacts(ctx, "analytical", core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Contact.ID != contact.ID {
		t.Fatalf("note-only search did not match contact: %#v", results)
	}
}

func TestUpcomingIncludesRecurringDatesInRange(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	contact := core.Contact{ID: "contact_1", Kind: core.ContactPerson, Name: "Ada", Access: core.AccessProfessional, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	birthday, _ := core.ParseDateOnly("1815-12-10")
	if err := store.SaveDate(ctx, core.ImportantDate{ID: "date_bday", ContactID: contact.ID, Kind: core.DateBirthday, Label: "Birthday", Date: birthday, RecursAnnually: true, Access: core.AccessProfessional, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	from, _ := core.ParseDateOnly("2026-12-01")
	to, _ := core.ParseDateOnly("2026-12-31")
	results, err := New(store).Upcoming(ctx, from, to, core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || core.DateOnly(results[0].OccursOn) != "2026-12-10" {
		t.Fatalf("unexpected upcoming results: %#v", results)
	}
}

func TestUpcomingReturnsEveryRecurringOccurrenceInRange(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	contact := core.Contact{ID: "contact_1", Kind: core.ContactPerson, Name: "Ada", Access: core.AccessProfessional, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	birthday, _ := core.ParseDateOnly("1815-12-10")
	if err := store.SaveDate(ctx, core.ImportantDate{ID: "date_bday", ContactID: contact.ID, Kind: core.DateBirthday, Label: "Birthday", Date: birthday, RecursAnnually: true, Access: core.AccessProfessional, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	from, _ := core.ParseDateOnly("2026-01-01")
	to, _ := core.ParseDateOnly("2027-12-31")
	results, err := New(store).Upcoming(ctx, from, to, core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || core.DateOnly(results[0].OccursOn) != "2026-12-10" || core.DateOnly(results[1].OccursOn) != "2027-12-10" {
		t.Fatalf("unexpected recurring results: %#v", results)
	}
}

func TestUpcomingOmitsPrivateContactsAndPrivateDates(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", provider)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	publicContact := core.Contact{ID: "contact_public", Kind: core.ContactPerson, Name: "Public", Access: core.AccessProfessional, CreatedAt: time.Now()}
	privateContact := core.Contact{ID: "contact_private", Kind: core.ContactPerson, Name: "Private", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, publicContact); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveContact(ctx, privateContact); err != nil {
		t.Fatal(err)
	}
	when, _ := core.ParseDateOnly("2026-07-01")
	if err := store.SaveDate(ctx, core.ImportantDate{ID: "date_private_contact", ContactID: privateContact.ID, Kind: core.DateFollowUp, Label: "Private contact", Date: when, Access: core.AccessProfessional, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveDate(ctx, core.ImportantDate{ID: "date_private_context", ContactID: publicContact.ID, Kind: core.DateFollowUp, Label: "Private date", Date: when, Access: core.AccessPrivate, PrivateContext: true, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	results, err := New(store).Upcoming(ctx, when, when, core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Fatalf("private dates leaked into default policy: %#v", results)
	}
}

func TestPrivatePolicyRequiresProviderToRevealPrivateNotes(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + "/meshycrm.sqlite"
	store, err := sqlite.Open(ctx, path, provider)
	if err != nil {
		t.Fatal(err)
	}
	contact := core.Contact{ID: "contact_1", Kind: core.ContactPerson, Name: "Ada", Access: core.AccessProfessional, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveNote(ctx, core.Note{ID: "note_private", ContactID: contact.ID, Title: "Private", Body: "secret body", Private: true, Access: core.AccessPrivate, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(ctx, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, err := New(reopened).GetContact(ctx, contact.ID, core.PrivatePolicy()); !errors.Is(err, core.ErrProtectionProviderRequired) {
		t.Fatalf("expected provider error, got %v", err)
	}
}
