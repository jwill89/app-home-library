package files

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/webp"
)

// secret stands in for what a picture must not say: it is in everything the test pictures
// carry that should go.
const secret = "38.8977N 77.0365W"

// scene is a small picture that is not the same any way it is turned.
func scene() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 40, 24))
	for y := range 24 {
		for x := range 40 {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 6), G: uint8(y * 10), B: uint8(x * y), A: 255})
		}
	}
	return img
}

// exifOf is EXIF as a camera writes it: the way up, then where it was taken.
func exifOf(order binary.AppendByteOrder, turn uint16) []byte {
	head := []byte("MM\x00*")
	if order == binary.AppendByteOrder(binary.LittleEndian) {
		head = []byte("II*\x00")
	}
	b := order.AppendUint32(head, 8)
	b = order.AppendUint16(b, 2)
	b = order.AppendUint16(b, 0x010E) // a description, kept after the directory
	b = order.AppendUint16(b, 2)
	b = order.AppendUint32(b, uint32(len(secret)))
	b = order.AppendUint32(b, 38)
	b = order.AppendUint16(b, exifOrientation)
	b = order.AppendUint16(b, 3)
	b = order.AppendUint32(b, 1)
	b = order.AppendUint16(b, turn)
	b = order.AppendUint16(b, 0)
	b = order.AppendUint32(b, 0)
	return append(b, secret...)
}

// segment is a JPEG segment of the marker's.
func segment(marker byte, body string) []byte { return jpegSegment(marker, []byte(body)) }

// photo is a JPEG as a phone writes one, lying as turn says, with profile as its colors'.
func photo(t testing.TB, turn uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, scene(), &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	plain := b.Bytes()
	return slices.Concat(plain[:2],
		segment(jpegAPP0, "JFIF\x00\x01\x02\x01\x01\x2c\x01\x2c\x02\x03"+secret+"!"), // 300 to the inch, and a thumbnail
		segment(jpegAPP0, "JFXX\x00\x10"+secret),
		segment(jpegAPP0+1, exifName+string(exifOf(binary.LittleEndian, turn))),
		segment(jpegAPP0+1, "http://ns.adobe.com/xap/1.0/\x00<x:xmpmeta>"+secret+"</x:xmpmeta>"),
		segment(jpegAPP0+2, iccName+"\x01\x01a profile"),
		segment(jpegAPP0+2, "MPF\x00"+secret),
		segment(jpegAPP0+13, "Photoshop 3.0\x00"+secret),
		segment(jpegCOM, secret),
		[]byte("stray "+secret), // which a decoder passes over
		plain[2:],
		[]byte("ftypmp42 "+secret), // a clip a phone puts after the picture
	)
}

// drawing is a PNG with what an editor and a camera write in one.
func drawing(t testing.TB, turn uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, scene()); err != nil {
		t.Fatal(err)
	}
	plain := b.Bytes()
	const start = len(pngSignature) + 8 + 13 + 4 // after IHDR
	return slices.Concat(plain[:start],
		pngChunk("pHYs", []byte{0, 0, 0x2e, 0x23, 0, 0, 0x2e, 0x23, 1}),
		pngChunk("tEXt", []byte("Comment\x00"+secret)),
		pngChunk("zTXt", []byte("Raw profile type exif\x00\x00"+secret)),
		pngChunk("iTXt", []byte("XML:com.adobe.xmp\x00\x00\x00\x00\x00"+secret)),
		pngChunk("tIME", []byte{0x07, 0xea, 12, 24, 1, 2, 3}),
		pngChunk("eXIf", exifOf(binary.BigEndian, turn)),
		pngChunk("vpAg", []byte(secret)),
		plain[start:],
		[]byte(secret),
	)
}

// webpChunk is a WebP's chunk, with the byte after an odd one.
func webpChunk(name, body string) []byte {
	b := binary.LittleEndian.AppendUint32([]byte(name), uint32(len(body)))
	return append(append(b, body...), make([]byte, len(body)%2)...)
}

func riff(chunks ...[]byte) []byte {
	body := slices.Concat(chunks...)
	b := binary.LittleEndian.AppendUint32([]byte("RIFF"), uint32(len(body)+4))
	return append(append(b, "WEBP"...), body...)
}

// lossless is a WebP picture 1 pixel wide and 150 high, all one color.
const lossless = "\x2f\x00\x40\x25\x10\x07\x10\x11\x11\x88\x88\xfe\x07"

// saved is a WebP as an editor saves one. A camera's EXIF opens as a JPEG's does in some.
func saved(turn uint16) []byte {
	const icc, size = 0x20, "\x00\x00\x00\x95\x00\x00" // 1 by 150, each less one
	return append(riff(
		webpChunk("VP8X", string([]byte{icc | webpEXIF | webpXMP, 0, 0, 0})+size),
		webpChunk("ICCP", "a profile"),
		webpChunk("VP8L", lossless),
		webpChunk("EXIF", exifName+string(exifOf(binary.LittleEndian, turn))),
		webpChunk("XMP ", secret),
		webpChunk("ABCD", secret),
	), secret...)
}

// stripped is data without what it says beside its picture.
func stripped(t testing.TB, contentType string, data []byte) []byte {
	t.Helper()
	parts, err := strip(contentType, data)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Join(parts, nil)
}

func decode(t testing.TB, contentType string, data []byte) image.Image {
	t.Helper()
	img, err := map[string]func([]byte) (image.Image, error){
		"image/jpeg": func(b []byte) (image.Image, error) { return jpeg.Decode(bytes.NewReader(b)) },
		"image/png":  func(b []byte) (image.Image, error) { return png.Decode(bytes.NewReader(b)) },
		"image/webp": func(b []byte) (image.Image, error) { return webp.Decode(bytes.NewReader(b)) },
	}[contentType](data)
	if err != nil {
		t.Fatalf("%s: %v", contentType, err)
	}
	return img
}

func samePixels(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return false
			}
		}
	}
	return true
}

// findTurn is the way up a picture says it goes, and whether it has EXIF at all.
func findTurn(contentType string, data []byte) (turn int, has bool) {
	mark, skip := map[string]string{"image/jpeg": exifName, "image/png": "eXIf", "image/webp": "EXIF"}[contentType], 0
	if contentType == "image/webp" {
		skip = 4 // the chunk's size
	}
	_, exif, has := bytes.Cut(data, []byte(mark))
	if !has {
		return 1, false
	}
	return turnOf(exif[skip:]), true
}

// Each kind of image keeps its picture to the pixel, its colors, its resolution and the way up
// it goes, and nothing else; and stripping it again changes nothing.
func TestStrip(t *testing.T) {
	for contentType, tc := range map[string]struct {
		make func(turn uint16) []byte
		kept []string
	}{
		"image/jpeg": {func(turn uint16) []byte { return photo(t, turn) }, []string{"JFIF\x00\x01\x02\x01\x01\x2c\x01\x2c\x00\x00", iccName + "\x01\x01a profile"}},
		"image/png":  {func(turn uint16) []byte { return drawing(t, turn) }, []string{"pHYs\x00\x00\x2e\x23"}},
		"image/webp": {saved, []string{"ICCP\x09\x00\x00\x00a profile"}},
	} {
		for turn := range uint16(10) { // 0 and 9 are no way up
			data := tc.make(turn)
			got := stripped(t, contentType, data)
			if bytes.Contains(got, []byte(secret)) || len(got) >= len(data) {
				t.Errorf("%s, turned %d: what it said is still there", contentType, turn)
			}
			for _, k := range tc.kept {
				if !bytes.Contains(got, []byte(k)) {
					t.Errorf("%s, turned %d: %q is gone", contentType, turn, k)
				}
			}
			if !samePixels(decode(t, contentType, data), decode(t, contentType, got)) {
				t.Errorf("%s, turned %d: the picture changed", contentType, turn)
			}
			want := int(turn)
			if turn < 1 || turn > 8 {
				want = 1
			}
			if is, has := findTurn(contentType, got); is != want || has != (want > 1) {
				t.Errorf("%s, turned %d: now turned %d, with EXIF %v", contentType, turn, is, has)
			}
			if again := stripped(t, contentType, got); !bytes.Equal(again, got) {
				t.Errorf("%s, turned %d: stripping it again changed it", contentType, turn)
			}
			if t.Failed() {
				return
			}
		}
	}
}

// A picture coded in several scans, with restart markers and an 0xFF in what it codes, is kept
// whole: each scan ends where the next segment begins, not at a byte that only looks like one.
func TestStripKeepsEveryScan(t *testing.T) {
	soi, eoi := []byte{0xFF, jpegSOI}, []byte{0xFF, jpegEOI}
	first := append(segment(jpegSOS, "first"), "ab\xff\x00cd\xff\xd0ef\xff\xd7gh"...)
	tables := segment(0xC4, "tables")
	second := append(segment(jpegSOS, "second"), "ij\xff\x00"...)
	want := slices.Concat(soi, first, tables, second, eoi)
	data := slices.Concat(soi, first, segment(jpegCOM, secret), tables, []byte{0xFF, 0xFF}, second, eoi, []byte(secret))
	if got := stripped(t, "image/jpeg", data); !bytes.Equal(got, want) {
		t.Errorf("kept %q, want %q", got, want)
	}
}

// A picture cut short keeps what there is of it, as a browser draws it, still without the
// rest; one with no picture to make out is damaged.
func TestStripCutShort(t *testing.T) {
	for contentType, data := range map[string][]byte{
		"image/jpeg": photo(t, 6), "image/png": drawing(t, 6), "image/webp": saved(6),
	} {
		whole, kept := stripped(t, contentType, data), 0
		for n := range data {
			parts, err := strip(contentType, data[:n])
			if err != nil {
				if !errors.Is(err, ErrDamaged) {
					t.Fatalf("%s cut at %d: %v", contentType, n, err)
				}
				continue
			}
			kept++
			got := bytes.Join(parts, nil)
			if bytes.Contains(got, []byte(secret)) || len(got) > len(whole) {
				t.Errorf("%s cut at %d keeps more than its picture", contentType, n)
			}
		}
		if kept == 0 {
			t.Errorf("%s: no cut picture is kept", contentType)
		}
	}
}

func TestStripRefusesDamaged(t *testing.T) {
	for name, tc := range map[string]struct{ contentType, data string }{
		"a JPEG with no picture":        {"image/jpeg", "\xff\xd8\xff\xe1\x00\x04ab\xff\xd9"},
		"a JPEG begun in another":       {"image/jpeg", "\xff\xd8\xff\xd8\xff\xda\x00\x02ab\xff\xd9"},
		"a PNG with no picture":         {"image/png", pngSignature + string(pngChunk("IEND", nil))},
		"a WebP with no picture":        {"image/webp", string(riff(webpChunk("EXIF", secret)))},
		"a WebP with a short header":    {"image/webp", string(riff(webpChunk("VP8X", "\x08"), webpChunk("VP8L", lossless)))},
		"a JPEG that is something else": {"image/jpeg", "not a picture"},
	} {
		if _, err := strip(tc.contentType, []byte(tc.data)); !errors.Is(err, ErrDamaged) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// An image is kept without what it says beside its picture, and its size is what is kept; a PDF
// is kept as it came, whatever is in it.
func TestSaveStripsImages(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for contentType, data := range map[string][]byte{
		"image/jpeg": photo(t, 6), "image/png": drawing(t, 1), "image/webp": saved(3),
		"application/pdf": []byte("%PDF-1.7\n%" + secret + strings.Repeat("\n%", 600)),
	} {
		want := data
		if contentType != "application/pdf" {
			want = stripped(t, contentType, data)
		}
		name, kind, size, err := store.Save(bytes.NewReader(data), int64(len(data)))
		if err != nil || kind != contentType {
			t.Fatalf("%s: kept as %q: %v", contentType, kind, err)
		}
		got, err := os.ReadFile(filepath.Join(store.Dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) || size != int64(len(got)) {
			t.Errorf("%s: %d bytes kept and %d said, of %d", contentType, len(got), size, len(want))
		}
		// The limit is on what was sent.
		if _, _, _, err := store.Save(bytes.NewReader(data), int64(len(data))-1); !errors.Is(err, ErrTooLarge) {
			t.Errorf("%s over the limit: %v", contentType, err)
		}
	}
	if _, _, _, err := store.Save(strings.NewReader("\xff\xd8\xff\xe0\x00\x02"), 500); !errors.Is(err, ErrDamaged) {
		t.Errorf("a damaged image: %v", err)
	}
	if kept, err := os.ReadDir(store.Dir); err != nil || len(kept) != 4 {
		t.Errorf("%d files kept: %v", len(kept), err)
	}
}

// A stored image is stripped in its place, over what an interrupted try left, and left alone
// once it is done; one that can't be made out stays as it is.
func TestStripStored(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const name, broken = "abcdefghijklmnopqrstuvwxyz.jpg", "zyxwvutsrqponmlkjihgfedcba.png"
	path := filepath.Join(store.Dir, name)
	data := photo(t, 8)
	want := stripped(t, "image/jpeg", data)
	for file, content := range map[string][]byte{name: data, ".strip-" + name: []byte("half a pict"), broken: []byte("no picture")} {
		if err := os.WriteFile(filepath.Join(store.Dir, file), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var before os.FileInfo
	for try := range 2 {
		size, err := store.Strip(name)
		if err != nil || size != int64(len(want)) {
			t.Fatalf("try %d: %d bytes, %v", try, size, err)
		}
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("try %d: %d bytes there, %v", try, len(got), err)
		}
		now, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if try > 0 && !os.SameFile(before, now) {
			t.Error("a stripped file was written again")
		}
		before = now
	}
	if _, err := store.Strip(broken); !errors.Is(err, ErrDamaged) {
		t.Errorf("a file that is no picture: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(store.Dir, broken)); err != nil || string(got) != "no picture" {
		t.Errorf("a file that is no picture is now %q: %v", got, err)
	}
	if _, err := store.Strip("missing" + name[7:]); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing file: %v", err)
	}
	if _, err := store.Strip("../" + name); err == nil {
		t.Error("a name outside the store was taken")
	}
	if kept, err := os.ReadDir(store.Dir); err != nil || len(kept) != 2 {
		t.Errorf("%d files there: %v", len(kept), err)
	}
}
