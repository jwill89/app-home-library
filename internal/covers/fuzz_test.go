package covers

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"regexp"
	"testing"
)

// FuzzProcess makes covers of made-up pictures, starting from a small one of each kind Go
// writes and a WebP. A picture is refused as one, or its files are made: none empty, none
// larger than a master is, and a color the shelf can paint a spine in.
func FuzzProcess(f *testing.F) {
	img := image.NewNRGBA(image.Rect(0, 0, 12, minHeight))
	for i := range img.Pix {
		img.Pix[i] = uint8(i * 7)
	}
	pal := image.NewPaletted(img.Bounds(), color.Palette{color.Black, color.White, color.Transparent})
	var asPNG, asJPEG, asGIF bytes.Buffer
	if err := errors.Join(png.Encode(&asPNG, img), jpeg.Encode(&asJPEG, img, nil), gif.Encode(&asGIF, pal, nil)); err != nil {
		f.Fatal(err)
	}
	f.Add(asPNG.Bytes())
	f.Add(asJPEG.Bytes())
	f.Add(asGIF.Bytes())
	// A WebP 1 pixel wide and 150 high, all one color.
	f.Add([]byte("RIFF\x1a\x00\x00\x00WEBPVP8L\x0d\x00\x00\x00\x2f\x00\x40\x25\x10\x07\x10\x11\x11\x88\x88\xfe\x07\x00"))

	store, err := NewStore(f.TempDir())
	if err != nil {
		f.Fatal(err)
	}
	colorRe := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	f.Fuzz(func(t *testing.T, data []byte) {
		// A bigger picture is allowed and only takes longer to decode, so the time goes to
		// small ones.
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil && cfg.Width*cfg.Height > 1<<16 {
			t.Skip()
		}
		made, err := store.Process(t.Context(), bytes.NewReader(data))
		if err != nil {
			if !errors.Is(err, ErrUnsupported) && !errors.Is(err, ErrTooLarge) && !errors.Is(err, ErrTooSmall) {
				t.Errorf("refused as no picture's fault: %v", err)
			}
			return
		}
		if made.Width < 1 || made.Height < 1 || made.Width > masterMax || made.Height > masterMax {
			t.Errorf("a master of %d by %d", made.Width, made.Height)
		}
		if len(made.Files["master.jpg"]) == 0 {
			t.Error("no master")
		}
		for name, file := range made.Files {
			if len(file) == 0 {
				t.Errorf("%s is empty", name)
			}
		}
		if c := made.Files[colorFile]; !colorRe.Match(c) {
			t.Errorf("a spine's color of %q", c)
		}
	})
}
