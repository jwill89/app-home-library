package events

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"homelibrary/internal/db"
	"homelibrary/internal/db/dbtest"
)

// sink is a stream as a test reads it.
type sink struct {
	changes chan Change
	resets  chan struct{}
	pings   chan struct{}
}

func newSink() *sink {
	return &sink{changes: make(chan Change, 100), resets: make(chan struct{}, 10), pings: make(chan struct{}, 1)}
}

func (s *sink) Change(c Change) error { s.changes <- c; return nil }
func (s *sink) Reset() error          { s.resets <- struct{}{}; return nil }

// Ping says the stream is up, and never waits for the test to hear it.
func (s *sink) Ping() error {
	select {
	case s.pings <- struct{}{}:
	default:
	}
	return nil
}

func (s *sink) next(t *testing.T) Change {
	t.Helper()
	select {
	case c := <-s.changes:
		return c
	case <-time.After(2 * time.Second):
		t.Fatal("no change came")
		return Change{}
	}
}

func (s *sink) quiet(t *testing.T) {
	t.Helper()
	select {
	case c := <-s.changes:
		t.Fatalf("a change came: %+v", c)
	case <-time.After(150 * time.Millisecond):
	}
}

func newFeed(t *testing.T) (*Feed, *db.DB) {
	t.Helper()
	database := dbtest.Open(t)
	f := New(database.Read, database.Write, slog.New(slog.NewTextHandler(io.Discard, nil)))
	f.Poll = 10 * time.Millisecond
	f.Ping = time.Millisecond // so follow hears at once that a stream is up
	f.Lookback = 0
	return f, database
}

func exec(t *testing.T, d *db.DB, query string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), query); err != nil {
		t.Fatal(err)
	}
}

func follow(t *testing.T, f *Feed, since int64) *sink {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	out := newSink()
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := f.Follow(ctx, since, out); err != nil {
			t.Error(err)
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	// A stream pings only once it has its starting cursor, so what is made after this is sent.
	select {
	case <-out.pings:
	case <-done:
		t.Fatal("the stream ended before it started")
	case <-time.After(2 * time.Second):
		t.Fatal("the stream did not start")
	}
	return out
}

func TestFollow(t *testing.T) {
	f, d := newFeed(t)
	exec(t, d, `INSERT INTO documents (kind, title) VALUES ('other', 'Before')`)

	// A new stream starts from now: what was made before it is the page's first fetch, so the
	// first change it sends is the next one made.
	live := follow(t, f, 0)
	exec(t, d, `INSERT INTO documents (kind, title) VALUES ('other', 'After')`)
	if c := live.next(t); c.Type != "document" || c.Ref != 2 {
		t.Fatalf("change %+v", c)
	}
	// A record changed three times between looks goes once, as its last change. The three are
	// one transaction, so a look sees all of them or none.
	exec(t, d, `BEGIN;
		UPDATE documents SET title = title || '.' WHERE id = 1;
		UPDATE documents SET title = title || '.' WHERE id = 1;
		UPDATE documents SET title = title || '.' WHERE id = 1;
		COMMIT`)
	last := live.next(t)
	newest, err := f.read.LastChange(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if last.Ref != 1 || last.ID != newest {
		t.Fatalf("change %+v, the newest being %d", last, newest)
	}
	// It goes once: what the stream sends next is the next change made.
	exec(t, d, `INSERT INTO documents (kind, title) VALUES ('other', 'While away')`)
	if c := live.next(t); c.Ref != 3 {
		t.Fatalf("change %+v after the record's last", c)
	}

	// A stream that dropped goes on from the last change it had, missing nothing.
	again := follow(t, f, last.ID)
	if c := again.next(t); c.Ref != 3 {
		t.Fatalf("resumed with %+v", c)
	}

	// A cursor ahead of the feed, as after a backup is put back, is told to fetch everything.
	ahead := follow(t, f, last.ID+1000)
	select {
	case <-ahead.resets:
	case <-time.After(time.Second):
		t.Fatal("a cursor from another time was not reset")
	}
}

// A new stream starts a moment back: a change made after the page fetched, but before its
// stream opened, still reaches it.
func TestFollowLooksBack(t *testing.T) {
	f, d := newFeed(t)
	exec(t, d, `INSERT INTO documents (kind, title) VALUES ('other', 'Long ago')`)
	exec(t, d, `UPDATE changes SET at = '2000-01-01T00:00:00Z'`)
	exec(t, d, `INSERT INTO documents (kind, title) VALUES ('other', 'Just now')`)
	f.Lookback = time.Minute
	late := follow(t, f, 0)
	if c := late.next(t); c.Ref != 2 {
		t.Fatalf("change %+v", c)
	}
	late.quiet(t)
}

// One past the newest kept is told to fetch everything; the stream goes on from now.
func TestFollowPrunedCursor(t *testing.T) {
	f, d := newFeed(t)
	for range 5 {
		exec(t, d, `INSERT INTO documents (kind, title) VALUES ('other', 'A')`)
	}
	if _, err := f.write.PruneChanges(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	old := follow(t, f, 1)
	select {
	case <-old.resets:
	case <-time.After(time.Second):
		t.Fatal("a pruned cursor was not reset")
	}
	old.quiet(t)
}

// Closing the feed ends its streams, so the server's shutdown does not wait them out.
func TestClose(t *testing.T) {
	f, _ := newFeed(t)
	done := make(chan error)
	go func() { done <- f.Follow(context.Background(), 0, newSink()) }()
	f.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("the stream outlived the feed")
	}
}
