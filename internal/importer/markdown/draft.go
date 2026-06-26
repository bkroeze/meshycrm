package markdown

import (
	"os"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
)

func DraftFromFile(path string, now time.Time) (core.ImportDraft, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return core.ImportDraft{}, err
	}
	return DraftFromMarkdown(path, content, now)
}
