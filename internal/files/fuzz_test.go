package files

import (
	"bytes"
	"errors"
	"image"
	"testing"
)

// FuzzStrip strips made-up images, starting from one of each kind with all it might say. It is
// refused as damaged, or comes back no larger (but for the few bytes of a resolution or the way
// up it goes, written out whole), the same when stripped again, and the same picture wherever
// one can be decoded.
func FuzzStrip(f *testing.F) {
	f.Add(photo(f, 6))
	f.Add(drawing(f, 6))
	f.Add(saved(6))
	f.Fuzz(func(t *testing.T, data []byte) {
		contentType := Sniff(data)
		if _, ok := Types[contentType]; !ok {
			t.Skip()
		}
		parts, err := strip(contentType, data)
		if err != nil {
			if !errors.Is(err, ErrDamaged) {
				t.Errorf("refused as no picture's fault: %v", err)
			}
			return
		}
		got := bytes.Join(parts, nil)
		if contentType == "application/pdf" {
			if !bytes.Equal(got, data) {
				t.Error("a PDF changed")
			}
			return
		}
		if len(got) > len(data)+64 {
			t.Errorf("%d bytes became %d", len(data), len(got))
		}
		again, err := strip(contentType, got)
		if err != nil || !same(again, got) {
			t.Errorf("stripping it again changed it: %v", err)
		}
		// A bigger picture only takes longer to decode, so the time goes to small ones.
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil || cfg.Width*cfg.Height > 1<<16 {
			return
		}
		before, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return
		}
		after, _, err := image.Decode(bytes.NewReader(got))
		if err != nil {
			t.Fatalf("its picture no longer decodes: %v", err)
		}
		if !samePixels(before, after) {
			t.Error("its picture changed")
		}
	})
}
