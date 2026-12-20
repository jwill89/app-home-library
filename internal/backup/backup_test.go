package backup

import (
	"compress/gzip"
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"homelibrary/internal/db"
	"homelibrary/internal/db/dbtest"
)

func TestRun(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	database := dbtest.Open(t)

	dir := filepath.Join(root, "backups")
	write := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Snapshots past keeping, in both forms; a recent one from before compression, which a run
	// compresses; and what a run never touches: a deploy's copies, and a folder, dated or not.
	write(filepath.Join(dir, "homelibrary-2026-09-01.sqlite"), "old")
	write(filepath.Join(dir, "homelibrary-2026-11-02.sqlite.gz"), "old")
	write(filepath.Join(dir, "homelibrary-2026-09-02.sqlite.gz", "inside"), "folder")
	write(filepath.Join(dir, "files-2026-09-01", "media", "z", "master.jpg"), "folder")
	write(filepath.Join(dir, "homelibrary-2026-11-03.sqlite"), "recent")
	recentTime := time.Date(2026, 11, 3, 9, 31, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(dir, "homelibrary-2026-11-03.sqlite"), recentTime, recentTime); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dir, "homelibrary-pre-20260901-120000.sqlite"), "deploy")
	write(filepath.Join(dir, "homelibrary-pre-20261101-120000.sqlite.gz"), "deploy")

	o := Options{
		Dir: dir, Keep: 3, Now: time.Date(2026, 11, 5, 9, 30, 0, 0, time.UTC),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	path, err := Run(ctx, database.Write, o)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "homelibrary-2026-11-05.sqlite.gz" {
		t.Errorf("snapshot %s", path)
	}
	// The snapshot decompresses to a whole database, and nothing half-written is left beside it.
	restored := filepath.Join(root, "restored.sqlite")
	gunzip(t, path, restored)
	copied, err := db.Open(restored)
	if err != nil {
		t.Fatal(err)
	}
	var verdict string
	if err := copied.Write.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&verdict); err != nil || verdict != "ok" {
		t.Errorf("restored snapshot: %q, err %v", verdict, err)
	}
	_ = copied.Close()
	if info, err := os.Stat(dir); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o700) {
		t.Errorf("the backup folder: %v, err %v", info.Mode(), err)
	}
	if partial, _ := filepath.Glob(filepath.Join(dir, "*.partial")); len(partial) > 0 {
		t.Errorf("left behind: %v", partial)
	}
	for name, kept := range map[string]bool{
		"homelibrary-2026-09-01.sqlite": false, "homelibrary-2026-11-02.sqlite.gz": false,
		"homelibrary-2026-11-03.sqlite": false, "homelibrary-2026-11-03.sqlite.gz": true,
		"homelibrary-2026-09-02.sqlite.gz":          true,
		"files-2026-09-01/media/z/master.jpg":       true,
		"homelibrary-pre-20260901-120000.sqlite":    true,
		"homelibrary-pre-20261101-120000.sqlite.gz": true,
	} {
		if _, err := os.Stat(filepath.Join(dir, name)); (err == nil) != kept {
			t.Errorf("%s kept %v, err %v", name, kept, err)
		}
	}
	// The recent plain snapshot was compressed with its time kept, and gives itself again.
	recent := filepath.Join(dir, "homelibrary-2026-11-03.sqlite.gz")
	if info, err := os.Stat(recent); err != nil || !info.ModTime().Equal(recentTime) {
		t.Errorf("compressed copy's time: %v, err %v", info, err)
	}
	gunzip(t, recent, filepath.Join(root, "recent.sqlite"))
	if got, err := os.ReadFile(filepath.Join(root, "recent.sqlite")); err != nil || string(got) != "recent" {
		t.Errorf("compressed copy gives %q, err %v", got, err)
	}

	// A second run the same day takes the morning's place.
	if again, err := Run(ctx, database.Write, o); err != nil || again != path {
		t.Errorf("a second run: %s, err %v", again, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 6 {
		t.Errorf("the folder holds %d entries, err %v", len(entries), err)
	}
}

// gunzip decompresses from into to.
func gunzip(t *testing.T, from, to string) {
	t.Helper()
	in, err := os.Open(from)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = in.Close() }()
	zr, err := gzip.NewReader(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, zr); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}
