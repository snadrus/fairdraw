// Package pdfio reads and writes the small subset of PDF that engineering
// drawings in this prototype need: vector graphics, WinAnsi text, and Flate
// streams. It is pure Go (no CGo) and has no third-party dependencies.
package pdfio

import (
	"bytes"
	"fmt"
	"strings"
)

// RGB is a stroke or fill color in 0–1 components.
type RGB struct{ R, G, B float64 }

// Doc is a multi-page PDF being built.
type Doc struct {
	pages []*Page
}

// Page is one page in PDF user space (points, origin bottom-left, y up).
type Page struct {
	W, H    float64
	font    string
	content bytes.Buffer
	images  []pdfImage
}

type pdfImage struct {
	name   string
	w, h   int
	flate  []byte
	rawLen int
}

// AddPage appends a page of the given size in points.
func (d *Doc) AddPage(w, h float64) *Page {
	p := &Page{W: w, H: h}
	d.pages = append(d.pages, p)
	return p
}

// Line draws a straight stroke.
func (p *Page) Line(x1, y1, x2, y2, width float64, col RGB, dash []float64) {
	fmt.Fprintf(&p.content, "%s %.3f w %.3f %.3f %.3f RG %.3f %.3f m %.3f %.3f l S\n",
		dashOp(dash), width, col.R, col.G, col.B, x1, y1, x2, y2)
}

// Rect draws an axis-aligned rectangle. op is "S" (stroke), "f" (fill), or "B".
func (p *Page) Rect(x, y, w, h, width float64, stroke, fill RGB, op string) {
	fmt.Fprintf(&p.content, "%.3f w %.3f %.3f %.3f RG %.3f %.3f %.3f rg %.3f %.3f %.3f %.3f re %s\n",
		width, stroke.R, stroke.G, stroke.B, fill.R, fill.G, fill.B, x, y, w, h, op)
}

// Circle approximates a circle with four cubic Bézier curves.
func (p *Page) Circle(cx, cy, r, width float64, stroke, fill RGB, op string) {
	const k = 0.5522847498
	fmt.Fprintf(&p.content, "%.3f w %.3f %.3f %.3f RG %.3f %.3f %.3f rg %.3f %.3f m\n",
		width, stroke.R, stroke.G, stroke.B, fill.R, fill.G, fill.B, cx+r, cy)
	fmt.Fprintf(&p.content, "%.3f %.3f %.3f %.3f %.3f %.3f c\n", cx+r, cy+k*r, cx+k*r, cy+r, cx, cy+r)
	fmt.Fprintf(&p.content, "%.3f %.3f %.3f %.3f %.3f %.3f c\n", cx-k*r, cy+r, cx-r, cy+k*r, cx-r, cy)
	fmt.Fprintf(&p.content, "%.3f %.3f %.3f %.3f %.3f %.3f c\n", cx-r, cy-k*r, cx-k*r, cy-r, cx, cy-r)
	fmt.Fprintf(&p.content, "%.3f %.3f %.3f %.3f %.3f %.3f c %s\n", cx+k*r, cy-r, cx+r, cy-k*r, cx+r, cy, op)
}

// Polyline strokes a chain of points.
func (p *Page) Polyline(pts [][2]float64, width float64, col RGB, dash []float64) {
	if len(pts) < 2 {
		return
	}
	fmt.Fprintf(&p.content, "%s %.3f w %.3f %.3f %.3f RG %.3f %.3f m\n",
		dashOp(dash), width, col.R, col.G, col.B, pts[0][0], pts[0][1])
	for _, pt := range pts[1:] {
		fmt.Fprintf(&p.content, "%.3f %.3f l\n", pt[0], pt[1])
	}
	p.content.WriteString("S\n")
}

// UseFont selects the font resource name used by later Text calls.
// The full-document writer always defines /F1. Stamp overlays define /Fd.
func (p *Page) UseFont(name string) { p.font = name }

// Stream returns the accumulated content stream.
func (p *Page) Stream() string { return p.content.String() }

func (p *Page) fontName() string {
	if p.font == "" {
		return "F1"
	}
	return p.font
}

// Text draws a WinAnsi string with Helvetica at the baseline origin.
func (p *Page) Text(x, y, size float64, s string, col RGB) {
	fmt.Fprintf(&p.content, "BT /%s %.3f Tf %.3f %.3f %.3f rg 1 0 0 1 %.3f %.3f Tm %s Tj ET\n",
		p.fontName(), size, col.R, col.G, col.B, x, y, pdfLiteral(s))
}

// DrawImage paints a Flate-encoded RGB image into the rectangle.
// rgb is tightly packed 8-bit RGB, length w*h*3, origin top-left.
func (p *Page) DrawImage(name string, rgb []byte, w, h int, x, y, dw, dh float64) {
	if w <= 0 || h <= 0 || len(rgb) < w*h*3 {
		return
	}
	// PDF images are bottom-up. Flip rows so the picture is upright.
	flipped := make([]byte, w*h*3)
	stride := w * 3
	for row := 0; row < h; row++ {
		copy(flipped[(h-1-row)*stride:(h-row)*stride], rgb[row*stride:(row+1)*stride])
	}
	p.images = append(p.images, pdfImage{name: name, w: w, h: h, flate: zlibWrap(flipped)})
	fmt.Fprintf(&p.content, "q %.3f 0 0 %.3f %.3f %.3f cm /%s Do Q\n", dw, dh, x, y, name)
}

// Bytes serializes the document.
func (d *Doc) Bytes() []byte {
	if len(d.pages) == 0 {
		d.AddPage(612, 792)
	}
	// Object layout: 1 catalog, 2 pages, 3 Helvetica, then each page's
	// dictionary, content stream, and images.
	var body bytes.Buffer
	body.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	offsets := []int{0} // index == object number; 0 unused

	writeObj := func(payload string) {
		offsets = append(offsets, body.Len())
		fmt.Fprintf(&body, "%d 0 obj\n%s\nendobj\n", len(offsets)-1, payload)
	}
	writeStream := func(dict string, data []byte) {
		offsets = append(offsets, body.Len())
		n := len(offsets) - 1
		fmt.Fprintf(&body, "%d 0 obj\n%s\nstream\n", n, dict)
		body.Write(data)
		body.WriteString("\nendstream\nendobj\n")
	}

	// We need page object numbers before the pages tree. Precompute.
	// Object 1 catalog, 2 pages, 3 font.
	// Next free = 4.
	next := 4
	pageObj := make([]int, len(d.pages))
	contentObj := make([]int, len(d.pages))
	imageObjs := make([][]int, len(d.pages))
	for i, p := range d.pages {
		pageObj[i] = next
		next++
		contentObj[i] = next
		next++
		for range p.images {
			imageObjs[i] = append(imageObjs[i], next)
			next++
		}
	}

	kids := ""
	for i, n := range pageObj {
		if i > 0 {
			kids += " "
		}
		kids += fmt.Sprintf("%d 0 R", n)
	}
	writeObj(fmt.Sprintf("<< /Type /Catalog /Pages 2 0 R >>"))
	writeObj(fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(d.pages), kids))
	writeObj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")

	for i, p := range d.pages {
		stream := zlibWrap(p.content.Bytes())

		xobj := ""
		if len(p.images) > 0 {
			xobj = " /XObject <<"
			for j, im := range p.images {
				xobj += fmt.Sprintf(" /%s %d 0 R", im.name, imageObjs[i][j])
			}
			xobj += " >>"
		}
		pageDict := fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.3f %.3f] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >>%s >> >>",
			p.W, p.H, contentObj[i], xobj)
		// Objects must be written in number order. page obj then content then images.
		writeObj(pageDict)
		writeStream(fmt.Sprintf("<< /Length %d /Filter /FlateDecode >>", len(stream)), stream)
		for _, im := range p.images {
			writeStream(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>",
				im.w, im.h, len(im.flate)), im.flate)
		}
	}

	xrefAt := body.Len()
	size := len(offsets)
	fmt.Fprintf(&body, "xref\n0 %d\n", size)
	fmt.Fprintf(&body, "0000000000 65535 f \n")
	for i := 1; i < size; i++ {
		fmt.Fprintf(&body, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&body, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", size, xrefAt)
	return body.Bytes()
}

func dashOp(dash []float64) string {
	if len(dash) == 0 {
		return "[] 0 d"
	}
	var b strings.Builder
	b.WriteByte('[')
	for i, v := range dash {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%.3f", v)
	}
	b.WriteString("] 0 d")
	return b.String()
}
