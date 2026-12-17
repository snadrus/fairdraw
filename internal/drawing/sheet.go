// Package drawing is the vector sheet model shared by the sample generator,
// SVG/PDF import, and ballooned export.
package drawing

import (
	"math"

	"github.com/snadrus/fairdraw/internal/parse"
)

// Style selects stroke weight and dash for a curve.
type Style string

const (
	StyleBorder  Style = "border"
	StyleVisible Style = "visible"
	StyleThin    Style = "thin"
	StyleCenter  Style = "center"
	StyleHidden  Style = "hidden"
	StyleDim     Style = "dim"
	StyleHatch   Style = "hatch"
)

// Box is an axis-aligned rectangle in page inches, y-down.
type Box struct{ X, Y, W, H float64 }

// Segment is a straight stroke.
type Segment struct {
	X1, Y1, X2, Y2 float64
	Style          Style
}

// Circle is a full circle.
type Circle struct {
	CX, CY, R float64
	Style     Style
}

// Poly is an open polyline.
type Poly struct {
	Pts   [][2]float64
	Style Style
}

// Text is a single line. X,Y is the baseline; Align is start, middle, or end.
type Text struct {
	S     string
	X, Y  float64
	Size  float64
	Align string
	Role  string
}

// Mark is a balloon drawn on export.
type Mark struct {
	Label            string
	X, Y             float64
	AnchorX, AnchorY float64
	R                float64
}

// Sheet is one drawing sheet.
type Sheet struct {
	Name       string
	PageW      float64
	PageH      float64
	Margin     float64
	Unit       string
	Segs       []Segment
	Circles    []Circle
	Polys      []Poly
	Texts      []Text
	TitleBlock Box
	General    parse.GeneralTol
	Raster     []byte // optional PNG or JPEG background for export
}

// Line appends a segment.
func (s *Sheet) Line(x1, y1, x2, y2 float64, st Style) {
	s.Segs = append(s.Segs, Segment{X1: x1, Y1: y1, X2: x2, Y2: y2, Style: st})
}

// Rect strokes an axis-aligned rectangle.
func (s *Sheet) Rect(x, y, w, h float64, st Style) {
	s.Line(x, y, x+w, y, st)
	s.Line(x+w, y, x+w, y+h, st)
	s.Line(x+w, y+h, x, y+h, st)
	s.Line(x, y+h, x, y, st)
}

// AddCircle appends a circle.
func (s *Sheet) AddCircle(cx, cy, r float64, st Style) {
	s.Circles = append(s.Circles, Circle{CX: cx, CY: cy, R: r, Style: st})
}

// Polyline appends an open chain.
func (s *Sheet) Polyline(pts [][2]float64, st Style) {
	if len(pts) < 2 {
		return
	}
	cp := append([][2]float64(nil), pts...)
	s.Polys = append(s.Polys, Poly{Pts: cp, Style: st})
}

// Arc appends a polyline approximation. Angles are in y-down space:
// 0 is +x and positive angles run clockwise on the page.
func (s *Sheet) Arc(cx, cy, r, a0, a1 float64, st Style) {
	if a1 < a0 {
		a1 += 2 * math.Pi
	}
	n := int(math.Ceil((a1-a0)/(math.Pi/8))) + 1
	if n < 2 {
		n = 2
	}
	pts := make([][2]float64, n)
	for i := 0; i < n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n-1)
		pts[i] = [2]float64{cx + r*math.Cos(a), cy + r*math.Sin(a)}
	}
	s.Polyline(pts, st)
}

// RoundRect strokes a rectangle with corner radius r.
func (s *Sheet) RoundRect(x, y, w, h, r float64, st Style) {
	if r <= 0 {
		s.Rect(x, y, w, h, st)
		return
	}
	s.Line(x+r, y, x+w-r, y, st)
	s.Arc(x+w-r, y+r, r, -math.Pi/2, 0, st)
	s.Line(x+w, y+r, x+w, y+h-r, st)
	s.Arc(x+w-r, y+h-r, r, 0, math.Pi/2, st)
	s.Line(x+w-r, y+h, x+r, y+h, st)
	s.Arc(x+r, y+h-r, r, math.Pi/2, math.Pi, st)
	s.Line(x, y+h-r, x, y+r, st)
	s.Arc(x+r, y+r, r, math.Pi, 3*math.Pi/2, st)
}

// Arrow draws a filled-looking arrowhead whose tip is (x,y) and whose direction
// points toward the tip.
func (s *Sheet) Arrow(x, y, dirX, dirY float64) {
	mag := math.Hypot(dirX, dirY)
	if mag < 1e-9 {
		return
	}
	dirX /= mag
	dirY /= mag
	a := math.Atan2(dirY, dirX)
	length := 0.09
	spread := 24 * math.Pi / 180
	for _, sgn := range []float64{spread, -spread} {
		wa := a + math.Pi - sgn
		s.Line(x, y, x+length*math.Cos(wa), y+length*math.Sin(wa), StyleDim)
	}
}

// Label places a text run.
func (s *Sheet) Label(x, y float64, text string, size float64, align, role string) {
	if size <= 0 {
		size = 0.09
	}
	if align == "" {
		align = "start"
	}
	s.Texts = append(s.Texts, Text{S: text, X: x, Y: y, Size: size, Align: align, Role: role})
}

// DimH draws a horizontal dimension with a gap for the text.
func (s *Sheet) DimH(x1, x2, y float64, text string) {
	if x2 < x1 {
		x1, x2 = x2, x1
	}
	size := 0.09
	mid := (x1 + x2) / 2
	gap := EstimateWidth(text, size)/2 + 0.05
	if mid-gap > x1+0.06 {
		s.Line(x1, y, mid-gap, y, StyleDim)
	}
	if mid+gap < x2-0.06 {
		s.Line(mid+gap, y, x2, y, StyleDim)
	}
	s.Arrow(x1, y, -1, 0)
	s.Arrow(x2, y, 1, 0)
	s.Label(mid, y+size*0.30, text, size, "middle", "dim")
}

// DimV draws a vertical dimension with horizontal text in the gap.
func (s *Sheet) DimV(x, y1, y2 float64, text string) {
	if y2 < y1 {
		y1, y2 = y2, y1
	}
	size := 0.09
	mid := (y1 + y2) / 2
	s.Line(x, y1, x, mid-0.08, StyleDim)
	s.Line(x, mid+0.08, x, y2, StyleDim)
	s.Arrow(x, y1, 0, -1)
	s.Arrow(x, y2, 0, 1)
	s.Label(x, mid+size*0.30, text, size, "middle", "dim")
}

// Leader draws a leader that ends in an arrow at (x2,y2).
func (s *Sheet) Leader(x1, y1, x2, y2 float64) {
	s.Line(x1, y1, x2, y2, StyleDim)
	s.Arrow(x2, y2, x2-x1, y2-y1)
}

// HasVectors reports whether the sheet carries geometry worth redrawing.
func (s *Sheet) HasVectors() bool {
	return s != nil && (len(s.Segs) > 0 || len(s.Circles) > 0 || len(s.Polys) > 0)
}

// TextItems converts text runs into parser items. Title, zone, and ignore
// roles are omitted. Y is the top of the glyph box.
func (s *Sheet) TextItems() []parse.Item {
	if s == nil {
		return nil
	}
	var items []parse.Item
	for _, t := range s.Texts {
		switch t.Role {
		case "title", "zone", "ignore":
			continue
		}
		if t.S == "" {
			continue
		}
		size := t.Size
		if size <= 0 {
			size = 0.09
		}
		w := EstimateWidth(t.S, size)
		left := t.X
		switch t.Align {
		case "middle":
			left -= w / 2
		case "end":
			left -= w
		}
		top := t.Y - 0.78*size
		items = append(items, parse.Item{Text: t.S, X: left, Y: top, W: w, H: size, Role: t.Role})
	}
	return items
}

// ExtractOptions is the parser context for this sheet.
func (s *Sheet) ExtractOptions() parse.Options {
	return parse.Options{
		PageW: s.PageW, PageH: s.PageH, Margin: s.Margin,
		TitleBlock: parse.Box{X: s.TitleBlock.X, Y: s.TitleBlock.Y, W: s.TitleBlock.W, H: s.TitleBlock.H},
		General:    s.General,
		Unit:       s.Unit,
	}
}

// EstimateWidth approximates Helvetica advance in the same units as size.
func EstimateWidth(s string, size float64) float64 {
	w := 0.0
	for _, r := range s {
		switch r {
		case ' ', 'i', 'l', '.', ':', '|':
			w += 0.28
		case 'j', 't', 'f', 'r', 'I', '1':
			w += 0.33
		case 'm', 'w', 'M', 'W', 'O', 'Q', 'G', 'Ø':
			w += 0.74
		default:
			w += 0.52
		}
	}
	return w * size
}
