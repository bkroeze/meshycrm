package tui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/bkroeze/meshycrm/internal/app"
	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/query"
)

func Run(ctx context.Context, application *app.App, queries query.Service, policy core.Policy) error {
	model := NewModel(ctx, application, queries, policy)
	program := tea.NewProgram(model)
	_, err := program.Run()
	return err
}

func InitialView(ctx context.Context, application *app.App, queries query.Service, policy core.Policy) string {
	return NewModel(ctx, application, queries, policy).View()
}

func appDraftEdits() app.DraftEdits {
	return app.DraftEdits{}
}
