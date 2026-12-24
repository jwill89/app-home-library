// Package files keeps documents' files: the PDFs and page photographs the owner uploads. They
// live in their own directory under random names, apart from the covers, which are served to
// anyone signed in or visiting; a document's file is served only through the API, which asks
// whether the reader may have it.
package files

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Types are the files a document can have, by content type, with the extension each is kept
// under.
var Types = map[string]string{
	"application/pdf": "pdf",
	"image/jpeg":      "jpg",
	"image/png":       "png",
	"image/webp":      "webp",
}

var (
	// ErrUnsupported is a file that is not a PDF or a JPEG, PNG, or WebP image.
	ErrUnsupported = errors.New("not a PDF or an image")
	// ErrTooLarge is a file over the limit.
	ErrTooLarge = errors.New("file too large")

	nameRe = regexp.MustCompile(`^[a-z0-9]{26}\.(pdf|jpg|png|webp)$`)
)

// Store keeps files in Dir.
type Store struct {
	Dir string
}

// NewStore creates the directory if needed.
func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("documents dir: %w", err)
	}
	return &Store{Dir: dir}, nil
}

// Save writes what r holds, up to limit bytes, under a new random name, and says what kind
// of file it is by its first bytes, never by what the browser claimed. An image is kept without
// what it says beside its picture (strip), and size is the file's as it is kept.
func (s *Store) Save(r io.Reader, limit int64) (name, contentType string, size int64, err error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(r, head)
	if errors.Is(err, io.EOF) {
		return "", "", 0, ErrUnsupported // an empty file
	}
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", "", 0, fmt.Errorf("read upload: %w", err)
	}
	head = head[:n]
	contentType = Sniff(head)
	ext, ok := Types[contentType]
	if !ok {
		return "", "", 0, ErrUnsupported
	}
	body := io.MultiReader(bytes.NewReader(head), r)
	if strings.HasPrefix(contentType, "image/") {
		data, err := io.ReadAll(io.LimitReader(body, limit+1))
		if err != nil {
			return "", "", 0, fmt.Errorf("read upload: %w", err)
		}
		if int64(len(data)) > limit {
			return "", "", 0, ErrTooLarge
		}
		parts, err := strip(contentType, data)
		if err != nil {
			return "", "", 0, err
		}
		body = (*net.Buffers)(&parts)
	}
	name = strings.ToLower(rand.Text()) + "." + ext
	tmp, err := os.CreateTemp(s.Dir, ".upload-*")
	if err != nil {
		return "", "", 0, err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	size, err = io.Copy(tmp, io.LimitReader(body, limit+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", "", 0, fmt.Errorf("write upload: %w", err)
	}
	if size > limit {
		return "", "", 0, ErrTooLarge
	}
	if err = os.Rename(tmp.Name(), filepath.Join(s.Dir, name)); err != nil {
		return "", "", 0, err
	}
	return name, contentType, size, nil
}

// Strip takes what a stored image says beside its picture out of it (strip), in the file's
// place, and returns its size as it is then. One already without any is left as it is. The new
// file takes the old one's place whole, once it is safely on the disk, so a stop at any moment
// leaves one or the other; one that can't be read or made out is left, with the error.
func (s *Store) Strip(name string) (int64, error) {
	path, err := s.Path(name)
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(path) //nolint:gosec // the name is checked by Path
	if err != nil {
		return 0, err
	}
	contentType := Sniff(data)
	if !strings.HasPrefix(contentType, "image/") {
		return 0, ErrDamaged
	}
	parts, err := strip(contentType, data)
	if err != nil {
		return 0, err
	}
	size := length(parts)
	if same(parts, data) {
		return size, nil
	}
	// The same name each time, so one left by a stop is written over by the next try.
	tmp := filepath.Join(s.Dir, ".strip-"+name)
	err = writeSynced(tmp, parts)
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return 0, err
	}
	return size, nil
}

// writeSynced writes parts to path, over what was there, and waits until they are on the disk.
func writeSynced(path string, parts [][]byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) //nolint:gosec // a name the store made
	if err != nil {
		return err
	}
	_, err = (*net.Buffers)(&parts).WriteTo(f)
	return errors.Join(err, f.Sync(), f.Close())
}

// Sniff names a file's type by its first bytes: PDF, JPEG, PNG, or WebP, or empty for
// anything else.
func Sniff(head []byte) string {
	switch t := http.DetectContentType(head); {
	case strings.HasPrefix(t, "application/pdf"):
		return "application/pdf"
	case t == "image/jpeg" || t == "image/png" || t == "image/webp":
		return t
	}
	return ""
}

// Path is where a stored file is, for one of this store's names.
func (s *Store) Path(name string) (string, error) {
	if !nameRe.MatchString(name) {
		return "", fmt.Errorf("not a stored file name: %q", name)
	}
	return filepath.Join(s.Dir, name), nil
}

// Remove deletes a stored file; one already gone is not an error.
func (s *Store) Remove(name string) error {
	p, err := s.Path(name)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
