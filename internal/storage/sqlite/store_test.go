package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
	md "github.com/bkroeze/meshycrm/internal/importer/markdown"
)

func TestStorePersistsCanonicalRecordsWithProtection(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("test-passphrase")
	if err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + "/meshycrm.sqlite"
	store, err := Open(ctx, path, provider)
	if err != nil {
		t.Fatal(err)
	}
	person := core.Contact{ID: "contact_person", Kind: core.ContactPerson, Name: "Ada Lovelace", Access: core.AccessProfessional, CreatedAt: time.Now()}
	service := core.Contact{ID: "contact_service", Kind: core.ContactService, Name: "Miniswar", Access: core.AccessProfessional, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, person); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveContact(ctx, service); err != nil {
		t.Fatal(err)
	}
	note := core.Note{ID: "note_private", ContactID: person.ID, Title: "Config", Body: "secret body", Private: true, Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveNote(ctx, note); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveRelationship(ctx, core.Relationship{ID: "rel_1", FromContactID: service.ID, ToContactID: person.ID, Kind: core.RelationshipAuthorship, Access: core.AccessProfessional, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	when, _ := core.ParseDateOnly("2026-08-15")
	if err := store.SaveDate(ctx, core.ImportantDate{ID: "date_1", ContactID: service.ID, Kind: core.DateRenewal, Label: "Renewal", Date: when, Access: core.AccessProfessional, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	var rawBody string
	if err := store.db.QueryRowContext(ctx, `SELECT body FROM notes WHERE id = ?`, note.ID).Scan(&rawBody); err != nil {
		t.Fatal(err)
	}
	if rawBody == "secret body" {
		t.Fatal("private note was stored without passing through protection provider")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(ctx, path, provider)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	notes, err := reopened.ListNotes(ctx, person.ID, core.PrivatePolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Body != "secret body" {
		t.Fatalf("private note did not round trip: %#v", notes)
	}
	relationships, err := reopened.ListRelationships(ctx, service.ID, core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(relationships) != 1 {
		t.Fatalf("relationships = %d", len(relationships))
	}
	dates, err := reopened.ListDates(ctx, core.DateFilter{Policy: core.DefaultPolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 1 || dates[0].Provenance.SourcePath != "" {
		t.Fatalf("unexpected dates: %#v", dates)
	}
}

func TestPrivateNoteFailsWithoutProtectionAndRollsBackTransaction(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	err = store.WithTx(ctx, func(repo core.Repository) error {
		contact := core.Contact{ID: "contact_private", Kind: core.ContactPerson, Name: "Private Contact", Access: core.AccessProfessional, CreatedAt: time.Now()}
		if err := repo.SaveContact(ctx, contact); err != nil {
			return err
		}
		return repo.SaveNote(ctx, core.Note{ID: "note_private", ContactID: contact.ID, Title: "Private", Body: "secret", Private: true, Access: core.AccessPrivate, CreatedAt: time.Now()})
	})
	if !errors.Is(err, core.ErrProtectionProviderRequired) {
		t.Fatalf("expected protection provider error, got %v", err)
	}
	if _, err := store.FindContactByName(ctx, "Private Contact", core.AccessProfessional); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("transaction should have rolled back contact, got %v", err)
	}
}

func TestPrivateProvenanceExcerptsAreStoredProtected(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, t.TempDir()+"/meshycrm.sqlite", provider)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	contact := core.Contact{ID: "contact_private", Kind: core.ContactPerson, Name: "Private Contact", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	secretExcerpt := "Private note body from source"
	if err := store.SaveNote(ctx, core.Note{
		ID:        "note_private_excerpt",
		ContactID: contact.ID,
		Title:     "Private",
		Body:      "secret body",
		Private:   true,
		Access:    core.AccessPrivate,
		Provenance: core.Provenance{
			SourceExcerpt: secretExcerpt,
		},
		CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveRelationship(ctx, core.Relationship{
		ID:            "rel_private_excerpt",
		FromContactID: contact.ID,
		ToContactID:   contact.ID,
		Kind:          core.RelationshipReference,
		Summary:       secretExcerpt,
		Access:        core.AccessPrivate,
		Provenance:    core.Provenance{SourceExcerpt: secretExcerpt},
		CreatedAt:     time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	when, _ := core.ParseDateOnly("2026-07-01")
	if err := store.SaveDate(ctx, core.ImportantDate{
		ID:             "date_private_excerpt",
		ContactID:      contact.ID,
		Kind:           core.DateFollowUp,
		Label:          "Follow-up",
		Date:           when,
		Access:         core.AccessPrivate,
		PrivateContext: true,
		Provenance:     core.Provenance{SourceExcerpt: secretExcerpt},
		CreatedAt:      time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		`SELECT source_excerpt FROM notes WHERE id = 'note_private_excerpt'`,
		`SELECT summary FROM relationships WHERE id = 'rel_private_excerpt'`,
		`SELECT source_excerpt FROM relationships WHERE id = 'rel_private_excerpt'`,
		`SELECT source_excerpt FROM important_dates WHERE id = 'date_private_excerpt'`,
	} {
		var raw string
		if err := store.db.QueryRowContext(ctx, query).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(raw, secretExcerpt) {
			t.Fatalf("private provenance excerpt stored in plaintext: %q", raw)
		}
	}
	notes, err := store.ListNotes(ctx, contact.ID, core.PrivatePolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Provenance.SourceExcerpt != secretExcerpt {
		t.Fatalf("note provenance did not reveal: %#v", notes)
	}
	relationships, err := store.ListRelationships(ctx, contact.ID, core.PrivatePolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(relationships) != 1 || relationships[0].Provenance.SourceExcerpt != secretExcerpt {
		t.Fatalf("relationship provenance did not reveal: %#v", relationships)
	}
	if relationships[0].Summary != secretExcerpt {
		t.Fatalf("relationship summary did not reveal: %#v", relationships)
	}
	dates, err := store.ListDates(ctx, core.DateFilter{Policy: core.PrivatePolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 1 || dates[0].Provenance.SourceExcerpt != secretExcerpt {
		t.Fatalf("date provenance did not reveal: %#v", dates)
	}
}

func TestPrivateProvenancePrefixPlaintextCannotForgeProtection(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, t.TempDir()+"/meshycrm.sqlite", provider)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	contact := core.Contact{ID: "contact_private", Kind: core.ContactPerson, Name: "Private Contact", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	secretExcerpt := "protected:plaintext source excerpt"
	if err := store.SaveNote(ctx, core.Note{
		ID:        "note_prefix_excerpt",
		ContactID: contact.ID,
		Title:     "Private",
		Body:      "secret body",
		Private:   true,
		Access:    core.AccessPrivate,
		Provenance: core.Provenance{
			SourceExcerpt: secretExcerpt,
		},
		CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	var raw string
	if err := store.db.QueryRowContext(ctx, `SELECT source_excerpt FROM notes WHERE id = 'note_prefix_excerpt'`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if raw == secretExcerpt || strings.Contains(raw, "plaintext source excerpt") {
		t.Fatalf("prefix-shaped private excerpt stored without protection: %q", raw)
	}
	notes, err := store.ListNotes(ctx, contact.ID, core.PrivatePolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Provenance.SourceExcerpt != secretExcerpt {
		t.Fatalf("prefix-shaped private excerpt did not reveal: %#v", notes)
	}
}

func TestAccessPrivateNoteBodyIsStoredProtectedWithoutPrivateFlag(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, t.TempDir()+"/meshycrm.sqlite", provider)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	contact := core.Contact{ID: "contact_private", Kind: core.ContactPerson, Name: "Private Contact", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	note := core.Note{ID: "note_access_private", ContactID: contact.ID, Title: "Private", Body: "secret access-private body", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveNote(ctx, note); err != nil {
		t.Fatal(err)
	}
	var raw string
	if err := store.db.QueryRowContext(ctx, `SELECT body FROM notes WHERE id = ?`, note.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if raw == note.Body || strings.Contains(raw, note.Body) {
		t.Fatalf("access-private note body stored in plaintext: %q", raw)
	}
	notes, err := store.ListNotes(ctx, contact.ID, core.PrivatePolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Body != note.Body {
		t.Fatalf("access-private note body did not reveal: %#v", notes)
	}
}

func TestPrivateDraftIsStoredProtected(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, t.TempDir()+"/meshycrm.sqlite", provider)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	content, err := os.ReadFile("../../../testdata/markdown/private.md")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := md.DraftFromMarkdown("private.md", content, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveDraft(ctx, draft); err != nil {
		t.Fatal(err)
	}
	var raw, candidates string
	if err := store.db.QueryRowContext(ctx, `SELECT raw_markdown, candidates_json FROM drafts WHERE id = ?`, draft.ID).Scan(&raw, &candidates); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(raw, "Private note body") || strings.Contains(candidates, "Private note body") {
		t.Fatalf("private draft content stored in plaintext: raw=%q candidates=%q", raw, candidates)
	}
	revealed, err := store.GetDraft(ctx, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(revealed.RawMarkdown, "Private note body") {
		t.Fatalf("private draft did not reveal with provider: %q", revealed.RawMarkdown)
	}
}

func TestPrivateDraftRequiresProviderOnRead(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + "/meshycrm.sqlite"
	store, err := Open(ctx, path, provider)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile("../../../testdata/markdown/private.md")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := md.DraftFromMarkdown("private.md", content, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveDraft(ctx, draft); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, err := reopened.GetDraft(ctx, draft.ID); !errors.Is(err, core.ErrProtectionProviderRequired) {
		t.Fatalf("expected provider error, got %v", err)
	}
}

func TestApplyMigrationsRollsBackFailedMigration(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	err = store.applyMigrations(ctx, []migration{{
		name: "999_bad.sql",
		body: `CREATE TABLE transient_migration_table (id INTEGER); SELECT * FROM missing_migration_table;`,
	}})
	if err == nil {
		t.Fatal("expected migration error")
	}
	var name string
	err = store.db.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'transient_migration_table'`).Scan(&name)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("failed migration left transient table behind: name=%q err=%v", name, err)
	}
	err = store.db.QueryRowContext(ctx, `SELECT name FROM schema_migrations WHERE name = '999_bad.sql'`).Scan(&name)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("failed migration was marked applied: name=%q err=%v", name, err)
	}
}
