package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/projection/ical"
	"github.com/bkroeze/meshycrm/internal/toon"
)

func commandExport(ctx context.Context, cc commandContext, args []string) int {
	if len(args) == 0 || args[0] == "--help" {
		writeExportHelp(cc.runtime.Stdout)
		return 0
	}
	switch args[0] {
	case "calendar", "ical":
		fs := flag.NewFlagSet("export calendar", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		fromRaw := fs.String("from", "", "start date YYYY-MM-DD")
		toRaw := fs.String("to", "", "end date YYYY-MM-DD")
		output := fs.String("output", "", "optional .ics output path")
		if err := fs.Parse(args[1:]); err != nil {
			return writeUsage(cc, "invalid export flags", "Run `meshycrm export calendar --from YYYY-MM-DD --to YYYY-MM-DD [--output path.ics]`")
		}
		if *fromRaw == "" || *toRaw == "" {
			return writeUsage(cc, "--from and --to are required", "Run `meshycrm export calendar --from YYYY-MM-DD --to YYYY-MM-DD`")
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
			return writeCommandError(cc, err, "Run export after resolving the query error")
		}
		calendar := ical.Exporter{Now: cc.runtime.Now}.Export(results, cc.config.Policy.Scopes[core.AccessPrivate])
		if *output != "" {
			if err := os.WriteFile(*output, []byte(calendar.Content), 0o644); err != nil {
				return writeCommandError(cc, err, "Run `meshycrm export calendar --output <writable-path>`")
			}
		}
		out := toon.New()
		if calendar.Events == 0 {
			out.Scalar("calendar", "0 permitted dates found in export window")
		} else {
			out.Object("calendar", func(o *toon.Builder) {
				o.Scalar("format", "text/calendar")
				o.Scalar("events", calendar.Events)
				if *output != "" {
					o.Scalar("output", *output)
				}
				o.Scalar("content", calendar.Content)
			})
		}
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	default:
		return writeUsage(cc, "unknown export command "+args[0], "Run `meshycrm export --help`")
	}
}

func writeExportHelp(stdout io.Writer) {
	out := toon.New()
	out.Scalar("command", "meshycrm export")
	out.List("subcommands", []string{"calendar --from YYYY-MM-DD --to YYYY-MM-DD [--output path.ics]"})
	out.Help([]string{"Run `meshycrm export calendar --from 2026-01-01 --to 2026-12-31`"})
	fmt.Fprint(stdout, out.String())
}
