package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/bkroeze/meshycrm/internal/core"
	md "github.com/bkroeze/meshycrm/internal/importer/markdown"
	"github.com/bkroeze/meshycrm/internal/toon"
)

func commandImport(ctx context.Context, cc commandContext, args []string) int {
	if len(args) == 0 || args[0] == "--help" {
		writeImportHelp(cc.runtime.Stdout)
		return 0
	}
	switch args[0] {
	case "markdown":
		fs := flag.NewFlagSet("import markdown", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		file := fs.String("file", "", "markdown file")
		if err := fs.Parse(args[1:]); err != nil {
			return writeUsage(cc, "invalid import flags", "Run `meshycrm import markdown --file <path>`")
		}
		if *file == "" {
			return writeUsage(cc, "--file is required", "Run `meshycrm import markdown --file <path>`")
		}
		draft, err := md.DraftFromFile(*file, cc.runtime.Now())
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm import markdown --file <readable-path>`")
		}
		draft, err = cc.app.SaveDraft(ctx, draft)
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm drafts list` to inspect saved drafts")
		}
		out := toon.New()
		out.Object("draft", func(o *toon.Builder) {
			o.Scalar("id", draft.ID)
			o.Scalar("status", draft.Status)
			o.Scalar("source", draft.SourcePath)
			o.Scalar("candidates", len(draft.Candidates))
		})
		out.Table("candidates", []string{"id", "kind", "name", "uncertain"}, candidateRows(draft.Candidates))
		out.Help([]string{
			cc.Command(fmt.Sprintf("draft view %s", draft.ID)) + " to review extracted facts",
			cc.Command(fmt.Sprintf("draft accept %s", draft.ID)) + " to persist accepted facts",
			cc.Command(fmt.Sprintf("draft reject %s", draft.ID)) + " to reject this draft",
		})
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	default:
		return writeUsage(cc, "unknown import command "+args[0], "Run `meshycrm import --help`")
	}
}

func candidateRows(candidates []core.DraftCandidate) [][]string {
	rows := make([][]string, 0, len(candidates))
	for _, candidate := range candidates {
		name := candidate.ContactName
		if name == "" {
			name = candidate.RelatedName
		}
		rows = append(rows, []string{string(candidate.ID), string(candidate.Kind), name, fmt.Sprint(candidate.Uncertain)})
	}
	return rows
}

func writeImportHelp(stdout io.Writer) {
	out := toon.New()
	out.Scalar("command", "meshycrm import")
	out.List("subcommands", []string{"markdown --file <path>"})
	out.Help([]string{"Run `meshycrm import markdown --file testdata/markdown/teammate.md`"})
	fmt.Fprint(stdout, out.String())
}
