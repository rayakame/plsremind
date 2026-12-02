// Package store opens the database, migrates it and runs transactions.
package store

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/rayakame/plsremind/hub/internal/api"
	"github.com/rayakame/plsremind/hub/internal/store/sqlc"
)

//go:embed migrations/*.sql
var migrations embed.FS

func connConfig(url, password string) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	if password != "" {
		if cfg.ConnConfig.Password != "" {
			return nil, errors.New("the database password is in PLSREMIND_DATABASE_PASSWORD_FILE and also in PLSREMIND_DATABASE_URL or PGPASSWORD; set it in one place")
		}
		cfg.ConnConfig.Password = password
	}
	return cfg, nil
}

// Open connects a pool; password is empty unless it is kept apart from url.
func Open(ctx context.Context, url, password string) (*pgxpool.Pool, error) {
	cfg, err := connConfig(url, password)
	if err != nil {
		return nil, err
	}
	// pgx sizes the pool by the CPU count, which leaves a small machine three or four
	// connections next to the one the gateway listens on for good.
	if !strings.Contains(url, "pool_max_conns") {
		cfg.MaxConns = 20
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// Migrate applies all pending migrations.
func Migrate(ctx context.Context, url, password string) error {
	cfg, err := connConfig(url, password)
	if err != nil {
		return err
	}
	conn := stdlib.OpenDB(*cfg.ConnConfig)
	defer conn.Close()
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, files)
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	current, err := provider.GetDBVersion(ctx)
	if err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	sources := provider.ListSources()
	// goose accepts a newer schema silently, and an older hub would then run against it.
	if known := sources[len(sources)-1].Version; current > known {
		return &SchemaTooNewError{Database: current, Known: known}
	}
	_, err = provider.Up(ctx)
	return err
}

// UserTx is Tx for a change to one user's data. It takes the user's row lock
// before anything else, so that all changes to one user happen one after the
// other. Without that, two requests that lock an item and the user in opposite
// order can wait on each other until PostgreSQL aborts one of them.
//
// The lock is FOR NO KEY UPDATE: it does not block inserts that merely refer to the user.
func UserTx(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, fn func(q *sqlc.Queries) error) error {
	return Tx(ctx, pool, func(q *sqlc.Queries) error {
		if _, err := q.LockUser(ctx, userID); err != nil {
			if IsNotFound(err) {
				return api.NotFound()
			}
			return err
		}
		return fn(q)
	})
}

// Tx runs fn in a transaction and commits when fn returns nil.
func Tx(ctx context.Context, pool *pgxpool.Pool, fn func(q *sqlc.Queries) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := fn(sqlc.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// SchemaTooNewError says that a newer release has migrated the database.
type SchemaTooNewError struct {
	Database, Known int64
}

func (e *SchemaTooNewError) Error() string {
	return fmt.Sprintf("the database is at schema version %d, but this plsremind only knows up to %d: "+
		"it was updated by a newer release. Run that release again, or restore the backup taken before the update", e.Database, e.Known)
}
