package tui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "q", "ctrl+c", "esc":
		m.quit = true
		return m, tea.Quit
	case "tab":
		if m.screen == ScreenDrafts {
			m.screen = ScreenContacts
		} else {
			m.screen = ScreenDrafts
		}
		m.selected = 0
	case "down", "j":
		m.selected++
	case "up", "k":
		if m.selected > 0 {
			m.selected--
		}
	case "a":
		if m.screen == ScreenDrafts && len(m.drafts) > 0 {
			_, err := m.app.AcceptDraft(m.ctx, m.drafts[m.selected].ID, appDraftEdits())
			m.err = err
			m.reload()
		}
	case "r":
		if m.screen == ScreenDrafts && len(m.drafts) > 0 {
			_, _, err := m.app.RejectDraft(m.ctx, m.drafts[m.selected].ID)
			m.err = err
			m.reload()
		}
	}
	if m.screen == ScreenDrafts && len(m.drafts) > 0 && m.selected >= len(m.drafts) {
		m.selected = len(m.drafts) - 1
	}
	if m.screen == ScreenContacts && len(m.contacts) > 0 && m.selected >= len(m.contacts) {
		m.selected = len(m.contacts) - 1
	}
	return m, nil
}
