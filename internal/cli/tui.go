package cli

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/bkroeze/meshycrm/internal/toon"
	tuipkg "github.com/bkroeze/meshycrm/internal/tui"
)

func commandTUI(ctx context.Context, cc commandContext, args []string) int {
	if len(args) > 0 && args[0] == "--help" {
		writeTUIHelp(cc.runtime.Stdout)
		return 0
	}
	fs := flag.NewFlagSet("tui", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	once := fs.Bool("once", false, "render the initial TUI view and exit")
	if err := fs.Parse(args); err != nil {
		return writeUsage(cc, "invalid tui flags", "Run `meshycrm tui [--once]`")
	}
	if *once {
		out := toon.New()
		out.Scalar("tui", tuipkg.InitialView(ctx, cc.app, cc.query, cc.config.Policy))
		fmt.Fprint(cc.runtime.Stdout, out.String())
		return 0
	}
	if err := tuipkg.Run(ctx, cc.app, cc.query, cc.config.Policy); err != nil {
		return writeCommandError(cc, err, "Run `meshycrm tui --once` to inspect non-interactively")
	}
	return 0
}

func writeTUIHelp(stdout io.Writer) {
	out := toon.New()
	out.Scalar("command", "meshycrm tui")
	out.List("flags", []string{"--once render initial view and exit"})
	out.Help([]string{"Run `meshycrm tui` to launch the human review interface"})
	fmt.Fprint(stdout, out.String())
}
