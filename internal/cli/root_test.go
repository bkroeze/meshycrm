package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bkroeze/meshycrm/internal/core"
	"github.com/bkroeze/meshycrm/internal/storage/sqlite"
)

func TestNoArgsHomeViewIsContentFirst(t *testing.T) {
	var stdout strings.Builder
	code := ExecuteRuntime(context.Background(), Runtime{
		Args:       []string{"--db", t.TempDir() + "/home.sqlite"},
		Stdout:     &stdout,
		Executable: "/tmp/meshycrm",
		Now:        func() time.Time { return time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC) },
	})
	if code != 0 {
		t.Fatalf("exit code = %d stdout=%s", code, stdout.String())
	}
	out := stdout.String()
	for _, want := range []string{"bin: /tmp/meshycrm", "description:", "contacts: 0 contacts found", "help[4]:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("home view missing %q:\n%s", want, out)
		}
	}
}

func TestMissingRequiredFlagIsStructuredUsageError(t *testing.T) {
	var stdout strings.Builder
	code := ExecuteRuntime(context.Background(), Runtime{
		Args:       []string{"--db", t.TempDir() + "/usage.sqlite", "import", "markdown"},
		Stdout:     &stdout,
		Executable: "/tmp/meshycrm",
	})
	if code != 2 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(stdout.String(), `error: "--file is required"`) {
		t.Fatalf("stdout = %s", stdout.String())
	}
}

func TestHomeHelpPreservesDBAndScope(t *testing.T) {
	var stdout strings.Builder
	db := t.TempDir() + "/context.sqlite"
	code := ExecuteRuntime(context.Background(), Runtime{
		Args:       []string{"--db", db, "--scope", "public,professional,private"},
		Stdout:     &stdout,
		Executable: "/tmp/meshycrm",
	})
	if code != 0 {
		t.Fatalf("exit code = %d stdout=%s", code, stdout.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "meshycrm --db "+db+" --scope public,professional,private drafts list") {
		t.Fatalf("help did not preserve context:\n%s", out)
	}
}

func TestProtectionPassphraseLoadsFromWorkspaceEnvFile(t *testing.T) {
	cwd := t.TempDir()
	if err := os.MkdirAll(filepath.Join(cwd, ".meshycrm"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, ".meshycrm", "env"), []byte("MESHYCRM_PROTECTION_PASSPHRASE=secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	privateFixture, err := filepath.Abs(filepath.Join("..", "..", "testdata", "markdown", "private.md"))
	if err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(cwd, ".meshycrm", "meshycrm.sqlite")
	var stdout strings.Builder
	code := ExecuteRuntime(context.Background(), Runtime{
		Args:       []string{"--db", db, "import", "markdown", "--file", privateFixture},
		Stdout:     &stdout,
		Cwd:        cwd,
		Executable: "/tmp/meshycrm",
		Env:        func(string) string { return "" },
	})
	if code != 0 {
		t.Fatalf("exit code = %d stdout=%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "draft:") {
		t.Fatalf("stdout = %s", stdout.String())
	}
}

func TestContactsListWithoutQueryDoesNotLoadProtectedChildren(t *testing.T) {
	ctx := context.Background()
	provider, err := core.NewPassphraseProtection("secret")
	if err != nil {
		t.Fatal(err)
	}
	cwd := t.TempDir()
	db := filepath.Join(cwd, ".meshycrm", "meshycrm.sqlite")
	store, err := sqlite.Open(ctx, db, provider)
	if err != nil {
		t.Fatal(err)
	}
	contact := core.Contact{ID: "contact_private", Kind: core.ContactPerson, Name: "Sensitive Ada", Summary: "Sensitive summary", Access: core.AccessPrivate, CreatedAt: time.Now()}
	if err := store.SaveContact(ctx, contact); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveNote(ctx, core.Note{ID: "note_private", ContactID: contact.ID, Title: "Private", Body: "secret body", Private: true, Access: core.AccessPrivate, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	var stdout strings.Builder
	code := ExecuteRuntime(ctx, Runtime{
		Args:       []string{"--db", db, "--scope", "public,professional,private", "contacts", "list", "--fields", "id,name,summary"},
		Stdout:     &stdout,
		Cwd:        cwd,
		Executable: "/tmp/meshycrm",
		Env:        func(string) string { return "" },
	})
	if code != 0 {
		t.Fatalf("exit code = %d stdout=%s", code, stdout.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "contact_private") || !strings.Contains(out, "[redacted]") {
		t.Fatalf("redacted contact not listed:\n%s", out)
	}
	if strings.Contains(out, contact.Name) || strings.Contains(out, contact.Summary) || strings.Contains(out, "private content requires a protection provider") {
		t.Fatalf("private content leaked or provider error returned:\n%s", out)
	}
}
