package tui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/bkroeze/meshycrm/internal/app"
	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/query"
)

type Screen int

const (
	ScreenDrafts Screen = iota
	ScreenContacts
)

type Model struct {
	ctx      context.Context
	app      *app.App
	query    query.Service
	policy   core.Policy
	screen   Screen
	selected int
	drafts   []core.ImportDraft
	contacts []query.ContactResult
	err      error
	quit     bool
}

func NewModel(ctx context.Context, application *app.App, queries query.Service, policy core.Policy) Model {
	m := Model{ctx: ctx, app: application, query: queries, policy: policy}
	m.reload()
	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m *Model) reload() {
	drafts, err := m.app.ListDrafts(m.ctx, core.DraftPending)
	if err != nil {
		m.err = err
		return
	}
	contacts, err := m.query.ListContacts(m.ctx, "", m.policy)
	if err != nil {
		m.err = err
		return
	}
	m.drafts = drafts
	m.contacts = make([]query.ContactResult, 0, len(contacts))
	for _, contact := range contacts {
		m.contacts = append(m.contacts, query.ContactResult{Contact: contact})
	}
	if m.screen == ScreenDrafts && m.selected >= len(m.drafts) {
		m.selected = max(0, len(m.drafts)-1)
	}
	if m.screen == ScreenContacts && m.selected >= len(m.contacts) {
		m.selected = max(0, len(m.contacts)-1)
	}
}

func (m Model) Quit() bool {
	return m.quit
}
