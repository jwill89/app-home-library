package catalog

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/jpeg"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"

	"homelibrary/internal/db"
)

// whereabouts stands in for what a photo says of where it was taken.
const whereabouts = "38.8977N 77.0365W"

// placedPhoto is a JPEG that says, in EXIF, that it lies on its side and where it was taken.
func placedPhoto(t testing.TB) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 32, 16)), nil); err != nil {
		t.Fatal(err)
	}
	exif := "Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00" + whereabouts
	head := binary.BigEndian.AppendUint16([]byte{0xFF, 0xD8, 0xFF, 0xE1}, uint16(len(exif)+2))
	return slices.Concat(head, []byte(exif), b.Bytes()[2:])
}

// kept is a document's file as the database and the disk have it.
type kept struct {
	id, size, stripped int64
	path               string
}

func keptFile(t *testing.T, s *Service, id int64) kept {
	t.Helper()
	f := kept{id: id}
	var stored string
	if err := s.DB.Read.QueryRowContext(t.Context(), "SELECT stored, size, stripped FROM document_files WHERE id = ?", id).Scan(&stored, &f.size, &f.stripped); err != nil {
		t.Fatal(err)
	}
	path, err := s.Files.Path(stored)
	if err != nil {
		t.Fatal(err)
	}
	f.path = path
	return f
}

func (f kept) read(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(f.path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The images kept before are stripped once, each file's size with it; one that can't be made
// out or isn't there is left, with a line in the log, and a PDF is never touched. The pass may
// be run again, and carries on after one that stopped anywhere.
func TestStripStoredFiles(t *testing.T) {
	ctx := t.Context()
	s := newService(t)
	var log bytes.Buffer
	s.Logger = slog.New(slog.NewTextHandler(&log, nil))
	d, err := s.CreateDocument(ctx, DocumentInput{Kind: "handout", Title: "Field notes"})
	if err != nil {
		t.Fatal(err)
	}
	photo := placedPhoto(t)
	pdf := append(slices.Clone(tinyPDF), whereabouts...)
	// before keeps data as an upload was kept before: just as it came, and not marked.
	before := func(name, stored, contentType string, data []byte) kept {
		t.Helper()
		path, err := s.Files.Path(stored)
		if err != nil {
			t.Fatal(err)
		}
		if data != nil {
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		id, err := db.New(s.DB.Write).CreateDocumentFile(ctx, db.CreateDocumentFileParams{
			DocumentID: d.ID, Name: name, Stored: stored, ContentType: contentType, Size: int64(len(data)), Position: 1, TextStatus: "done",
		})
		if err != nil {
			t.Fatal(err)
		}
		return kept{id: id, path: path}
	}
	broken := before("Broken.jpg", strings.Repeat("a", 26)+".jpg", "image/jpeg", []byte("no picture"))
	missing := before("Missing.png", strings.Repeat("b", 26)+".png", "image/png", nil)
	first := before("One.jpg", strings.Repeat("c", 26)+".jpg", "image/jpeg", photo)
	paper := before("Paper.pdf", strings.Repeat("d", 26)+".pdf", "application/pdf", pdf)
	second := before("Two.jpg", strings.Repeat("e", 26)+".jpg", "image/jpeg", photo)

	// Told to stop before it begins, it does nothing.
	stopped, stop := context.WithCancel(ctx)
	stop()
	s.StripStoredFiles(stopped)
	if got := keptFile(t, s, first.id); got.stripped != 0 || !bytes.Equal(got.read(t), photo) || log.Len() > 0 {
		t.Fatalf("a pass that was stopped did %+v and said %q", got, log.String())
	}

	// A stop between a file and its mark leaves the file done and its size as it was.
	if _, err := s.Files.Strip(strings.Repeat("e", 26) + ".jpg"); err != nil {
		t.Fatal(err)
	}

	check := func() {
		t.Helper()
		for _, f := range []kept{first, second} {
			got := keptFile(t, s, f.id)
			b := got.read(t)
			if got.stripped != 1 || got.size != int64(len(b)) || len(b) >= len(photo) || bytes.Contains(b, []byte(whereabouts)) {
				t.Errorf("a photo is %+v, %d bytes there of %d", got, len(b), len(photo))
			}
			if !bytes.Contains(b, []byte("\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06")) {
				t.Error("a photo no longer says it lies on its side")
			}
		}
		if got := keptFile(t, s, broken.id); got.stripped != 0 || got.size != int64(len("no picture")) || string(got.read(t)) != "no picture" {
			t.Errorf("the broken image is %+v", got)
		}
		if got := keptFile(t, s, missing.id); got.stripped != 0 {
			t.Errorf("the missing image is %+v", got)
		}
		if got := keptFile(t, s, paper.id); got.size != int64(len(pdf)) || !bytes.Equal(got.read(t), pdf) {
			t.Errorf("the PDF is %+v", got)
		}
		if n := strings.Count(log.String(), "level=WARN"); n != 2 {
			t.Errorf("%d warnings, for one broken image and one missing: %s", n, log.String())
		}
		log.Reset()
	}
	s.StripStoredFiles(ctx)
	check()
	// Again, it writes nothing: the photos are marked, and no page is told of a change.
	var changes, after int
	const count = "SELECT count(*) FROM changes"
	if err := s.DB.Read.QueryRowContext(ctx, count).Scan(&changes); err != nil {
		t.Fatal(err)
	}
	s.StripStoredFiles(ctx)
	check()
	if err := s.DB.Read.QueryRowContext(ctx, count).Scan(&after); err != nil || after != changes {
		t.Errorf("a second pass made %d changes: %v", after-changes, err)
	}
}

// An image uploaded now is stripped as it is kept, so the pass has nothing to do for it.
func TestUploadedImagesAreStripped(t *testing.T) {
	ctx := t.Context()
	s := newService(t)
	d, err := s.CreateDocument(ctx, DocumentInput{Kind: "handout", Title: "Field notes"})
	if err != nil {
		t.Fatal(err)
	}
	d, err = s.AddDocumentFile(ctx, d.ID, "Page.jpg", bytes.NewReader(placedPhoto(t)))
	if err != nil {
		t.Fatal(err)
	}
	got := keptFile(t, s, d.Files[0].ID)
	if b := got.read(t); bytes.Contains(b, []byte(whereabouts)) || got.stripped != 1 || d.Files[0].Size != int64(len(b)) {
		t.Errorf("an uploaded photo is %+v, %d bytes there and %d said", got, len(b), d.Files[0].Size)
	}
}
