package main

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/png"
	"strings"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/inconsolata"
	"golang.org/x/image/math/fixed"
)

// The pictures are drawn small, in a bitmap font 8 pixels wide, and enlarged whole pixels at a
// time.
const (
	charW = 8
	lineH = 17
)

var (
	ink   = color.RGBA{0x22, 0x22, 0x22, 0xff}
	cream = color.RGBA{0xfb, 0xf8, 0xf0, 0xff}
	// cloth is the covers' colors, each dark enough for the cream title on it.
	cloth = []color.RGBA{
		{0x2f, 0x4b, 0x6e, 0xff}, {0x7a, 0x32, 0x32, 0xff}, {0x2f, 0x5d, 0x46, 0xff}, {0x5a, 0x3e, 0x75, 0xff},
		{0x7d, 0x52, 0x1f, 0xff}, {0x1f, 0x5f, 0x66, 0xff}, {0x4a, 0x4a, 0x55, 0xff}, {0x85, 0x3d, 0x5c, 0xff},
	}
)

// drawCover is a book's front: its title and author, on the cloth its title picks.
func drawCover(title, author string) ([]byte, error) {
	h := fnv.New32a()
	_, _ = h.Write([]byte(title)) // a hash never fails
	const w = 136
	img := image.NewRGBA(image.Rect(0, 0, w, 204))
	fill(img, img.Bounds(), cloth[int(h.Sum32()%8)])
	fill(img, image.Rect(8, 8, w-8, 10), cream)
	fill(img, image.Rect(8, 194, w-8, 196), cream)
	centered := func(face font.Face, y int, lines []string) {
		for i, line := range lines {
			write(img, face, cream, (w-len(line)*charW)/2, y+i*lineH, line)
		}
	}
	centered(inconsolata.Bold8x16, 34, wrap(title, (w-16)/charW))
	by := wrap(author, (w-16)/charW)
	centered(inconsolata.Regular8x16, 186-(len(by)-1)*lineH, by)
	return enlarge(img, 4)
}

// drawPage is a page of typing, as a phone photographs one.
func drawPage(heading, text string) ([]byte, error) {
	const w = 340
	img := image.NewRGBA(image.Rect(0, 0, w, 440))
	fill(img, img.Bounds(), cream)
	write(img, inconsolata.Bold8x16, ink, 24, 40, heading)
	for i, line := range wrap(text, (w-48)/charW) {
		write(img, inconsolata.Regular8x16, ink, 24, 70+i*lineH, line)
	}
	return enlarge(img, 3)
}

func fill(img *image.RGBA, r image.Rectangle, c color.Color) {
	draw.Draw(img, r, image.NewUniform(c), image.Point{}, draw.Src)
}

func write(img *image.RGBA, face font.Face, c color.Color, x, y int, s string) {
	(&font.Drawer{Dst: img, Src: image.NewUniform(c), Face: face, Dot: fixed.P(x, y)}).DrawString(s)
}

func enlarge(img *image.RGBA, by int) ([]byte, error) {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()*by, b.Dy()*by))
	draw.NearestNeighbor.Scale(out, out.Bounds(), img, b, draw.Src, nil)
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// wrap breaks text at its spaces into lines of at most n characters; a longer word has a line of
// its own.
func wrap(text string, n int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		switch {
		case line == "":
			line = word
		case len(line)+1+len(word) <= n:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	return append(lines, line)
}

// writePDF is a one-page PDF of the text, in Courier, which every reader has.
func writePDF(heading, text string) []byte {
	escape := strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace
	var page strings.Builder
	fmt.Fprintf(&page, "BT /F1 14 Tf 72 720 Td (%s) Tj /F1 11 Tf 0 -28 Td 15 TL\n", escape(heading))
	for _, line := range wrap(text, 70) {
		fmt.Fprintf(&page, "(%s) Tj T*\n", escape(line))
	}
	page.WriteString("ET")
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	var at []int
	for i, object := range []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", page.Len(), page.String()),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Courier >>",
	} {
		at = append(at, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(at)+1)
	for _, n := range at {
		fmt.Fprintf(&b, "%010d 00000 n \n", n)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(at)+1, xref)
	return b.Bytes()
}
