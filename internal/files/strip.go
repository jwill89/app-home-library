package files

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"math"
)

// ErrDamaged is a file that begins as an image but holds no picture that can be made out, so
// nothing can say what else is in it.
var ErrDamaged = errors.New("image damaged")

// strip is a JPEG, PNG or WebP image without what it says beside its picture: where and when it
// was taken and on what (EXIF, XMP, IPTC), its comments, the small copies of itself it carries,
// and anything after its end, where phones put a clip or a second picture. Only what a picture
// is drawn from is kept, and kept as it is, so it loses no quality: its pixels, its colors'
// profile, its resolution, and the way up it goes, which is all that is left of its EXIF.
//
// It comes back in parts, most of them slices of data, to be read one after another. A file of
// any other type is itself. Stripping what is stripped changes nothing.
func strip(contentType string, data []byte) ([][]byte, error) {
	switch contentType {
	case "image/jpeg":
		return stripJPEG(data)
	case "image/png":
		return stripPNG(data)
	case "image/webp":
		return stripWebP(data)
	}
	return [][]byte{data}, nil
}

// JPEG's markers, each written after an 0xFF byte.
const (
	jpegTEM  = 0x01
	jpegRST0 = 0xD0
	jpegRST7 = 0xD7
	jpegSOI  = 0xD8
	jpegEOI  = 0xD9
	jpegSOS  = 0xDA
	jpegAPP0 = 0xE0
	jpegAPPF = 0xEF
	jpegCOM  = 0xFE
)

// The names an application's segment opens with, for those looked into.
const (
	jfifName  = "JFIF\x00"
	exifName  = "Exif\x00\x00"
	iccName   = "ICC_PROFILE\x00"
	adobeName = "Adobe"
)

// stripJPEG keeps a JPEG's segments but for its comments and the applications' (APP0 to APP15),
// of which it keeps the three a picture is drawn by: its resolution (JFIF, without its
// thumbnail), its color profile, and how its colors are coded (Adobe). Bytes between segments
// go, as a decoder passes them over, and so does everything past the picture's end.
func stripJPEG(data []byte) ([][]byte, error) {
	if len(data) < 2 || data[0] != 0xFF || data[1] != jpegSOI {
		return nil, ErrDamaged
	}
	parts := [][]byte{data[:2]}
	exif, scanned := false, false // whether its EXIF and its picture have been met
	// cut answers a JPEG that ends too soon: what there is of its picture, if it had begun.
	cut := func() ([][]byte, error) {
		if !scanned {
			return nil, ErrDamaged
		}
		return parts, nil
	}
	for at := 2; ; {
		// The next marker: an 0xFF, or a run of them, and the byte after.
		i := bytes.IndexByte(data[at:], 0xFF)
		if i < 0 {
			return cut()
		}
		at += i
		for at+1 < len(data) && data[at+1] == 0xFF {
			at++
		}
		if at+2 > len(data) {
			return cut()
		}
		start, marker := at, data[at+1]
		at += 2
		switch {
		case marker == jpegEOI:
			if !scanned {
				return nil, ErrDamaged
			}
			return append(parts, data[start:at]), nil
		case marker == jpegSOI:
			return nil, ErrDamaged // a picture begun inside another, which no decoder takes
		case marker == 0x00 || marker == jpegTEM || (marker >= jpegRST0 && marker <= jpegRST7):
			continue // no segment, and nothing outside a scan
		}
		if at+2 > len(data) {
			return cut()
		}
		n := int(binary.BigEndian.Uint16(data[at:]))
		if n < 2 || at+n > len(data) {
			return cut()
		}
		body := data[at+2 : at+n]
		at += n
		switch {
		case marker == jpegSOS:
			scanned = true
			at = scanEnd(data, at)
			parts = append(parts, data[start:at])
		case marker == jpegAPP0 && bytes.HasPrefix(body, []byte(jfifName)):
			parts = append(parts, plainJFIF(body))
		case marker == jpegAPP0+1 && bytes.HasPrefix(body, []byte(exifName)):
			if t := turnOf(body[len(exifName):]); t > 1 && !exif {
				parts = append(parts, jpegSegment(marker, []byte(exifName), exifTurn(t)))
			}
			exif = true
		case marker == jpegAPP0+2 && bytes.HasPrefix(body, []byte(iccName)),
			marker == jpegAPP0+14 && bytes.HasPrefix(body, []byte(adobeName)):
			parts = append(parts, data[start:at])
		case marker == jpegCOM || (marker >= jpegAPP0 && marker <= jpegAPPF):
		default:
			parts = append(parts, data[start:at])
		}
	}
}

// scanEnd is where the coded picture that begins at start ends: at the next marker that isn't one
// of its own, which are an 0xFF it means as itself (0xFF00) and the restart markers.
func scanEnd(data []byte, start int) int {
	for at := start; ; {
		i := bytes.IndexByte(data[at:], 0xFF)
		if i < 0 || at+i+1 >= len(data) {
			return len(data)
		}
		at += i
		if next := data[at+1]; next != 0x00 && (next < jpegRST0 || next > jpegRST7) {
			return at
		}
		at += 2
	}
}

// plainJFIF is a JFIF segment with its version and resolution alone: its thumbnail is a small
// copy of the picture, which an editor may have left as it was before.
func plainJFIF(body []byte) []byte {
	kept := make([]byte, 14) // ending in the thumbnail's width and height, none
	copy(kept[:12], body)
	return jpegSegment(jpegAPP0, kept)
}

// jpegSegment is a segment of the marker's, holding body, which is short.
func jpegSegment(marker byte, body ...[]byte) []byte {
	whole := bytes.Join(body, nil)
	out := binary.BigEndian.AppendUint16([]byte{0xFF, marker}, uint16(len(whole)+2)) //nolint:gosec // a few dozen bytes
	return append(out, whole...)
}

const pngSignature = "\x89PNG\r\n\x1a\n"

// pngKept are the chunks a PNG's picture is drawn from beyond those every PNG must have: its
// transparency, its colors, its resolution and, moving, its frames. Text (tEXt, zTXt, iTXt),
// EXIF, the time and whatever an app added of its own are not among them.
var pngKept = map[string]bool{
	"tRNS": true, "bKGD": true, "sBIT": true, "pHYs": true,
	"gAMA": true, "cHRM": true, "sRGB": true, "iCCP": true, "cICP": true,
	"mDCV": true, "mDCv": true, "cLLI": true, "cLLi": true,
	"acTL": true, "fcTL": true, "fdAT": true,
}

// stripPNG keeps a PNG's own chunks, those a decoder must know (whose names begin with a
// capital) and pngKept, up to its end.
func stripPNG(data []byte) ([][]byte, error) {
	rest, ok := bytes.CutPrefix(data, []byte(pngSignature))
	if !ok {
		return nil, ErrDamaged
	}
	parts := [][]byte{data[:len(pngSignature)]}
	exif, pictured := false, false
	const head, tail = 8, 4 // a chunk's length and name, then its data, then its checksum
	for len(rest) >= head {
		name := string(rest[4:head])
		size := int64(binary.BigEndian.Uint32(rest)) + head + tail
		if size > int64(len(rest)) {
			// The file ends inside this chunk: what there is of its picture is still a picture.
			if name == "IDAT" {
				return append(parts, rest), nil
			}
			break
		}
		chunk := rest[:size]
		rest = rest[size:]
		switch {
		case name == "eXIf":
			if t := turnOf(chunk[head : size-tail]); t > 1 && !exif {
				parts = append(parts, pngChunk(name, exifTurn(t)))
			}
			exif = true
		case pngKept[name] || (name[0] >= 'A' && name[0] <= 'Z'):
			pictured = pictured || name == "IDAT"
			parts = append(parts, chunk)
		}
		if name == "IEND" {
			break
		}
	}
	if !pictured {
		return nil, ErrDamaged
	}
	return parts, nil
}

func pngChunk(name string, body []byte) []byte {
	out := binary.BigEndian.AppendUint32(nil, uint32(len(body))) //nolint:gosec // a few dozen bytes
	out = append(append(out, name...), body...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[4:]))
}

// The length of what a WebP's VP8X chunk holds, and the flags in it that say the file has EXIF
// and XMP.
const (
	webpExtended = 10
	webpEXIF     = 0x08
	webpXMP      = 0x04
)

// stripWebP keeps the chunks a WebP's picture is in and its color profile, and has its
// header say what is left.
func stripWebP(data []byte) ([][]byte, error) {
	const header, head = 12, 8 // RIFF, the size of the rest, WEBP; then each chunk's name and size
	if len(data) < header || string(data[:4]) != "RIFF" || string(data[8:header]) != "WEBP" {
		return nil, ErrDamaged
	}
	rest := data[header:]
	if size := int64(binary.LittleEndian.Uint32(data[4:])) - 4; size >= 0 && size < int64(len(rest)) {
		rest = rest[:size] // what follows is no part of it
	}
	riff := []byte("RIFF\x00\x00\x00\x00WEBP")
	parts := [][]byte{riff}
	var flags []byte    // the VP8X chunk's, once it is kept
	missing := int64(0) // how much of its last chunk a file cut short lacks, which its size still counts
	exif, pictured := false, false
	for len(rest) >= head {
		name := string(rest[:4])
		size := head + int64(binary.LittleEndian.Uint32(rest[4:]))
		whole := size + size%2 // a chunk of an odd size has a byte after it
		chunk := rest[:min(whole, int64(len(rest)))]
		cut := size > int64(len(rest))
		rest = rest[len(chunk):]
		switch name {
		case "VP8 ", "VP8L", "ANMF":
			pictured = true
			parts = append(parts, chunk)
			if cut {
				missing = whole - int64(len(chunk))
			}
		case "ALPH", "ANIM", "ICCP":
			if !cut {
				parts = append(parts, chunk)
			}
		case "VP8X":
			if cut || size < head+webpExtended || flags != nil {
				return nil, ErrDamaged
			}
			kept := bytes.Clone(chunk)
			flags = kept[head : head+1]
			flags[0] &^= webpEXIF | webpXMP
			parts = append(parts, kept)
		case "EXIF":
			if cut || exif || flags == nil {
				continue // cut short, or where no decoder looks for it
			}
			exif = true
			if t := turnOf(bytes.TrimPrefix(chunk[head:size], []byte(exifName))); t > 1 {
				flags[0] |= webpEXIF
				kept := exifTurn(t)
				parts = append(parts, append(binary.LittleEndian.AppendUint32([]byte(name), uint32(len(kept))), kept...)) //nolint:gosec // a few dozen bytes
			}
		}
	}
	if !pictured {
		return nil, ErrDamaged
	}
	binary.LittleEndian.PutUint32(riff[4:], uint32(min(length(parts)-head+missing, math.MaxUint32))) //nolint:gosec // held to what fits
	return parts, nil
}

// exifOrientation is the EXIF field that says which way up a picture goes, from 1, as it is, to
// 8.
const exifOrientation = 0x0112

// turnOf is the orientation in EXIF's first directory, 1 when it says none.
func turnOf(exif []byte) int {
	var order binary.ByteOrder
	switch {
	case len(exif) < 8:
		return 1
	case string(exif[:4]) == "II*\x00":
		order = binary.LittleEndian
	case string(exif[:4]) == "MM\x00*":
		order = binary.BigEndian
	default:
		return 1
	}
	at := int64(order.Uint32(exif[4:]))
	if at+2 > int64(len(exif)) {
		return 1
	}
	entries := exif[at+2:]
	for range order.Uint16(exif[at:]) {
		if len(entries) < 12 {
			return 1
		}
		if order.Uint16(entries) == exifOrientation {
			if v := int(order.Uint16(entries[8:])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
		entries = entries[12:]
	}
	return 1
}

// exifTurn is EXIF that says which way up a picture goes and nothing else.
func exifTurn(turn int) []byte {
	up := byte(turn) //nolint:gosec // from 1 to 8
	return []byte{
		'M', 'M', 0, 42, 0, 0, 0, 8, // big-endian, and the first directory at byte 8
		0, 1, // one field:
		exifOrientation >> 8, exifOrientation & 0xFF, 0, 3, 0, 0, 0, 1, 0, up, 0, 0, // one short number
		0, 0, 0, 0, // and no other directory
	}
}

// length is how many bytes parts are together.
func length(parts [][]byte) int64 {
	n := int64(0)
	for _, p := range parts {
		n += int64(len(p))
	}
	return n
}

// same reports whether parts are data, unchanged.
func same(parts [][]byte, data []byte) bool {
	if length(parts) != int64(len(data)) {
		return false
	}
	for _, p := range parts {
		if !bytes.Equal(p, data[:len(p)]) {
			return false
		}
		data = data[len(p):]
	}
	return true
}
