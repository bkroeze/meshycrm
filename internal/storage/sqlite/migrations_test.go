package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestMigrationsAreIdempotent(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, t.TempDir()+"/meshycrm.sqlite", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := store.db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	files, err := migrationFiles.ReadDir("schema")
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			want++
		}
	}
	if count != want {
		t.Fatalf("migration count = %d, want %d", count, want)
	}
}
