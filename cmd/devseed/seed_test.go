package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"homelibrary/internal/config"
	"homelibrary/internal/db"
)

// empty is each table the seed leaves empty, and why.
var empty = map[string]string{
	"lookups":     "what the sources answered, and they are never asked about these books",
	"passkeys":    "a passkey belongs to a device",
	"sessions":    "dev-session makes one",
	"setup_codes": "setup-code makes one",
	"users":       "dev-session makes the owner",
}

func settings(t *testing.T) config.Config {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "devdata")
	return config.Config{
		Origins: []string{"http://localhost:5173"}, DBPath: filepath.Join(dir, "homelibrary.sqlite"),
		MediaDir: filepath.Join(dir, "media"), DocsDir: filepath.Join(dir, "documents"),
	}
}

// TestSeed fills a database that isn't there yet, and every table but those with a reason has
// something in it: a page a new table is for is one the seed should fill too.
func TestSeed(t *testing.T) {
	ctx := context.Background()
	cfg := settings(t)
	made, err := seed(ctx, cfg, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if made.books != len(library) || made.papers != len(papers) || made.loans != 6 || made.share == "" {
		t.Errorf("made %+v", made)
	}
	d, err := db.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	count := func(query string) (n int) {
		t.Helper()
		if err := d.Read.QueryRowContext(ctx, query).Scan(&n); err != nil {
			t.Fatalf("%v, reading %s", err, query)
		}
		return n
	}
	tables, err := tableNames(ctx, d.Read)
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		if n := count(`SELECT count(*) FROM "` + table + `"`); n == 0 && empty[table] == "" {
			t.Errorf("the seed put nothing in %s: fill it, or say here why it stays empty", table)
		} else if n > 0 && empty[table] != "" {
			t.Errorf("%s has %d rows, and is listed here as empty", table, n)
		}
	}
	for query, want := range map[string]int{
		"SELECT count(*) FROM editions":                                            len(library),
		"SELECT count(*) FROM editions WHERE wanted_on <> ''":                      4,
		"SELECT count(*) FROM loans WHERE returned_on IS NULL":                     3,
		"SELECT count(*) FROM layout_settings WHERE applied_at IS NOT NULL":        1,
		"SELECT count(*) FROM document_files WHERE text_status = 'pending'":        0,
		"SELECT count(*) FROM document_search WHERE document_search MATCH 'sieve'": 1,
		// Nothing is left for the server to ask a source about.
		"SELECT count(*) FROM enrichment WHERE status <> 'done'":           0,
		"SELECT count(*) FROM scans WHERE status IN ('pending', 'adding')": 0,
	} {
		if got := count(query); got != want {
			t.Errorf("%s = %d, want %d", query, got, want)
		}
	}
}

func TestSeedRefusesADatabaseWithAnythingInIt(t *testing.T) {
	ctx := context.Background()
	cfg := settings(t)
	if err := newFile(cfg.DBPath); err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Migrate(ctx, d.Write); err != nil {
		t.Fatal(err)
	}
	if _, err := db.New(d.Write).CreateUser(ctx, "Owner"); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = seed(ctx, cfg, time.Now())
	if err == nil || !strings.Contains(err.Error(), "move or delete that file first") {
		t.Fatalf("err = %v, want a refusal that says what to do", err)
	}
	after, err := os.ReadFile(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("the refused database was changed")
	}
	if _, err := os.Stat(cfg.MediaDir); !os.IsNotExist(err) {
		t.Errorf("a refusal left %s behind (%v)", cfg.MediaDir, err)
	}
}

func TestSeedRefusesAPublicSite(t *testing.T) {
	cfg := settings(t)
	cfg.Origins = []string{"https://books.example.com"}
	if _, err := seed(context.Background(), cfg, time.Now()); err == nil || !strings.Contains(err.Error(), "localhost") {
		t.Fatalf("err = %v, want a refusal", err)
	}
	if _, err := os.Stat(cfg.DBPath); !os.IsNotExist(err) {
		t.Errorf("a refusal left %s behind (%v)", cfg.DBPath, err)
	}
}
