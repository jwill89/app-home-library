package extract

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ErrUnavailable is a text service that can't be asked now: it isn't listening, or its host
// lacks the tools. The file wasn't tried.
var ErrUnavailable = errors.New("the text service is unavailable")

// overrun is how much longer than the tools' own limit a reading may take before each side
// gives it up: time to send the file, and to stop a tool that won't stop.
const overrun = time.Minute

// ServeOne answers one reading on ln, then returns, so the process that calls it ends and
// its unit clears away whatever the file's tools left running. A file is hostile until shown
// otherwise, and the next one is never read beside what it left. limit is the largest file
// taken, in bytes.
func (t Tools) ServeOne(ctx context.Context, ln net.Listener, limit int64, logger *slog.Logger) error {
	done := make(chan struct{})
	var once sync.Once
	srv := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			first := false
			once.Do(func() { first = true })
			if !first {
				http.Error(w, "reading another file", http.StatusServiceUnavailable)
				return
			}
			defer close(done)
			t.answer(w, r, limit, logger)
		}),
	}
	srv.SetKeepAlivesEnabled(false)
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	case <-done:
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return srv.Shutdown(finish)
}

// answer reads the file in the request's body: 200 with its words, 422 with why they can't be
// read, or 503 without the tools.
func (t Tools) answer(w http.ResponseWriter, r *http.Request, limit int64, logger *slog.Logger) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(r.Context(), t.timeout()+overrun)
	defer cancel()
	contentType := r.Header.Get("Content-Type")
	size, text, err := t.received(ctx, http.MaxBytesReader(w, r.Body, limit), contentType)
	attrs := []any{"type", contentType, "bytes", size, "ms", time.Since(start).Milliseconds()}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	switch {
	case errors.Is(err, ErrNoTools):
		logger.Error("cannot read text", append(attrs, "err", err)...)
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
	case err != nil:
		logger.Warn("could not read a file", append(attrs, "err", err)...)
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
	default:
		logger.Info("read a file", append(attrs, "chars", len(text))...)
		_, _ = io.WriteString(w, text) //nolint:gosec // plain text, to the web server alone
	}
}

// received puts the body in a file of its own, for tools that take a path, and reads it.
func (t Tools) received(ctx context.Context, body io.Reader, contentType string) (int64, string, error) {
	dir, err := os.MkdirTemp("", "hl-file-")
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "document")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600) //nolint:gosec // in the folder made above
	if err != nil {
		return 0, "", err
	}
	size, err := io.Copy(f, body)
	if err = errors.Join(err, f.Close()); err != nil {
		return size, "", fmt.Errorf("receive the file: %w", err)
	}
	text, err := t.Text(ctx, path, contentType)
	return size, text, err
}

// Remote reads files through the text service listening on a unix socket.
type Remote struct {
	socket  string
	client  *http.Client
	timeout time.Duration
	// patience is how long a socket nobody answers is tried before the service counts as
	// unavailable: it starts again after each file.
	patience time.Duration
}

// NewRemote asks the service at socket.
func NewRemote(socket string) *Remote {
	r := &Remote{socket: socket, timeout: Tools{}.timeout() + 2*overrun, patience: 10 * time.Second}
	r.client = &http.Client{Transport: &http.Transport{DialContext: r.dial, DisableKeepAlives: true}}
	return r
}

func (r *Remote) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	start := time.Now()
	for {
		conn, err := (&net.Dialer{}).DialContext(ctx, "unix", r.socket)
		if err == nil {
			return conn, nil
		}
		if time.Since(start) >= r.patience {
			return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

// Text returns the words in the file at path, of the content type given. What comes back is
// bounded and made valid text, since the service that sent it has had the file's content run
// through it.
func (r *Remote) Text(ctx context.Context, path, contentType string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	f, err := os.Open(path) //nolint:gosec // a stored file's path, from the store
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://text/read", f)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := r.client.Do(req)
	if errors.Is(err, ErrUnavailable) {
		return "", err
	} else if err != nil {
		return "", fmt.Errorf("the text service stopped while reading the file: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxText+1))
	if err != nil {
		return "", fmt.Errorf("the text service stopped while reading the file: %w", err)
	}
	if len(body) > maxText {
		return "", errTooMuch
	}
	text := strings.TrimSpace(strings.ToValidUTF8(string(body), ""))
	switch resp.StatusCode {
	case http.StatusOK:
		return text, nil
	case http.StatusServiceUnavailable:
		return "", fmt.Errorf("%w: %s", ErrUnavailable, brief(text))
	default:
		return "", errors.New(brief(text))
	}
}
