package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bkroeze/meshycrm/internal/app"
	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/query"
	"github.com/bkroeze/meshycrm/internal/storage/sqlite"
	"github.com/bkroeze/meshycrm/internal/toon"
)

const Description = "Personal local-first relationship source of truth for contacts, services, notes, reminders, and agent queries"

type Runtime struct {
	Args       []string
	Stdout     io.Writer
	Stderr     io.Writer
	Env        func(string) string
	Cwd        string
	Executable string
	Now        func() time.Time
}

type contextConfig struct {
	DBPath string
	Policy core.Policy
	Scope  string
}

type commandContext struct {
	runtime Runtime
	config  contextConfig
	store   *sqlite.Store
	app     *app.App
	query   query.Service
}

func Execute(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	exe, _ := os.Executable()
	cwd, _ := os.Getwd()
	return ExecuteRuntime(ctx, Runtime{
		Args:       args,
		Stdout:     stdout,
		Stderr:     stderr,
		Env:        os.Getenv,
		Cwd:        cwd,
		Executable: exe,
		Now:        func() time.Time { return time.Now().UTC() },
	})
}

func ExecuteRuntime(ctx context.Context, rt Runtime) int {
	if rt.Stdout == nil {
		rt.Stdout = io.Discard
	}
	if rt.Stderr == nil {
		rt.Stderr = io.Discard
	}
	if rt.Env == nil {
		rt.Env = os.Getenv
	}
	if rt.Now == nil {
		rt.Now = func() time.Time { return time.Now().UTC() }
	}
	if rt.Cwd == "" {
		rt.Cwd, _ = os.Getwd()
	}
	cfg, rest, err := parseGlobalFlags(rt)
	if err != nil {
		writeError(rt.Stdout, err.Error(), []string{"Run `meshycrm --help` for global flags"}, 2)
		return 2
	}
	if len(rest) == 0 {
		return withCommandContext(ctx, rt, cfg, func(cc commandContext) int {
			return commandHome(ctx, cc)
		})
	}
	if rest[0] == "--help" || rest[0] == "help" {
		writeRootHelp(rt.Stdout)
		return 0
	}
	switch rest[0] {
	case "import":
		return withCommandContext(ctx, rt, cfg, func(cc commandContext) int {
			return commandImport(ctx, cc, rest[1:])
		})
	case "draft", "drafts", "review":
		return withCommandContext(ctx, rt, cfg, func(cc commandContext) int {
			return commandDraft(ctx, cc, rest[1:])
		})
	case "contact", "contacts":
		return withCommandContext(ctx, rt, cfg, func(cc commandContext) int {
			return commandContacts(ctx, cc, rest[1:])
		})
	case "query":
		return withCommandContext(ctx, rt, cfg, func(cc commandContext) int {
			return commandQuery(ctx, cc, rest[1:])
		})
	case "export":
		return withCommandContext(ctx, rt, cfg, func(cc commandContext) int {
			return commandExport(ctx, cc, rest[1:])
		})
	case "tui":
		return withCommandContext(ctx, rt, cfg, func(cc commandContext) int {
			return commandTUI(ctx, cc, rest[1:])
		})
	default:
		writeError(rt.Stdout, "unknown command "+rest[0], []string{"Run `meshycrm --help` to see available commands"}, 2)
		return 2
	}
}

func parseGlobalFlags(rt Runtime) (contextConfig, []string, error) {
	dbPath := rt.Env("MESHYCRM_DB")
	if dbPath == "" {
		dbPath = filepath.Join(rt.Cwd, ".meshycrm", "meshycrm.sqlite")
	}
	scope := rt.Env("MESHYCRM_SCOPE")
	if scope == "" {
		scope = "public,professional"
	}
	args := append([]string(nil), rt.Args...)
	var rest []string
	for len(args) > 0 {
		arg := args[0]
		if arg == "--" {
			rest = append(rest, args[1:]...)
			break
		}
		if !strings.HasPrefix(arg, "--") || arg == "--help" {
			rest = append(rest, args...)
			break
		}
		args = args[1:]
		key, value, hasValue := strings.Cut(arg, "=")
		switch key {
		case "--db":
			if !hasValue {
				if len(args) == 0 {
					return contextConfig{}, nil, errors.New("--db requires a path")
				}
				value = args[0]
				args = args[1:]
			}
			dbPath = value
		case "--scope":
			if !hasValue {
				if len(args) == 0 {
					return contextConfig{}, nil, errors.New("--scope requires comma-separated scopes")
				}
				value = args[0]
				args = args[1:]
			}
			scope = value
		default:
			rest = append(rest, arg)
			rest = append(rest, args...)
			args = nil
		}
	}
	policy, err := core.ParsePolicy(scope)
	if err != nil {
		return contextConfig{}, nil, err
	}
	return contextConfig{DBPath: dbPath, Policy: policy, Scope: scope}, rest, nil
}

func withCommandContext(ctx context.Context, rt Runtime, cfg contextConfig, fn func(commandContext) int) int {
	var provider core.ProtectionProvider
	if passphrase := configValue(rt, "MESHYCRM_PROTECTION_PASSPHRASE"); passphrase != "" {
		p, err := core.NewPassphraseProtection(passphrase)
		if err != nil {
			writeError(rt.Stdout, "could not configure protection provider", []string{"Set MESHYCRM_PROTECTION_PASSPHRASE to a non-empty value"}, 1)
			return 1
		}
		provider = p
	}
	store, err := sqlite.Open(ctx, cfg.DBPath, provider)
	if err != nil {
		writeError(rt.Stdout, "could not open local store: "+err.Error(), []string{"Run `meshycrm --db <path>` with a writable SQLite path"}, 1)
		return 1
	}
	defer store.Close()
	application := app.New(store)
	application.Now = rt.Now
	cc := commandContext{
		runtime: rt,
		config:  cfg,
		store:   store,
		app:     application,
		query:   query.New(store),
	}
	return fn(cc)
}

func configValue(rt Runtime, key string) string {
	if value := rt.Env(key); value != "" {
		return value
	}
	values, err := readEnvFile(filepath.Join(rt.Cwd, ".meshycrm", "env"))
	if err != nil {
		return ""
	}
	return values[key]
}

func readEnvFile(path string) (map[string]string, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		values[key] = strings.Trim(strings.TrimSpace(value), `"'`)
	}
	return values, nil
}

func commandHome(ctx context.Context, cc commandContext) int {
	out := toon.New()
	out.Scalar("bin", collapseHome(cc.runtime.Executable))
	out.Scalar("description", Description)
	out.Scalar("store", relativeOrClean(cc.runtime.Cwd, cc.config.DBPath))
	contacts, err := cc.query.ListContacts(ctx, "", cc.config.Policy)
	if err != nil {
		return writeCommandError(cc, err, "Run `meshycrm contacts list` after resolving the store error")
	}
	drafts, err := cc.app.ListDrafts(ctx, core.DraftPending)
	if err != nil {
		return writeCommandError(cc, err, "Run `meshycrm drafts list` after resolving the store error")
	}
	if len(contacts) == 0 {
		out.Scalar("contacts", "0 contacts found in this workspace")
	} else {
		rows := make([][]string, 0, len(contacts))
		for _, contact := range contacts {
			rows = append(rows, []string{string(contact.ID), contact.Name, string(contact.Kind)})
		}
		out.Table("contacts", []string{"id", "name", "kind"}, rows)
	}
	if len(drafts) == 0 {
		out.Scalar("drafts", "0 pending review drafts")
	} else {
		rows := make([][]string, 0, len(drafts))
		for _, draft := range drafts {
			rows = append(rows, []string{string(draft.ID), string(draft.Status), draft.SourcePath, fmt.Sprint(draft.CountCandidates())})
		}
		out.Table("drafts", []string{"id", "status", "source", "candidates"}, rows)
	}
	out.Help([]string{
		cc.Command("import markdown --file <path>") + " to create a review draft",
		cc.Command("drafts list") + " to inspect pending imports",
		cc.Command("contacts list --fields id,name,kind") + " to list contacts",
		cc.Command("query follow-ups --from YYYY-MM-DD --to YYYY-MM-DD") + " to query reminders",
	})
	fmt.Fprint(cc.runtime.Stdout, out.String())
	return 0
}

func writeRootHelp(stdout io.Writer) {
	out := toon.New()
	out.Scalar("bin", "meshycrm")
	out.Scalar("description", Description)
	out.List("commands", []string{"import markdown", "drafts list", "draft view", "draft accept", "draft reject", "contacts list", "contacts view", "query follow-ups", "query search", "export calendar", "tui"})
	out.List("global_flags", []string{"--db <path> (default .meshycrm/meshycrm.sqlite or MESHYCRM_DB)", "--scope public,professional[,private]"})
	out.Help([]string{
		"Run `meshycrm` for live workspace state",
		"Run `meshycrm import markdown --file <path>` to create a review draft",
	})
	fmt.Fprint(stdout, out.String())
}

func writeError(stdout io.Writer, message string, help []string, code int) {
	out := toon.New()
	out.Scalar("error", message)
	out.Scalar("exit_code", code)
	out.Help(help)
	fmt.Fprint(stdout, out.String())
}

func writeCommandError(cc commandContext, err error, help string) int {
	code := 1
	if errors.Is(err, core.ErrInvalid) {
		code = 2
	}
	if errors.Is(err, core.ErrNotFound) {
		code = 1
	}
	if errors.Is(err, core.ErrProtectionProviderRequired) {
		writeError(cc.runtime.Stdout, "private content requires a protection provider", []string{"Set MESHYCRM_PROTECTION_PASSPHRASE before importing or accepting private content"}, code)
		return code
	}
	if errors.Is(err, core.ErrPermissionDenied) {
		writeError(cc.runtime.Stdout, "permission denied by active scope", []string{help}, code)
		return code
	}
	writeError(cc.runtime.Stdout, err.Error(), []string{help}, code)
	return code
}

func collapseHome(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+string(os.PathSeparator)) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}

func relativeOrClean(cwd, path string) string {
	if rel, err := filepath.Rel(cwd, path); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return filepath.Clean(path)
}

func parseFields(raw string, defaults []string, allowed map[string]bool) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return defaults, nil
	}
	parts := strings.Split(raw, ",")
	fields := make([]string, 0, len(parts))
	for _, part := range parts {
		field := strings.TrimSpace(part)
		if !allowed[field] {
			return nil, fmt.Errorf("%w: unsupported field %q", core.ErrInvalid, field)
		}
		fields = append(fields, field)
	}
	return fields, nil
}

func (cc commandContext) Command(args string) string {
	return "Run `" + cc.commandPrefix() + " " + args + "`"
}

func (cc commandContext) commandPrefix() string {
	return "meshycrm --db " + shellQuote(cc.config.DBPath) + " --scope " + shellQuote(cc.config.Scope)
}

func shellQuote(value string) string {
	if value == "" {
		return "''"
	}
	if strings.ContainsAny(value, " \t\n'\"\\$`!*?[]{}()<>|&;") {
		return strconv.Quote(value)
	}
	return value
}
