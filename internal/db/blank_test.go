package db

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// planted is a row with a secret in each place one is kept, by the column that holds it.
// scripts/blank-live-copy.sql must clear every one.
var planted = map[string]string{
	"sessions.token":            `INSERT INTO sessions (token, data, expiry) VALUES ('planted-session', 'planted-session-data', '2030-01-01T00:00:00Z')`,
	"setup_codes.code_hash":     `INSERT INTO setup_codes (code_hash, user_id, expires_at) VALUES ('planted-code', 1, '2030-01-01T00:00:00Z')`,
	"passkeys.credential":       `INSERT INTO passkeys (user_id, rp_id, credential_id, credential, name) VALUES (1, 'localhost', 'planted-id-1', 'planted-credential', 'Phone')`,
	"passkeys.credential_id":    `INSERT INTO passkeys (user_id, rp_id, credential_id, credential, name) VALUES (1, 'localhost', 'planted-id-2', '{}', 'Laptop')`,
	"shares.token_hash":         `INSERT INTO shares (name, token_hash) VALUES ('Family', 'planted-share-1'), ('Book club', 'planted-share-2')`,
	"calendar_links.token_hash": `INSERT INTO calendar_links (token_hash) VALUES ('planted-calendar-1'), ('planted-calendar-2')`,
}

// notSecret is each column named like a secret that holds none, and why.
var notSecret = map[string]string{
	"area_order.key":     "what an area's books are ordered by: subject, author and the rest",
	"lookups.lookup_key": "the ISBN or title a source was asked about",
}

// secretName is a column's name that says it may hold a secret.
var secretName = regexp.MustCompile(`token|secret|key|hash|webhook|password|credential|code|cipher|salt|email|session`)

// TestEverySecretIsBlanked fails for a new column named like a secret until it has a row in
// planted, which blank-live-copy.sql must then clear, or a reason in notSecret.
func TestEverySecretIsBlanked(t *testing.T) {
	rows, err := migrated(t).Read.QueryContext(context.Background(), `
		SELECT m.name || '.' || c.name, c.name FROM sqlite_master m JOIN pragma_table_info(m.name) c
		WHERE m.type = 'table' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	columns := map[string]bool{}
	for rows.Next() {
		var column, name string
		if err := rows.Scan(&column, &name); err != nil {
			t.Fatal(err)
		}
		columns[column] = true
		if secretName.MatchString(name) && planted[column] == "" && notSecret[column] == "" {
			t.Errorf("%s is named like a secret: clear it in scripts/blank-live-copy.sql and plant one here, or say here why it is none", column)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, listed := range []map[string]string{planted, notSecret} {
		for column := range listed {
			if !columns[column] {
				t.Errorf("%s is listed here and is not in the schema", column)
			}
		}
	}
}

// TestBlankLiveCopy runs the statements as task db:pull does on the host's copy, and looks for
// what was planted in the whole file.
func TestBlankLiveCopy(t *testing.T) {
	blank, err := os.ReadFile("../../scripts/blank-live-copy.sql")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "copy.sqlite")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	if _, err := Migrate(ctx, d.Write); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, sql); err != nil {
			t.Fatalf("%v, running %s", err, sql)
		}
	}
	exec("INSERT INTO users (id, name) VALUES (1, 'Owner')")
	for _, sql := range planted {
		exec(sql)
	}
	exec("INSERT INTO share_categories (share_id, category) VALUES (1, 'fiction')")

	// The sqlite3 command line runs with foreign keys off.
	exec("PRAGMA foreign_keys=OFF")
	exec("PRAGMA secure_delete=ON; BEGIN; " + string(blank) + "\n; COMMIT; VACUUM")

	// What isn't a secret stays: the owner, and the share links with what they show.
	for sql, want := range map[string]int{
		"SELECT count(*) FROM users": 1, "SELECT count(*) FROM shares": 2, "SELECT count(*) FROM share_categories": 1,
		"SELECT count(*) FROM passkeys": 0, "SELECT count(*) FROM pragma_foreign_key_check": 0,
	} {
		var got int
		if err := d.Read.QueryRowContext(ctx, sql).Scan(&got); err != nil || got != want {
			t.Errorf("%s = %d, want %d (err %v)", sql, got, want, err)
		}
	}
	exec("PRAGMA wal_checkpoint(TRUNCATE)")
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	file, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if at := bytes.Index(file, []byte("planted")); at >= 0 {
		t.Errorf("a secret is left in the copy: %q", file[at:min(at+24, len(file))])
	}
}
