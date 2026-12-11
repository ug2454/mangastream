// Package store provides the database setup and migration runner.
// This file is only compiled when DATABASE_URL is set.
package store

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Open opens a postgres connection pool using the standard database/sql interface.
// The driver must be registered separately (e.g. _ "github.com/jackc/pgx/v5/stdlib").
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("store.Open: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("store.Open ping: %w", err)
	}
	slog.Info("database connected")
	return db, nil
}

// Migrate reads all *.sql files from migrationsDir in alphabetical order
// and executes any that have not yet been applied.
// It creates a simple schema_migrations table to track applied files.
func Migrate(db *sql.DB, migrationsDir string) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`); err != nil {
		return fmt.Errorf("migrate: create tracking table: %w", err)
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("migrate: read dir %s: %w", migrationsDir, err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, filename := range files {
		var applied bool
		row := db.QueryRow(`SELECT TRUE FROM schema_migrations WHERE filename = $1`, filename)
		if err := row.Scan(&applied); err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("migrate: check %s: %w", filename, err)
		}
		if applied {
			continue
		}

		content, err := os.ReadFile(filepath.Join(migrationsDir, filename))
		if err != nil {
			return fmt.Errorf("migrate: read %s: %w", filename, err)
		}

		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("migrate: begin tx for %s: %w", filename, err)
		}
		if _, err := tx.Exec(string(content)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migrate: exec %s: %w", filename, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations(filename) VALUES($1)`, filename); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migrate: record %s: %w", filename, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("migrate: commit %s: %w", filename, err)
		}
		slog.Info("migration applied", "file", filename)
	}
	return nil
}
