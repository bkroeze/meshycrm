package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bkroeze/meshycrm/internal/app"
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

func TestPrivateAcceptedSourceMetadataIsStoredProtected(t *testing.T) {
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
	contact := core.Contact{ID: "contact_private_metadata", Kind: core.ContactPerson, Name: "Private Metadata", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	sourcePath := "private/source.md"
	sourceAnchor := "Private Source Title"
	sourceExcerpt := "Private source excerpt"
	if err := store.SaveNote(ctx, core.Note{
		ID:        "note_private_metadata",
		ContactID: contact.ID,
		Title:     "Private",
		Body:      "secret body",
		Private:   true,
		Access:    core.AccessPrivate,
		Provenance: core.Provenance{
			SourcePath:    sourcePath,
			SourceAnchor:  sourceAnchor,
			SourceExcerpt: sourceExcerpt,
		},
		CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveRelationship(ctx, core.Relationship{
		ID:            "rel_private_metadata",
		FromContactID: contact.ID,
		ToContactID:   contact.ID,
		Kind:          core.RelationshipReference,
		Access:        core.AccessPrivate,
		Provenance: core.Provenance{
			SourcePath:    sourcePath,
			SourceAnchor:  sourceAnchor,
			SourceExcerpt: sourceExcerpt,
		},
		CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	when, _ := core.ParseDateOnly("2026-07-01")
	if err := store.SaveDate(ctx, core.ImportantDate{
		ID:               "date_private_metadata",
		ContactID:        contact.ID,
		Kind:             core.DateFollowUp,
		Label:            "Follow-up",
		Date:             when,
		Access:           core.AccessPrivate,
		PrivateContext:   true,
		ContextNoteTitle: sourceAnchor,
		Provenance: core.Provenance{
			SourcePath:    sourcePath,
			SourceAnchor:  sourceAnchor,
			SourceExcerpt: sourceExcerpt,
		},
		CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		`SELECT source_path || source_anchor || source_excerpt FROM notes WHERE id = 'note_private_metadata'`,
		`SELECT source_path || source_anchor || source_excerpt FROM relationships WHERE id = 'rel_private_metadata'`,
		`SELECT context_note_title || source_path || source_anchor || source_excerpt FROM important_dates WHERE id = 'date_private_metadata'`,
	} {
		var raw string
		if err := store.db.QueryRowContext(ctx, query).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{sourcePath, sourceAnchor, sourceExcerpt} {
			if strings.Contains(raw, secret) {
				t.Fatalf("private source metadata stored in plaintext: %q", raw)
			}
		}
	}
	notes, err := store.ListNotes(ctx, contact.ID, core.PrivatePolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Provenance.SourcePath != sourcePath || notes[0].Provenance.SourceAnchor != sourceAnchor || notes[0].Provenance.SourceExcerpt != sourceExcerpt {
		t.Fatalf("note provenance did not reveal: %#v", notes)
	}
	relationships, err := store.ListRelationships(ctx, contact.ID, core.PrivatePolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(relationships) != 1 || relationships[0].Provenance.SourcePath != sourcePath || relationships[0].Provenance.SourceAnchor != sourceAnchor || relationships[0].Provenance.SourceExcerpt != sourceExcerpt {
		t.Fatalf("relationship provenance did not reveal: %#v", relationships)
	}
	dates, err := store.ListDates(ctx, core.DateFilter{Policy: core.PrivatePolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 1 || dates[0].ContextNoteTitle != sourceAnchor || dates[0].Provenance.SourcePath != sourcePath || dates[0].Provenance.SourceAnchor != sourceAnchor || dates[0].Provenance.SourceExcerpt != sourceExcerpt {
		t.Fatalf("date provenance did not reveal: %#v", dates)
	}
}

func TestPrivateAcceptedMarkdownNoteTitleIsStoredProtected(t *testing.T) {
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
	application := app.New(store)
	application.Now = func() time.Time { return time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC) }
	draft, err := md.DraftFromMarkdown("private.md", content, application.Now())
	if err != nil {
		t.Fatal(err)
	}
	draft, err = application.SaveDraft(ctx, draft)
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := application.AcceptDraft(ctx, draft.ID, app.DraftEdits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(accepted.Notes) != 1 {
		t.Fatalf("accepted notes = %#v", accepted.Notes)
	}
	var rawTitle string
	if err := store.db.QueryRowContext(ctx, `SELECT title FROM notes WHERE id = ?`, accepted.Notes[0].ID).Scan(&rawTitle); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rawTitle, draft.SourceTitle) || strings.Contains(rawTitle, accepted.Notes[0].Title) {
		t.Fatalf("private markdown note title stored in plaintext: %q", rawTitle)
	}
	notes, err := store.ListNotes(ctx, accepted.Notes[0].ContactID, core.PrivatePolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Title != accepted.Notes[0].Title {
		t.Fatalf("private markdown note title did not reveal: %#v", notes)
	}
}

func TestPrivateContactFieldsAreStoredProtectedAndRedactedWithoutProvider(t *testing.T) {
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
	contact := core.Contact{ID: "contact_private_fields", Kind: core.ContactPerson, Name: "Sensitive Name", Summary: "Sensitive summary", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	var rawName, rawSummary string
	if err := store.db.QueryRowContext(ctx, `SELECT name, summary FROM contacts WHERE id = ?`, contact.ID).Scan(&rawName, &rawSummary); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rawName, contact.Name) || strings.Contains(rawSummary, contact.Summary) {
		t.Fatalf("private contact fields stored in plaintext: name=%q summary=%q", rawName, rawSummary)
	}
	revealed, err := store.ListContacts(ctx, core.ContactFilter{Policy: core.PrivatePolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(revealed) != 1 || revealed[0].Name != contact.Name || revealed[0].Summary != contact.Summary {
		t.Fatalf("private contact fields did not reveal: %#v", revealed)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	redacted, err := reopened.ListContacts(ctx, core.ContactFilter{Policy: core.PrivatePolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(redacted) != 1 || redacted[0].Name == contact.Name || redacted[0].Summary == contact.Summary || redacted[0].Name == "" || redacted[0].Summary == "" {
		t.Fatalf("private contact fields were not redacted without provider: %#v", redacted)
	}
	defaultContacts, err := reopened.ListContacts(ctx, core.ContactFilter{Policy: core.DefaultPolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(defaultContacts) != 0 {
		t.Fatalf("private contact leaked into default policy: %#v", defaultContacts)
	}
}

func TestPrivateContactNameKeyUsesProtectionSecret(t *testing.T) {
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
	contact := core.Contact{ID: "contact_private_lookup", Kind: core.ContactPerson, Name: "Sensitive Name", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	var nameKey string
	if err := store.db.QueryRowContext(ctx, `SELECT name_key FROM contacts WHERE id = ?`, contact.ID).Scan(&nameKey); err != nil {
		t.Fatal(err)
	}
	plain := sha256.Sum256([]byte(strings.ToLower(core.NormalizeName(contact.Name))))
	if nameKey == hex.EncodeToString(plain[:]) {
		t.Fatalf("private name_key used unsalted digest: %q", nameKey)
	}
	if !strings.HasPrefix(nameKey, "private:v1:") {
		t.Fatalf("private name_key did not use protected lookup envelope: %q", nameKey)
	}
	found, err := store.FindContactByName(ctx, contact.Name, core.AccessPrivate)
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != contact.ID || found.Name != contact.Name {
		t.Fatalf("private lookup with configured secret returned %#v", found)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, err := reopened.FindContactByName(ctx, contact.Name, core.AccessPrivate); !errors.Is(err, core.ErrProtectionProviderRequired) {
		t.Fatalf("private lookup without provider error = %v", err)
	}
}

func TestRelationshipsWithDeniedEndpointsAreFiltered(t *testing.T) {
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
	publicContact := core.Contact{ID: "contact_public_endpoint", Kind: core.ContactPerson, Name: "Public Contact", Access: core.AccessProfessional, CreatedAt: time.Now()}
	privateContact := core.Contact{ID: "contact_private_endpoint", Kind: core.ContactPerson, Name: "Private Contact", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, publicContact); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveContact(ctx, privateContact); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveRelationship(ctx, core.Relationship{
		ID:            "rel_private_endpoint",
		FromContactID: publicContact.ID,
		ToContactID:   privateContact.ID,
		Kind:          core.RelationshipReference,
		Access:        core.AccessProfessional,
		CreatedAt:     time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	defaultRelationships, err := store.ListRelationships(ctx, publicContact.ID, core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(defaultRelationships) != 0 {
		t.Fatalf("relationship with private endpoint leaked into default policy: %#v", defaultRelationships)
	}
	privateRelationships, err := store.ListRelationships(ctx, publicContact.ID, core.PrivatePolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(privateRelationships) != 1 {
		t.Fatalf("private policy relationships = %#v", privateRelationships)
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
	var sourcePath, sourceTitle, raw, candidates string
	if err := store.db.QueryRowContext(ctx, `SELECT source_path, source_title, raw_markdown, candidates_json FROM drafts WHERE id = ?`, draft.ID).Scan(&sourcePath, &sourceTitle, &raw, &candidates); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sourcePath, "private.md") || strings.Contains(sourceTitle, draft.SourceTitle) || strings.Contains(raw, "Private note body") || strings.Contains(candidates, "Private note body") {
		t.Fatalf("private draft content stored in plaintext: path=%q title=%q raw=%q candidates=%q", sourcePath, sourceTitle, raw, candidates)
	}
	revealed, err := store.GetDraft(ctx, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if revealed.SourcePath != draft.SourcePath || revealed.SourceTitle != draft.SourceTitle || !strings.Contains(revealed.RawMarkdown, "Private note body") {
		t.Fatalf("private draft did not reveal with provider: %#v", revealed)
	}
	listed, err := store.ListDrafts(ctx, core.DraftFilter{Status: core.DraftPending})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].SourcePath != draft.SourcePath || listed[0].SourceTitle != draft.SourceTitle {
		t.Fatalf("private draft list did not reveal metadata with provider: %#v", listed)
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
	listed, err := reopened.ListDrafts(ctx, core.DraftFilter{Status: core.DraftPending})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 {
		t.Fatalf("drafts = %d", len(listed))
	}
	if listed[0].SourcePath != "" || listed[0].SourceTitle != "" {
		t.Fatalf("private draft metadata leaked without provider: %#v", listed[0])
	}
}

func TestPublicPrefixShapedTextDoesNotRequireProtectionProvider(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	contact := core.Contact{ID: "contact_public", Kind: core.ContactPerson, Name: "Prefix Public", Access: core.AccessProfessional, CreatedAt: time.Now()}
	other := core.Contact{ID: "contact_other", Kind: core.ContactService, Name: "Other", Access: core.AccessProfessional, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveContact(ctx, other); err != nil {
		t.Fatal(err)
	}
	currentPrefixText := "meshycrm-protected:v1:v1:not really protected"
	legacyPrefixText := "protected:not really protected"
	if err := store.SaveNote(ctx, core.Note{
		ID:        "note_prefix_public",
		ContactID: contact.ID,
		Title:     "Public prefix",
		Body:      "body",
		Access:    core.AccessProfessional,
		Provenance: core.Provenance{
			SourceExcerpt: currentPrefixText,
		},
		CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveRelationship(ctx, core.Relationship{
		ID:            "rel_prefix_public",
		FromContactID: contact.ID,
		ToContactID:   other.ID,
		Kind:          core.RelationshipReference,
		Summary:       currentPrefixText,
		Access:        core.AccessProfessional,
		Provenance:    core.Provenance{SourceExcerpt: legacyPrefixText},
		CreatedAt:     time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	when, _ := core.ParseDateOnly("2026-07-01")
	if err := store.SaveDate(ctx, core.ImportantDate{
		ID:        "date_prefix_public",
		ContactID: contact.ID,
		Kind:      core.DateFollowUp,
		Label:     "Follow-up",
		Date:      when,
		Access:    core.AccessProfessional,
		Provenance: core.Provenance{
			SourceExcerpt: legacyPrefixText,
		},
		CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	notes, err := store.ListNotes(ctx, contact.ID, core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].Provenance.SourceExcerpt != currentPrefixText {
		t.Fatalf("public prefix-shaped note excerpt was treated as protected: %#v", notes)
	}
	relationships, err := store.ListRelationships(ctx, contact.ID, core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(relationships) != 1 || relationships[0].Summary != currentPrefixText || relationships[0].Provenance.SourceExcerpt != legacyPrefixText {
		t.Fatalf("public prefix-shaped relationship text was treated as protected: %#v", relationships)
	}
	dates, err := store.ListDates(ctx, core.DateFilter{Policy: core.DefaultPolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 1 || dates[0].Provenance.SourceExcerpt != legacyPrefixText {
		t.Fatalf("public prefix-shaped date excerpt was treated as protected: %#v", dates)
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
