package main

import (
	"context"
	"strings"
	"testing"

	"github.com/bkroeze/meshycrm/internal/cli"
)

func TestExecuteUnknownCommandReturnsStructuredUsageError(t *testing.T) {
	var stdout strings.Builder
	code := cli.Execute(context.Background(), []string{"nope"}, &stdout, nil)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stdout.String(), "error: unknown command nope") {
		t.Fatalf("stdout did not contain structured error: %s", stdout.String())
	}
}
