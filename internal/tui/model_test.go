package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/bkroeze/meshycrm/internal/app"
	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/query"
	"github.com/bkroeze/meshycrm/internal/storage/sqlite"
)

func TestInitialViewShowsEmptyDraftsState(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	view := InitialView(ctx, app.New(store), query.New(store), core.DefaultPolicy())
	if !strings.Contains(view, "No pending drafts") {
		t.Fatalf("unexpected view:\n%s", view)
	}
}

func TestPrivateContactListDoesNotLoadProtectedChildren(t *testing.T) {
	ctx := context.Background()
	path := t.TempDir() + "/meshycrm.sqlite"
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	store, err := sqlite.Open(ctx, path, provider)
	if err != nil {
		t.Fatal(err)
	}
	contact := core.Contact{
		ID:        "contact_private",
		Kind:      core.ContactPerson,
		Name:      "Private Ada",
		Access:    core.AccessPrivate,
		CreatedAt: time.Now(),
	}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveNote(ctx, core.Note{
		ID:        "note_private",
		ContactID: contact.ID,
		Title:     "Private note",
		Body:      "Protected body",
		Private:   true,
		Access:    core.AccessPrivate,
		CreatedAt: time.Now(),
	}); err != nil {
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
	model := NewModel(ctx, app.New(reopened), query.New(reopened), core.PrivatePolicy())
	if model.err != nil {
		t.Fatal(model.err)
	}
	if len(model.contacts) != 1 {
		t.Fatalf("contacts = %#v", model.contacts)
	}
	if model.contacts[0].Contact.Name != "[redacted]" {
		t.Fatalf("private contact name = %q", model.contacts[0].Contact.Name)
	}
}

func TestDraftAcceptKeyUsesApplicationService(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	application := app.New(store)
	when, _ := core.ParseDateOnly("2026-07-01")
	draft, err := application.SaveDraft(ctx, core.ImportDraft{
		ID:          "draft_1",
		SourcePath:  "inline.md",
		SourceTitle: "Ada",
		RawMarkdown: "# Ada",
		Status:      core.DraftPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Candidates: []core.DraftCandidate{{
			ID:          "cand_1",
			Kind:        core.CandidateContact,
			ContactKind: core.ContactPerson,
			ContactName: "Ada",
			Access:      core.AccessProfessional,
		}, {
			ID:             "cand_2",
			Kind:           core.CandidateDate,
			ContactKind:    core.ContactPerson,
			ContactName:    "Ada",
			DateKind:       core.DateFollowUp,
			DateValue:      core.DateOnly(when),
			DateLabel:      "Follow-up",
			Access:         core.AccessProfessional,
			RecursAnnually: false,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	model := NewModel(ctx, application, query.New(store), core.DefaultPolicy())
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	next := updated.(Model)
	if next.err != nil {
		t.Fatal(next.err)
	}
	reloaded, err := store.GetDraft(ctx, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Status != core.DraftAccepted {
		t.Fatalf("draft status = %s", reloaded.Status)
	}
}
