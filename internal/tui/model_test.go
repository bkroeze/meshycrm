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
