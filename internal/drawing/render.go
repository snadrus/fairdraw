package drawing

import (
	"bytes"
	"fmt"
	"math"
	"strings"

	"github.com/snadrus/fairdraw/internal/pdfio"
)

type stroke struct {
	r, g, b float64
	width   float64 // inches
	dash    []float64
}

func strokeOf(st Style) stroke {
	switch st {
	case StyleBorder:
		return stroke{0.08, 0.09, 0.11, 0.018, nil}
	case StyleVisible:
		return stroke{0.08, 0.10, 0.13, 0.015, nil}
	case StyleThin:
		return stroke{0.12, 0.16, 0.20, 0.007, nil}
	case StyleCenter:
		return stroke{0.12, 0.28, 0.48, 0.006, []float64{0.14, 0.04, 0.03, 0.04}}
	case StyleHidden:
		return stroke{0.15, 0.18, 0.22, 0.007, []float64{0.08, 0.05}}
	case StyleDim:
		return stroke{0.10, 0.13, 0.16, 0.0065, nil}
	case StyleHatch:
		return stroke{0.28, 0.33, 0.38, 0.004, nil}
	default:
		return stroke{0.08, 0.10, 0.13, 0.012, nil}
	}
}

func classOf(st Style) string {
	if st == "" {
		return "visible"
	}
	return string(st)
}

// RenderSVG writes the sheet. Balloon marks are not included; the UI draws those.
func (s *Sheet) RenderSVG() []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %.4f %.4f\" data-margin=\"%.4f\" width=\"%.4fin\" height=\"%.4fin\">\n",
		s.PageW, s.PageH, s.Margin, s.PageW, s.PageH)
	b.WriteString(`<style>
.border{stroke:#14181d;stroke-width:0.018;fill:none}
.visible{stroke:#14181d;stroke-width:0.015;fill:none}
.thin{stroke:#24303a;stroke-width:0.007;fill:none}
.center{stroke:#1d4e89;stroke-width:0.006;fill:none;stroke-dasharray:0.14 0.04 0.03 0.04}
.hidden{stroke:#24303a;stroke-width:0.007;fill:none;stroke-dasharray:0.08 0.05}
.dim{stroke:#1c2430;stroke-width:0.0065;fill:none}
.hatch{stroke:#5c6b7a;stroke-width:0.004;fill:none}
text{font-family:Helvetica,Arial,sans-serif;fill:#14181d}
.t-dim{font-family:Helvetica,Arial,sans-serif}
.t-note{font-family:Helvetica,Arial,sans-serif}
.t-title{font-family:Helvetica,Arial,sans-serif}
.t-zone{font-family:Helvetica,Arial,sans-serif}
.t-ignore{font-family:Helvetica,Arial,sans-serif}
.t-tol{font-family:Helvetica,Arial,sans-serif}
</style>`)
	fmt.Fprintf(&b, `<rect x="0" y="0" width="%.4f" height="%.4f" fill="#f7f4ee"/>`, s.PageW, s.PageH)
	if s.TitleBlock.W > 0 {
		tb := s.TitleBlock
		fmt.Fprintf(&b, `<rect id="titleblock" x="%.4f" y="%.4f" width="%.4f" height="%.4f" fill="none" stroke="none"/>`, tb.X, tb.Y, tb.W, tb.H)
	}
	for _, seg := range s.Segs {
		fmt.Fprintf(&b, `<line x1="%.4f" y1="%.4f" x2="%.4f" y2="%.4f" class="%s"/>`,
			seg.X1, seg.Y1, seg.X2, seg.Y2, classOf(seg.Style))
	}
	for _, c := range s.Circles {
		fmt.Fprintf(&b, `<circle cx="%.4f" cy="%.4f" r="%.4f" class="%s"/>`, c.CX, c.CY, c.R, classOf(c.Style))
	}
	for _, p := range s.Polys {
		b.WriteString(`<polyline points="`)
		for i, pt := range p.Pts {
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%.4f,%.4f", pt[0], pt[1])
		}
		fmt.Fprintf(&b, `" class="%s"/>`, classOf(p.Style))
	}
	for _, t := range s.Texts {
		anchor := "start"
		switch t.Align {
		case "middle":
			anchor = "middle"
		case "end":
			anchor = "end"
		}
		role := t.Role
		if role == "" {
			role = "dim"
		}
		fmt.Fprintf(&b, `<text x="%.4f" y="%.4f" font-size="%.4f" text-anchor="%s" class="t-%s">%s</text>`,
			t.X, t.Y, t.Size, anchor, role, xmlEscape(t.S))
	}
	b.WriteString("\n</svg>\n")
	return b.Bytes()
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// RenderPDF draws the sheet and optional balloon marks.
func (s *Sheet) RenderPDF(marks []Mark) []byte {
	doc := &pdfio.Doc{}
	page := doc.AddPage(s.PageW*72, s.PageH*72)
	ink := pdfio.RGB{0.08, 0.09, 0.11}
	page.Rect(0, 0, s.PageW*72, s.PageH*72, 0, ink, pdfio.RGB{0.97, 0.96, 0.93}, "f")
	if len(s.Raster) > 0 {
		if rgb, w, h, err := decodeRaster(s.Raster); err == nil && w > 0 && h > 0 {
			page.DrawImage("Im0", rgb, w, h, 0, 0, s.PageW*72, s.PageH*72)
		}
	}
	for _, seg := range s.Segs {
		st := strokeOf(seg.Style)
		x1, y1 := s.toPDF(seg.X1, seg.Y1)
		x2, y2 := s.toPDF(seg.X2, seg.Y2)
		page.Line(x1, y1, x2, y2, st.width*72, pdfio.RGB{st.r, st.g, st.b}, scaleDash(st.dash, 72))
	}
	for _, c := range s.Circles {
		st := strokeOf(c.Style)
		cx, cy := s.toPDF(c.CX, c.CY)
		page.Circle(cx, cy, c.R*72, st.width*72, pdfio.RGB{st.r, st.g, st.b}, pdfio.RGB{1, 1, 1}, "S")
	}
	for _, p := range s.Polys {
		if len(p.Pts) < 2 {
			continue
		}
		st := strokeOf(p.Style)
		pts := make([][2]float64, len(p.Pts))
		for i, pt := range p.Pts {
			pts[i][0], pts[i][1] = s.toPDF(pt[0], pt[1])
		}
		page.Polyline(pts, st.width*72, pdfio.RGB{st.r, st.g, st.b}, scaleDash(st.dash, 72))
	}
	for _, t := range s.Texts {
		s.paintText(page, t, pdfio.RGB{0.08, 0.09, 0.11})
	}
	for _, m := range marks {
		s.paintBalloon(page, m)
	}
	return doc.Bytes()
}

func (s *Sheet) paintText(page *pdfio.Page, t Text, col pdfio.RGB) {
	if strings.TrimSpace(t.S) == "" {
		return
	}
	size := t.Size
	if size <= 0 {
		size = 0.09
	}
	x := t.X
	w := EstimateWidth(t.S, size)
	switch t.Align {
	case "middle":
		x -= w / 2
	case "end":
		x -= w
	}
	px, py := s.toPDF(x, t.Y)
	page.Text(px, py, size*72, t.S, col)
}

func (s *Sheet) paintBalloon(page *pdfio.Page, m Mark) {
	r := m.R
	if r <= 0 {
		r = 0.16
	}
	cx, cy := s.toPDF(m.X, m.Y)
	ax, ay := s.toPDF(m.AnchorX, m.AnchorY)
	pr := r * 72
	dx, dy := ax-cx, ay-cy
	mag := math.Hypot(dx, dy)
	sx, sy := cx, cy
	if mag > pr+0.5 {
		sx = cx + dx/mag*pr
		sy = cy + dy/mag*pr
	}
	ink := pdfio.RGB{0.08, 0.09, 0.11}
	page.Line(sx, sy, ax, ay, 0.8, ink, nil)
	page.Circle(cx, cy, pr, 1.1, ink, pdfio.RGB{1, 1, 1}, "B")
	label := m.Label
	sizeIn := 0.11
	if len(label) > 1 {
		sizeIn = 0.095
	}
	tw := EstimateWidth(label, sizeIn)
	page.Text(cx-tw*72/2, cy-sizeIn*72*0.32, sizeIn*72, label, ink)
}

func (s *Sheet) toPDF(x, y float64) (float64, float64) {
	return x * 72, (s.PageH - y) * 72
}

func scaleDash(d []float64, k float64) []float64 {
	if len(d) == 0 {
		return nil
	}
	out := make([]float64, len(d))
	for i, v := range d {
		out[i] = v * k
	}
	return out
}

// BalloonStream builds a content stream in PDF user space for stamping an
// existing page. The font resource is /Fd.
func BalloonStream(pageW, pageH float64, marks []Mark) string {
	sh := &Sheet{PageW: pageW, PageH: pageH}
	page := &pdfio.Page{W: pageW * 72, H: pageH * 72}
	page.UseFont("Fd")
	for _, m := range marks {
		sh.paintBalloon(page, m)
	}
	return page.Stream()
}
