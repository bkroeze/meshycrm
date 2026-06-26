package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCLIImportReviewQueryAndExportFlow(t *testing.T) {
	bin := buildBinary(t)
	db := filepath.Join(t.TempDir(), "meshycrm.sqlite")
	fixture := filepath.Join("..", "..", "testdata", "markdown", "teammate.md")

	out, code := run(t, bin, nil, "--db", db)
	if code != 0 {
		t.Fatalf("home exit=%d out=%s", code, out)
	}
	if !strings.Contains(out, "description:") || !strings.Contains(out, "contacts: 0 contacts found") {
		t.Fatalf("unexpected home output:\n%s", out)
	}

	out, code = run(t, bin, nil, "--db", db, "import", "markdown", "--file", fixture)
	if code != 0 {
		t.Fatalf("import exit=%d out=%s", code, out)
	}
	draftID := matchID(t, out, `id: (draft_[a-z0-9]+)`)

	out, code = run(t, bin, nil, "--db", db, "draft", "accept", draftID)
	if code != 0 {
		t.Fatalf("accept exit=%d out=%s", code, out)
	}
	if !strings.Contains(out, "status: accepted") {
		t.Fatalf("accept output missing accepted status:\n%s", out)
	}

	out, code = run(t, bin, nil, "--db", db, "draft", "accept", draftID)
	if code != 0 || !strings.Contains(out, "noop: true") {
		t.Fatalf("second accept should be idempotent, exit=%d out=%s", code, out)
	}

	out, code = run(t, bin, nil, "--db", db, "contacts", "list", "--fields", "id,name,kind,access")
	if code != 0 {
		t.Fatalf("contacts exit=%d out=%s", code, out)
	}
	if !strings.Contains(out, "contacts[2]{id,name,kind,access}:") || !strings.Contains(out, "Ada Lovelace") {
		t.Fatalf("contacts output unexpected:\n%s", out)
	}

	out, code = run(t, bin, nil, "--db", db, "query", "follow-ups", "--from", "2026-07-01", "--to", "2026-07-01")
	if code != 0 {
		t.Fatalf("query exit=%d out=%s", code, out)
	}
	if !strings.Contains(out, "follow_ups[1]{id,contact_id,contact,kind,date,label}:") || !strings.Contains(out, "Ada Lovelace") {
		t.Fatalf("follow-up output unexpected:\n%s", out)
	}

	out, code = run(t, bin, nil, "--db", db, "export", "calendar", "--from", "2026-12-01", "--to", "2026-12-31")
	if code != 0 {
		t.Fatalf("export exit=%d out=%s", code, out)
	}
	if !strings.Contains(out, "BEGIN:VCALENDAR") || !strings.Contains(out, "SUMMARY:Ada Lovelace Birthday") {
		t.Fatalf("calendar output unexpected:\n%s", out)
	}
}

func TestCLIStructuredErrorsAndPrivateProviderFailure(t *testing.T) {
	bin := buildBinary(t)
	db := filepath.Join(t.TempDir(), "meshycrm.sqlite")

	out, code := run(t, bin, nil, "--db", db, "unknown")
	if code != 2 || !strings.Contains(out, "error: unknown command unknown") {
		t.Fatalf("unknown command exit=%d out=%s", code, out)
	}

	out, code = run(t, bin, nil, "--db", db, "import", "markdown")
	if code != 2 || !strings.Contains(out, `error: "--file is required"`) {
		t.Fatalf("missing flag exit=%d out=%s", code, out)
	}

	privateFixture := filepath.Join("..", "..", "testdata", "markdown", "private.md")
	out, code = run(t, bin, nil, "--db", db, "import", "markdown", "--file", privateFixture)
	if code != 1 || !strings.Contains(out, "error: private content requires a protection provider") {
		t.Fatalf("private import should fail safely, exit=%d out=%s", code, out)
	}

	out, code = run(t, bin, nil, "--db", db, "drafts", "list", "--status", "typo")
	if code != 2 || !strings.Contains(out, "error: unknown draft status typo") {
		t.Fatalf("invalid status should be usage error, exit=%d out=%s", code, out)
	}
}

func TestCLIPrivateDraftWithProviderStaysFilteredByDefault(t *testing.T) {
	bin := buildBinary(t)
	db := filepath.Join(t.TempDir(), "meshycrm.sqlite")
	privateFixture := filepath.Join("..", "..", "testdata", "markdown", "private.md")
	env := []string{"MESHYCRM_PROTECTION_PASSPHRASE=secret"}

	out, code := run(t, bin, env, "--db", db, "import", "markdown", "--file", privateFixture)
	if code != 0 {
		t.Fatalf("private import with provider exit=%d out=%s", code, out)
	}
	draftID := matchID(t, out, `id: (draft_[a-z0-9]+)`)
	out, code = run(t, bin, env, "--db", db, "draft", "accept", draftID)
	if code != 0 {
		t.Fatalf("private accept with provider exit=%d out=%s", code, out)
	}

	out, code = run(t, bin, nil, "--db", db, "query", "follow-ups", "--from", "2026-09-01", "--to", "2026-09-01")
	if code != 0 || !strings.Contains(out, "follow_ups: 0 permitted dates found in range") {
		t.Fatalf("default query should omit private date, exit=%d out=%s", code, out)
	}
	out, code = run(t, bin, nil, "--db", db, "export", "calendar", "--from", "2026-09-01", "--to", "2026-09-01")
	if code != 0 || !strings.Contains(out, "calendar: 0 permitted dates found in export window") {
		t.Fatalf("default export should omit private date, exit=%d out=%s", code, out)
	}

	out, code = run(t, bin, env, "--db", db, "--scope", "public,professional,private", "contacts", "list", "--fields", "id,name,kind,access")
	if code != 0 {
		t.Fatalf("private contact list exit=%d out=%s", code, out)
	}
	contactID := matchID(t, out, `(contact_[a-z0-9]+),Private Contact,person,private`)
	out, code = run(t, bin, nil, "--db", db, "contacts", "view", contactID)
	if code != 1 || !strings.Contains(out, "error: permission denied by active scope") || strings.Contains(out, "Private Contact") {
		t.Fatalf("default contact view should deny private contact, exit=%d out=%s", code, out)
	}
}

func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "meshycrm")
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/meshycrm")
	cmd.Env = os.Environ()
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, output)
	}
	return bin
}

func run(t *testing.T, bin string, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), env...)
	output, err := cmd.CombinedOutput()
	if err == nil {
		return string(output), 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return string(output), exitErr.ExitCode()
	}
	t.Fatalf("run failed: %v\n%s", err, output)
	return "", 1
}

func matchID(t *testing.T, output, pattern string) string {
	t.Helper()
	re := regexp.MustCompile(pattern)
	match := re.FindStringSubmatch(output)
	if len(match) != 2 {
		t.Fatalf("could not find id with %s in:\n%s", pattern, output)
	}
	return match[1]
}
