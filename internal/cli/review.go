package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/bkroeze/meshycrm/internal/app"
	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/toon"
)

func commandDraft(ctx context.Context, cc commandContext, args []string) int {
	if len(args) == 0 || args[0] == "--help" {
		writeDraftHelp(cc.runtime.Stdout)
		return 0
	}
	switch args[0] {
	case "list":
		fs := flag.NewFlagSet("draft list", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		status := fs.String("status", "pending", "draft status")
		if err := fs.Parse(args[1:]); err != nil {
			return writeUsage(cc, "invalid draft list flags", "Run `meshycrm drafts list --status pending`")
		}
		draftStatus := core.DraftStatus(*status)
		if !draftStatus.Valid() || draftStatus == "" {
			return writeUsage(cc, "unknown draft status "+*status, "Run `meshycrm drafts list --status pending`")
		}
		drafts, err := cc.app.ListDrafts(ctx, draftStatus)
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm drafts list --status pending`")
		}
		out := toon.New()
		if len(drafts) == 0 {
			out.Scalar("drafts", "0 "+*status+" drafts found")
		} else {
			rows := make([][]string, 0, len(drafts))
			for _, draft := range drafts {
				rows = append(rows, []string{string(draft.ID), string(draft.Status), draft.SourcePath, fmt.Sprint(draft.CountCandidates())})
			}
			out.Table("drafts", []string{"id", "status", "source", "candidates"}, rows)
		}
		out.Help([]string{cc.Command("draft view <id>") + " to inspect candidates", cc.Command("draft accept <id>") + " to persist a draft"})
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	case "view":
		if len(args) < 2 {
			return writeUsage(cc, "draft id is required", "Run `meshycrm draft view <id>`")
		}
		full := hasFlag(args[2:], "--full")
		draft, err := cc.store.GetDraft(ctx, core.ID(args[1]))
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm drafts list` to find draft ids")
		}
		out := toon.New()
		out.Object("draft", func(o *toon.Builder) {
			o.Scalar("id", draft.ID)
			o.Scalar("status", draft.Status)
			o.Scalar("source", draft.SourcePath)
			o.Scalar("title", draft.SourceTitle)
		})
		out.Table("candidates", []string{"id", "kind", "name", "uncertain"}, candidateRows(draft.Candidates))
		body, truncated := truncate(draft.RawMarkdown, 900, full)
		out.Scalar("raw_markdown", body)
		help := []string{cc.Command(fmt.Sprintf("draft accept %s", draft.ID)) + " to persist accepted facts"}
		if truncated {
			help = append(help, cc.Command(fmt.Sprintf("draft view %s --full", draft.ID))+" to see complete raw Markdown")
		}
		out.Help(help)
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	case "accept":
		if len(args) < 2 {
			return writeUsage(cc, "draft id is required", "Run `meshycrm draft accept <id>`")
		}
		fs := flag.NewFlagSet("draft accept", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		name := fs.String("name", "", "edit first extracted contact name before accepting")
		if err := fs.Parse(args[2:]); err != nil {
			return writeUsage(cc, "invalid draft accept flags", "Run `meshycrm draft accept <id> [--name <name>]`")
		}
		accepted, err := cc.app.AcceptDraft(ctx, core.ID(args[1]), app.DraftEdits{FirstContactName: *name})
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm draft view <id>` to inspect the draft")
		}
		out := toon.New()
		out.Object("draft", func(o *toon.Builder) {
			o.Scalar("id", accepted.Draft.ID)
			o.Scalar("status", accepted.Draft.Status)
			o.Scalar("noop", accepted.Noop)
		})
		out.Scalar("contacts_created", len(accepted.Contacts))
		out.Scalar("notes_created", len(accepted.Notes))
		out.Scalar("relationships_created", len(accepted.Relations))
		out.Scalar("dates_created", len(accepted.Dates))
		out.Scalar("uncertain_skipped", accepted.SkippedUncertain)
		out.Help([]string{cc.Command("contacts list") + " to see canonical records", cc.Command("query follow-ups --from YYYY-MM-DD --to YYYY-MM-DD") + " to query dates"})
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	case "reject":
		if len(args) < 2 {
			return writeUsage(cc, "draft id is required", "Run `meshycrm draft reject <id>`")
		}
		draft, noop, err := cc.app.RejectDraft(ctx, core.ID(args[1]))
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm drafts list` to find draft ids")
		}
		out := toon.New()
		out.Object("draft", func(o *toon.Builder) {
			o.Scalar("id", draft.ID)
			o.Scalar("status", draft.Status)
			o.Scalar("noop", noop)
		})
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	default:
		return writeUsage(cc, "unknown draft command "+args[0], "Run `meshycrm drafts --help`")
	}
}

func writeDraftHelp(stdout io.Writer) {
	out := toon.New()
	out.Scalar("command", "meshycrm draft")
	out.List("subcommands", []string{"list [--status pending]", "view <id> [--full]", "accept <id> [--name <name>]", "reject <id>"})
	out.Help([]string{"Run `meshycrm drafts list` to find pending drafts"})
	fmt.Fprint(stdout, out.String())
}

func hasFlag(args []string, name string) bool {
	for _, arg := range args {
		if arg == name {
			return true
		}
	}
	return false
}

func truncate(value string, limit int, full bool) (string, bool) {
	if full || len(value) <= limit {
		return value, false
	}
	return value[:limit] + fmt.Sprintf("... (truncated, %d chars total)", len(value)), true
}

func writeUsage(cc commandContext, message, help string) int {
	writeError(cc.runtime.Stdout, message, []string{help}, 2)
	return 2
}
