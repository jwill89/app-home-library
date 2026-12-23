package files

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

// A file that is no kind taken is refused as one, an empty file too, and nothing of it is kept.
func TestSaveRefuses(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string]struct {
		data string
		want error
	}{
		"an empty file": {"", ErrUnsupported},
		"plain text":    {"not a document", ErrUnsupported},
		"a long PDF":    {"%PDF-1.7\n" + string(make([]byte, 600)), ErrTooLarge},
	} {
		if _, _, _, err := store.Save(bytes.NewReader([]byte(file.data)), 500); !errors.Is(err, file.want) {
			t.Errorf("%s: %v, want %v", name, err, file.want)
		}
	}
	if kept, err := os.ReadDir(store.Dir); err != nil || len(kept) > 0 {
		t.Errorf("%d files kept: %v", len(kept), err)
	}
}
