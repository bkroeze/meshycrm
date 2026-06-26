package app

import (
	"context"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
	md "github.com/bkroeze/meshycrm/internal/importer/markdown"
	"github.com/bkroeze/meshycrm/internal/storage/sqlite"
)

func TestAcceptDraftCreatesCanonicalRecordsAndEditsName(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	application := New(store)
	application.Now = func() time.Time { return time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC) }
	content, err := os.ReadFile("../../testdata/markdown/teammate.md")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := md.DraftFromMarkdown("teammate.md", content, application.Now())
	if err != nil {
		t.Fatal(err)
	}
	draft, err = application.SaveDraft(ctx, draft)
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := application.AcceptDraft(ctx, draft.ID, DraftEdits{FirstContactName: "Ada Byron"})
	if err != nil {
		t.Fatal(err)
	}
	if accepted.Draft.Status != core.DraftAccepted {
		t.Fatalf("status = %s", accepted.Draft.Status)
	}
	if _, err := store.FindContactByName(ctx, "Ada Byron", core.AccessProfessional); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindContactByName(ctx, "Analytical Engines", core.AccessProfessional); err != nil {
		t.Fatal(err)
	}
	noop, err := application.AcceptDraft(ctx, draft.ID, DraftEdits{})
	if err != nil {
		t.Fatal(err)
	}
	if !noop.Noop {
		t.Fatal("accepting an accepted draft should be an idempotent no-op")
	}
}

func TestSavePrivateDraftRequiresProtectionProvider(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	application := New(store)
	content, err := os.ReadFile("../../testdata/markdown/private.md")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := md.DraftFromMarkdown("private.md", content, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	_, err = application.SaveDraft(ctx, draft)
	if !errors.Is(err, core.ErrProtectionProviderRequired) {
		t.Fatalf("expected provider error, got %v", err)
	}
	if _, err := store.FindContactByName(ctx, "Private Contact", core.AccessProfessional); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("private draft should not partially accept contact, got %v", err)
	}
}

func TestAcceptedDraftCannotBeRejected(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	application := New(store)
	draft, err := application.SaveDraft(ctx, core.ImportDraft{
		ID:          "draft_accept_reject",
		SourcePath:  "inline.md",
		SourceTitle: "Ada",
		RawMarkdown: "# Ada",
		Status:      core.DraftPending,
		Candidates: []core.DraftCandidate{{
			ID:          "cand_1",
			Kind:        core.CandidateContact,
			ContactKind: core.ContactPerson,
			ContactName: "Ada",
			Access:      core.AccessProfessional,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.AcceptDraft(ctx, draft.ID, DraftEdits{}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := application.RejectDraft(ctx, draft.ID); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("accepted draft rejection should be invalid, got %v", err)
	}
	reloaded, err := store.GetDraft(ctx, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Status != core.DraftAccepted {
		t.Fatalf("status changed after reject attempt: %s", reloaded.Status)
	}
}

func TestRepeatedImportAcceptanceUpsertsCanonicalFacts(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	application := New(store)
	application.Now = func() time.Time { return time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC) }
	content, err := os.ReadFile("../../testdata/markdown/teammate.md")
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		draft, err := md.DraftFromMarkdown("teammate.md", content, application.Now())
		if err != nil {
			t.Fatal(err)
		}
		draft, err = application.SaveDraft(ctx, draft)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := application.AcceptDraft(ctx, draft.ID, DraftEdits{}); err != nil {
			t.Fatal(err)
		}
	}

	contacts, err := store.ListContacts(ctx, core.ContactFilter{Policy: core.DefaultPolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(contacts) != 2 {
		t.Fatalf("contacts = %d, want 2", len(contacts))
	}
	ada, err := store.FindContactByName(ctx, "Ada Lovelace", core.AccessProfessional)
	if err != nil {
		t.Fatal(err)
	}
	notes, err := store.ListNotes(ctx, ada.ID, core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 {
		t.Fatalf("notes = %d, want 1", len(notes))
	}
	relationships, err := store.ListRelationships(ctx, ada.ID, core.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if len(relationships) != 1 {
		t.Fatalf("relationships = %d, want 1", len(relationships))
	}
	dates, err := store.ListDates(ctx, core.DateFilter{Policy: core.DefaultPolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 2 {
		t.Fatalf("dates = %d, want 2", len(dates))
	}
}

func TestPrivateAcceptedRecordIDUsesKeyedMaterial(t *testing.T) {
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
	application := New(store)

	draft := core.ImportDraft{
		SourcePath:  "private-sensitive-path.md",
		SourceTitle: "Private Sensitive H1",
		RawMarkdown: "# Private Sensitive H1\n\nSensitive note body",
		Private:     true,
		Status:      core.DraftPending,
		Candidates: []core.DraftCandidate{{
			Kind:          core.CandidateNote,
			ContactKind:   core.ContactPerson,
			ContactName:   "Private Ada",
			Title:         "Private Sensitive H1",
			Body:          "Sensitive note body",
			Private:       true,
			Access:        core.AccessPrivate,
			SourceExcerpt: "Sensitive note body",
		}},
	}
	firstDraft, err := application.SaveDraft(ctx, draft)
	if err != nil {
		t.Fatal(err)
	}
	firstAccepted, err := application.AcceptDraft(ctx, firstDraft.ID, DraftEdits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(firstAccepted.Notes) != 1 {
		t.Fatalf("accepted notes = %#v", firstAccepted.Notes)
	}
	plainID := legacyAcceptedRecordID("note", firstDraft, firstDraft.Candidates[0], firstAccepted.Notes[0].ContactID)
	if firstAccepted.Notes[0].ID == plainID {
		t.Fatalf("private accepted ID used unsalted digest: %s", firstAccepted.Notes[0].ID)
	}

	secondDraft, err := application.SaveDraft(ctx, draft)
	if err != nil {
		t.Fatal(err)
	}
	secondAccepted, err := application.AcceptDraft(ctx, secondDraft.ID, DraftEdits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(secondAccepted.Notes) != 1 {
		t.Fatalf("second accepted notes = %#v", secondAccepted.Notes)
	}
	if secondAccepted.Notes[0].ID != firstAccepted.Notes[0].ID {
		t.Fatalf("private accepted ID was not deterministic: %s != %s", secondAccepted.Notes[0].ID, firstAccepted.Notes[0].ID)
	}
}

func TestAcceptDraftKeepsSameNameContactsSeparateByAccessScope(t *testing.T) {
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
	application := New(store)
	privateContact := core.Contact{
		ID:        "contact_private_ada",
		Kind:      core.ContactPerson,
		Name:      "Ada",
		Access:    core.AccessPrivate,
		CreatedAt: time.Now(),
	}
	if err := store.SaveContact(ctx, privateContact); err != nil {
		t.Fatal(err)
	}
	draft, err := application.SaveDraft(ctx, core.ImportDraft{
		ID:          "draft_professional_ada",
		SourcePath:  "ada.md",
		SourceTitle: "Ada",
		RawMarkdown: "# Ada",
		Status:      core.DraftPending,
		Candidates: []core.DraftCandidate{{
			ID:          "cand_professional_ada",
			Kind:        core.CandidateContact,
			ContactKind: core.ContactPerson,
			ContactName: "Ada",
			Access:      core.AccessProfessional,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := application.AcceptDraft(ctx, draft.ID, DraftEdits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(accepted.Contacts) != 1 {
		t.Fatalf("accepted contacts = %#v", accepted.Contacts)
	}
	if accepted.Contacts[0].ID == privateContact.ID {
		t.Fatal("professional candidate reused private contact identity")
	}
	if accepted.Contacts[0].Access != core.AccessProfessional {
		t.Fatalf("accepted access = %s", accepted.Contacts[0].Access)
	}
	if got, err := store.FindContactByName(ctx, "Ada", core.AccessPrivate); err != nil || got.ID != privateContact.ID {
		t.Fatalf("private contact lookup = %#v, %v", got, err)
	}
	if got, err := store.FindContactByName(ctx, "Ada", core.AccessProfessional); err != nil || got.ID == privateContact.ID {
		t.Fatalf("professional contact lookup = %#v, %v", got, err)
	}
}

func legacyAcceptedRecordID(prefix string, draft core.ImportDraft, candidate core.DraftCandidate, stableParts ...core.ID) core.ID {
	parts := []string{
		prefix,
		draft.SourcePath,
		draft.SourceTitle,
		string(candidate.Kind),
		string(candidate.ContactKind),
		core.NormalizeName(candidate.ContactName),
		string(candidate.RelatedKind),
		core.NormalizeName(candidate.RelatedName),
		string(candidate.RelationshipKind),
		string(candidate.DateKind),
		candidate.DateValue,
		candidate.DateLabel,
		candidate.Title,
		candidate.Body,
		fmt.Sprint(candidate.RecursAnnually),
		string(candidate.Access),
	}
	for _, part := range stableParts {
		parts = append(parts, string(part))
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	encoded := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:10])
	return core.ID(prefix + "_" + strings.ToLower(encoded))
}

func TestPrivateDraftCandidatesInheritPrivateAccess(t *testing.T) {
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
	application := New(store)
	draft, err := application.SaveDraft(ctx, core.ImportDraft{
		ID:          "draft_private_empty_access",
		SourcePath:  "private.md",
		SourceTitle: "Private Source",
		RawMarkdown: "# Private Source",
		Private:     true,
		Status:      core.DraftPending,
		Candidates: []core.DraftCandidate{{
			ID:          "cand_private_empty_access",
			Kind:        core.CandidateContact,
			ContactKind: core.ContactPerson,
			ContactName: "Ada",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if draft.Candidates[0].Access != core.AccessPrivate || !draft.Candidates[0].Private {
		t.Fatalf("candidate did not inherit private access: %#v", draft.Candidates[0])
	}
	accepted, err := application.AcceptDraft(ctx, draft.ID, DraftEdits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(accepted.Contacts) != 1 || accepted.Contacts[0].Access != core.AccessPrivate {
		t.Fatalf("accepted contact did not stay private: %#v", accepted.Contacts)
	}
	if _, err := store.FindContactByName(ctx, "Ada", core.AccessProfessional); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("private draft produced professional contact: %v", err)
	}
}

func TestUncertainCandidateDoesNotCreateDateOnAccept(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	application := New(store)
	content, err := os.ReadFile("../../testdata/markdown/ambiguous.md")
	if err != nil {
		t.Fatal(err)
	}
	draft, err := md.DraftFromMarkdown("ambiguous.md", content, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	draft, err = application.SaveDraft(ctx, draft)
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := application.AcceptDraft(ctx, draft.ID, DraftEdits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(accepted.Dates) != 0 {
		t.Fatalf("uncertain date was accepted: %#v", accepted.Dates)
	}
	if accepted.SkippedUncertain != 1 {
		t.Fatalf("skipped uncertain = %d, want 1", accepted.SkippedUncertain)
	}
	dates, err := store.ListDates(ctx, core.DateFilter{Policy: core.DefaultPolicy()})
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 0 {
		t.Fatalf("stored dates = %#v", dates)
	}
}
