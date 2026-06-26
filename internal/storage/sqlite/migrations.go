package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"sort"
	"strings"

	"github.com/bkroeze/meshycrm/internal/core"
)

//go:embed schema/*.sql
var migrationFiles embed.FS

func (s *Store) Migrate(ctx context.Context) error {
	rows, err := migrationFiles.ReadDir("schema")
	if err != nil {
		return err
	}
	migrations := make([]migration, 0, len(rows))
	for _, row := range rows {
		if !row.IsDir() && strings.HasSuffix(row.Name(), ".sql") {
			body, err := migrationFiles.ReadFile("schema/" + row.Name())
			if err != nil {
				return err
			}
			migrations = append(migrations, migration{name: row.Name(), body: string(body)})
		}
	}
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].name < migrations[j].name
	})
	return s.applyMigrations(ctx, migrations)
}

type migration struct {
	name string
	body string
}

func (s *Store) applyMigrations(ctx context.Context, migrations []migration) error {
	return s.WithTx(ctx, func(repo core.Repository) error {
		store := repo.(*Store)
		if _, err := store.tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
			return err
		}
		for _, migration := range migrations {
			var existing string
			err := store.tx.QueryRowContext(ctx, `SELECT name FROM schema_migrations WHERE name = ?`, migration.name).Scan(&existing)
			if err == nil {
				continue
			}
			if err != sql.ErrNoRows {
				return err
			}
			if _, err := store.tx.ExecContext(ctx, migration.body); err != nil {
				return fmt.Errorf("apply migration %s: %w", migration.name, err)
			}
			if _, err := store.tx.ExecContext(ctx, `INSERT INTO schema_migrations (name) VALUES (?)`, migration.name); err != nil {
				return err
			}
		}
		return nil
	})
}
