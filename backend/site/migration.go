package site

import (
	"context"

	"go.laravel.com/db"
)

// Migrate creates the page builder tables. Register it in database/migrations/migrations.go.
func Migrate(ctx context.Context) error {
	for _, statement := range []string{
		`CREATE TABLE site_pages (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			draft TEXT NOT NULL DEFAULT '',
			published TEXT NOT NULL DEFAULT '',
			revision INTEGER NOT NULL DEFAULT 0,
			published_at DATETIME,
			updated_at DATETIME
		)`,
		`INSERT INTO site_pages (id) VALUES (1)`,
		`CREATE TABLE site_versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			doc TEXT NOT NULL,
			user_name TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL
		)`,
		// Pictures live in the database so the existing SQLite backup already contains them.
		`CREATE TABLE site_media (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			width INTEGER NOT NULL,
			height INTEGER NOT NULL,
			size INTEGER NOT NULL,
			data BLOB NOT NULL,
			created_at DATETIME NOT NULL
		)`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
