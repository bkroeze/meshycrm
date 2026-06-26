package app

import (
	"context"
	"errors"
	"os"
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
	if _, err := store.FindContactByName(ctx, "Ada Byron"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindContactByName(ctx, "Analytical Engines"); err != nil {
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
	if _, err := store.FindContactByName(ctx, "Private Contact"); !errors.Is(err, core.ErrNotFound) {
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
	ada, err := store.FindContactByName(ctx, "Ada Lovelace")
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
