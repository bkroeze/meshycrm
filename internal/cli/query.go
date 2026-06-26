package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/toon"
)

func commandQuery(ctx context.Context, cc commandContext, args []string) int {
	if len(args) == 0 || args[0] == "--help" {
		writeQueryHelp(cc.runtime.Stdout)
		return 0
	}
	switch args[0] {
	case "follow-ups", "upcoming":
		fs := flag.NewFlagSet("query follow-ups", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		fromRaw := fs.String("from", "", "start date YYYY-MM-DD")
		toRaw := fs.String("to", "", "end date YYYY-MM-DD")
		if err := fs.Parse(args[1:]); err != nil {
			return writeUsage(cc, "invalid query flags", "Run `meshycrm query follow-ups --from YYYY-MM-DD --to YYYY-MM-DD`")
		}
		if *fromRaw == "" || *toRaw == "" {
			return writeUsage(cc, "--from and --to are required", "Run `meshycrm query follow-ups --from YYYY-MM-DD --to YYYY-MM-DD`")
		}
		from, err := core.ParseDateOnly(*fromRaw)
		if err != nil {
			return writeCommandError(cc, err, "Use YYYY-MM-DD for --from")
		}
		to, err := core.ParseDateOnly(*toRaw)
		if err != nil {
			return writeCommandError(cc, err, "Use YYYY-MM-DD for --to")
		}
		results, err := cc.query.Upcoming(ctx, from, to, cc.config.Policy)
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm query follow-ups --from YYYY-MM-DD --to YYYY-MM-DD` after resolving the store error")
		}
		out := toon.New()
		if len(results) == 0 {
			out.Scalar("follow_ups", "0 permitted dates found in range")
		} else {
			rows := make([][]string, 0, len(results))
			for _, result := range results {
				rows = append(rows, []string{string(result.Date.ID), string(result.Contact.ID), result.Contact.Name, string(result.Date.Kind), core.DateOnly(result.OccursOn), result.Date.Label})
			}
			out.Table("follow_ups", []string{"id", "contact_id", "contact", "kind", "date", "label"}, rows)
		}
		out.Help([]string{cc.Command("export calendar --from YYYY-MM-DD --to YYYY-MM-DD") + " to project these dates"})
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	case "search":
		fs := flag.NewFlagSet("query search", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		q := fs.String("q", "", "search text")
		if err := fs.Parse(args[1:]); err != nil {
			return writeUsage(cc, "invalid search flags", "Run `meshycrm query search --q <text>`")
		}
		if *q == "" {
			return writeUsage(cc, "--q is required", "Run `meshycrm query search --q <text>`")
		}
		results, err := cc.query.SearchContacts(ctx, *q, cc.config.Policy)
		if err != nil {
			return writeCommandError(cc, err, "Run `meshycrm query search --q <text>` after resolving the store error")
		}
		out := toon.New()
		if len(results) == 0 {
			out.Scalar("results", "0 permitted contacts matched query")
		} else {
			rows := make([][]string, 0, len(results))
			for _, result := range results {
				rows = append(rows, []string{string(result.Contact.ID), result.Contact.Name, string(result.Contact.Kind)})
			}
			out.Table("results", []string{"id", "name", "kind"}, rows)
		}
		out.Help([]string{cc.Command("contacts view <id>") + " for details"})
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	default:
		return writeUsage(cc, "unknown query command "+args[0], "Run `meshycrm query --help`")
	}
}

func writeQueryHelp(stdout io.Writer) {
	out := toon.New()
	out.Scalar("command", "meshycrm query")
	out.List("subcommands", []string{"follow-ups --from YYYY-MM-DD --to YYYY-MM-DD", "search --q <text>"})
	out.Help([]string{"Run `meshycrm query follow-ups --from 2026-01-01 --to 2026-12-31`"})
	fmt.Fprint(stdout, out.String())
}
