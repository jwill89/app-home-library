// Command devseed fills a new local database with a made-up library, so every page has something
// on it. It is for development and a program of its own: no release holds it, and the server has
// no command that does this.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"homelibrary/internal/catalog"
	"homelibrary/internal/config"
	"homelibrary/internal/covers"
	"homelibrary/internal/db"
	"homelibrary/internal/files"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "devseed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	made, err := seed(ctx, cfg, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf(`Filled %s: %d books, %d papers, %d loans.

To sign in as the owner, print a signed-in session's cookie:
  go run ./cmd/homelibrary dev-session
With the app running (task dev), open %s and set it in the browser's console:
  document.cookie = "<what it printed>"
To see the library as a visitor does, open this in a private window:
  %s/s/%s
`, cfg.DBPath, made.books, made.papers, made.loans, cfg.Origins[0], cfg.Origins[0], made.share)
	return nil
}

// seed fills the database the settings name, made first where there is none. A database with
// anything in it is refused before it is changed.
func seed(ctx context.Context, cfg config.Config, today time.Time) (made result, err error) {
	if !cfg.Local() {
		return result{}, errors.New("runs only when every HL_ORIGINS entry is localhost")
	}
	if err := newFile(cfg.DBPath); err != nil {
		return result{}, err
	}
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		return result{}, err
	}
	defer func() { err = errors.Join(err, database.Close()) }()
	table, err := filled(ctx, database.Read)
	if err != nil {
		return result{}, err
	}
	if table != "" {
		return result{}, fmt.Errorf("%s has something in it already (%s): move or delete that file first", cfg.DBPath, table)
	}
	if _, err := db.Migrate(ctx, database.Write); err != nil {
		return result{}, err
	}
	pictures, err := covers.NewStore(cfg.MediaDir)
	if err != nil {
		return result{}, err
	}
	docs, err := files.NewStore(cfg.DocsDir)
	if err != nil {
		return result{}, err
	}
	// With no lookup and no HTTP client, nothing here can ask a source about a book.
	svc := &catalog.Service{DB: database, Covers: pictures, Files: docs, Logger: slog.New(slog.DiscardHandler)}
	return newSeeder(svc, today).run(ctx)
}

// newFile makes the empty database file, and its folder, where there is none.
func newFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // the path the settings name
	if err != nil {
		return err
	}
	return f.Close()
}

// filled names a table that holds something, or none. What the migrations themselves write is
// in every new database.
func filled(ctx context.Context, d *sql.DB) (string, error) {
	tables, err := tableNames(ctx, d)
	if err != nil {
		return "", err
	}
	for _, t := range tables {
		var some bool
		if err := d.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM "`+t+`")`).Scan(&some); err != nil {
			return "", err
		}
		if some {
			return t, nil
		}
	}
	return "", nil
}

// tableNames lists the tables people's records are in: neither the migrations' own nor the
// search's, which follows the documents.
func tableNames(ctx context.Context, d *sql.DB) ([]string, error) {
	rows, err := d.QueryContext(ctx, `
		SELECT name FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%' AND name NOT LIKE 'document_search%'
			AND name NOT IN ('goose_db_version', 'label_offsets', 'layout_settings')
		ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}
