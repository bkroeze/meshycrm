package tui

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	var b strings.Builder
	b.WriteString("MeshyCRM\n")
	if m.err != nil {
		b.WriteString("Error: ")
		b.WriteString(m.err.Error())
		b.WriteString("\n")
	}
	b.WriteString("Tabs: drafts / contacts\n")
	if m.screen == ScreenDrafts {
		b.WriteString("\nReview drafts\n")
		if len(m.drafts) == 0 {
			b.WriteString("No pending drafts. Import Markdown from the CLI to review structured facts here.\n")
		}
		for i, draft := range m.drafts {
			cursor := " "
			if i == m.selected {
				cursor = ">"
			}
			b.WriteString(fmt.Sprintf("%s %s %s (%d candidates)\n", cursor, draft.ID, draft.SourceTitle, len(draft.Candidates)))
		}
		b.WriteString("\na accept  r reject  tab contacts  q quit\n")
		return b.String()
	}
	b.WriteString("\nContacts\n")
	if len(m.contacts) == 0 {
		b.WriteString("No permitted contacts yet. Accepted drafts will appear here.\n")
	}
	for i, result := range m.contacts {
		cursor := " "
		if i == m.selected {
			cursor = ">"
		}
		b.WriteString(fmt.Sprintf("%s %s [%s]\n", cursor, result.Contact.Name, result.Contact.Kind))
	}
	b.WriteString("\ntab drafts  q quit\n")
	return b.String()
}
