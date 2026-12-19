package extract

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestMain lets a copy of this test binary stand in for pdftotext: HL_TEST_TOOL says what the
// stand-in does with the file it is given.
func TestMain(m *testing.M) {
	switch os.Getenv("HL_TEST_TOOL") {
	case "":
		os.Exit(m.Run())
	case "echo": // pdftotext -enc UTF-8 <path> -
		b, err := os.ReadFile(os.Args[len(os.Args)-2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		_, _ = os.Stdout.Write(b)
	case "fail":
		fmt.Fprintln(os.Stderr, "Syntax Error: Couldn't find trailer dictionary")
		os.Exit(1)
	case "flood":
		line := []byte(strings.Repeat("word ", 1<<16))
		for {
			if _, err := os.Stdout.Write(line); err != nil {
				os.Exit(1)
			}
		}
	}
	os.Exit(0)
}

// tool puts the stand-in on PATH as pdftotext.
func tool(t *testing.T, does string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	name := "pdftotext"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HL_TEST_TOOL", does)
}

// listen makes a unix socket in a folder of its own, whose path stays inside a socket's 108
// characters.
func listen(t *testing.T) (net.Listener, *Remote) {
	t.Helper()
	dir, err := os.MkdirTemp("", "hl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "s")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	r := NewRemote(socket)
	r.patience = 0
	return ln, r
}

func document(t *testing.T, words string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "document.pdf")
	if err := os.WriteFile(path, []byte(words), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// serve runs the service for its one file and reports its end.
func serve(t *testing.T, ln net.Listener, limit int64) <-chan error {
	t.Helper()
	ended := make(chan error, 1)
	go func() {
		ended <- Tools{}.ServeOne(t.Context(), ln, limit, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	return ended
}

var words = strings.TrimSpace(strings.Repeat("Stokes' theorem, chapter seven. ", 20))

func TestServiceReadsOneFileThenEnds(t *testing.T) {
	tool(t, "echo")
	ln, r := listen(t)
	ended := serve(t, ln, 1<<20)
	got, err := r.Text(t.Context(), document(t, words), "application/pdf")
	if err != nil || got != words {
		t.Fatalf("read %q, %v", got, err)
	}
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("the service goes on after its file")
	}
	// The next file finds nobody until the unit starts the service again.
	if _, err := r.Text(t.Context(), document(t, words), "application/pdf"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("a second file: %v, want ErrUnavailable", err)
	}
}

// Each of these is a try at the file, so it counts towards the three a file gets.
func TestFailuresCountAgainstTheFile(t *testing.T) {
	for name, c := range map[string]struct {
		does  string
		limit int64
		want  string
	}{
		"the tool refuses it":    {"fail", 1 << 20, "Couldn't find trailer dictionary"},
		"it is too large":        {"echo", 10, "receive the file"},
		"it gives too much text": {"flood", 1 << 20, "more than 8 MB"},
	} {
		t.Run(name, func(t *testing.T) {
			tool(t, c.does)
			ln, r := listen(t)
			serve(t, ln, c.limit)
			_, err := r.Text(t.Context(), document(t, words), "application/pdf")
			if err == nil || errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

// A file that takes the service down with it, as one that uses up its memory does, is the
// file's failure, not the service's, or it would be read again for good.
func TestServiceKilledByAFileCountsAgainstIt(t *testing.T) {
	ln, r := listen(t)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		_, _ = conn.Read(make([]byte, 64))
		_ = conn.Close()
	}()
	_, err := r.Text(t.Context(), document(t, words), "application/pdf")
	if err == nil || errors.Is(err, ErrUnavailable) {
		t.Fatalf("got %v, want a failure of the file", err)
	}
}

func TestServiceWithoutToolsIsUnavailable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	ln, r := listen(t)
	serve(t, ln, 1<<20)
	if _, err := r.Text(t.Context(), document(t, words), "application/pdf"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("got %v, want ErrUnavailable", err)
	}
}

func TestRemoteWaitsForTheServiceToStartAgain(t *testing.T) {
	tool(t, "echo")
	ln, r := listen(t)
	r.patience = 10 * time.Second
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		again, err := net.Listen("unix", r.socket)
		if err != nil {
			t.Error(err)
			return
		}
		_ = Tools{}.ServeOne(context.WithoutCancel(t.Context()), again, 1<<20, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	if got, err := r.Text(t.Context(), document(t, words), "application/pdf"); err != nil || got != words {
		t.Fatalf("read %q, %v", got, err)
	}
}
