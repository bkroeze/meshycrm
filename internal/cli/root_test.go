package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
