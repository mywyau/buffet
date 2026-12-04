package migrations

import (
	"context"
	_ "embed"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 001_foundation.sql
var foundation string

//go:embed 002_saved_valuations.sql
var savedValuations string

func Apply(ctx context.Context, db *pgxpool.Pool) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(81729316)"); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migration(version integer PRIMARY KEY)"); err != nil {
		return err
	}
	for i, sql := range []string{foundation, savedValuations} {
		version := i + 1
		var exists bool
		if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM schema_migration WHERE version=$1)", version).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		if _, err = tx.Exec(ctx, sql); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "INSERT INTO schema_migration VALUES($1)", version); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
