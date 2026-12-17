package samples

import (
	"math"

	"github.com/snadrus/fairdraw/internal/drawing"
	"github.com/snadrus/fairdraw/internal/parse"
)

func baseSheet(name string) *drawing.Sheet {
	return &drawing.Sheet{
		Name:       name,
		PageW:      17,
		PageH:      11,
		Margin:     0.50,
		Unit:       "in",
		TitleBlock: drawing.Box{X: 9.70, Y: 8.15, W: 6.80, H: 2.35},
		General: parse.GeneralTol{
			Linear: map[int]float64{1: 0.1, 2: 0.01, 3: 0.005},
			Angle:  0.5,
		},
	}
}

func drawFrame(s *drawing.Sheet) {
	m := s.Margin
	s.Rect(m, m, s.PageW-2*m, s.PageH-2*m, drawing.StyleBorder)
	iw := s.PageW - 2*m
	ih := s.PageH - 2*m
	for i := 1; i < 4; i++ {
		x := m + iw*float64(i)/4
		s.Line(x, m, x, m+0.14, drawing.StyleThin)
		s.Line(x, s.PageH-m, x, s.PageH-m-0.14, drawing.StyleThin)
		y := m + ih*float64(i)/4
		s.Line(m, y, m+0.14, y, drawing.StyleThin)
		s.Line(s.PageW-m, y, s.PageW-m-0.14, y, drawing.StyleThin)
	}
	for i := 0; i < 4; i++ {
		cx := m + iw*(float64(i)+0.5)/4
		s.Label(cx, m-0.16, string(rune('1'+i)), 0.16, "middle", "zone")
		s.Label(cx, s.PageH-m+0.28, string(rune('1'+i)), 0.16, "middle", "zone")
		cy := m + ih*(float64(i)+0.5)/4
		s.Label(m-0.28, cy+0.05, string(rune('A'+i)), 0.16, "middle", "zone")
		s.Label(s.PageW-m+0.28, cy+0.05, string(rune('A'+i)), 0.16, "middle", "zone")
	}
}

type titleMeta struct {
	Name, Part, Drawing, Rev, Scale string
}

func drawTitle(s *drawing.Sheet, m titleMeta) {
	b := s.TitleBlock
	s.Rect(b.X, b.Y, b.W, b.H, drawing.StyleBorder)
	s.Line(b.X, b.Y+0.52, b.X+b.W, b.Y+0.52, drawing.StyleThin)
	s.Line(b.X, b.Y+0.92, b.X+b.W, b.Y+0.92, drawing.StyleThin)
	s.Line(b.X, b.Y+1.28, b.X+b.W, b.Y+1.28, drawing.StyleThin)
	s.Line(b.X, b.Y+1.64, b.X+b.W, b.Y+1.64, drawing.StyleThin)
	s.Line(b.X, b.Y+2.00, b.X+b.W, b.Y+2.00, drawing.StyleThin)
	s.Label(b.X+0.10, b.Y+0.28, "NORTHLINE PRECISION LLC", 0.13, "start", "title")
	s.Label(b.X+0.10, b.Y+0.46, "WICHITA, KS", 0.09, "start", "title")
	s.Label(b.X+0.10, b.Y+0.78, "TITLE: "+m.Name, 0.12, "start", "title")
	s.Label(b.X+0.10, b.Y+1.16, "PART NO: "+m.Part, 0.10, "start", "title")
	s.Label(b.X+3.40, b.Y+1.16, "DWG NO: "+m.Drawing, 0.10, "start", "title")
	s.Label(b.X+0.10, b.Y+1.52, "REV: "+m.Rev, 0.10, "start", "title")
	s.Label(b.X+1.55, b.Y+1.52, "SHEET: 1 OF 1", 0.10, "start", "title")
	s.Label(b.X+3.40, b.Y+1.52, "SIZE: B", 0.10, "start", "title")
	s.Label(b.X+4.70, b.Y+1.52, "SCALE: "+m.Scale, 0.10, "start", "title")
	s.Label(b.X+0.10, b.Y+1.88, "DRAWN: R. PATEL", 0.09, "start", "title")
	s.Label(b.X+2.35, b.Y+1.88, "CHECKED: S. NG", 0.09, "start", "title")
	s.Label(b.X+4.55, b.Y+1.88, "DATE: 2026-02-02", 0.09, "start", "title")
	s.Label(b.X+0.10, b.Y+2.22, "UNITS: INCHES", 0.085, "start", "title")
	s.Label(b.X+2.15, b.Y+2.22, "SAMPLE DRAWING — NOT FOR MANUFACTURE", 0.08, "start", "title")
	// Third-angle projection symbol, graphics only.
	px, py := b.X-0.85, b.Y+0.85
	s.Line(px, py, px+0.55, py, drawing.StyleThin)
	s.Line(px, py-0.22, px, py+0.22, drawing.StyleThin)
	s.Line(px, py-0.22, px+0.42, py-0.08, drawing.StyleThin)
	s.Line(px, py+0.22, px+0.42, py+0.08, drawing.StyleThin)
	s.AddCircle(px+0.62, py, 0.16, drawing.StyleThin)
}

func drawTolBlock(s *drawing.Sheet, x, y float64) {
	lines := []struct {
		text string
		role string
	}{
		{"UNLESS OTHERWISE SPECIFIED", "ignore"},
		{"DIMENSIONS IN INCHES", "ignore"},
		{".X ±0.1", "tol"},
		{".XX ±0.01", "tol"},
		{".XXX ±0.005", "tol"},
		{"ANGLES ±0.5°", "tol"},
		{"INTERPRET PER ASME Y14.5-2018", "ignore"},
	}
	for i, ln := range lines {
		s.Label(x, y+float64(i)*0.17, ln.text, 0.085, "start", ln.role)
	}
}

func drawNotes(s *drawing.Sheet, x, y float64, notes []string) {
	s.Label(x, y, "NOTES:", 0.09, "start", "ignore")
	for i, n := range notes {
		s.Label(x, y+0.18+float64(i)*0.18, n, 0.085, "start", "note")
	}
}

func hole(s *drawing.Sheet, x, y, r float64) {
	s.AddCircle(x, y, r, drawing.StyleVisible)
	g := r + 0.12
	s.Line(x-g, y, x+g, y, drawing.StyleCenter)
	s.Line(x, y-g, x, y+g, drawing.StyleCenter)
}

func datumFlag(s *drawing.Sheet, x, y float64, letter string) {
	s.Rect(x, y-0.10, 0.22, 0.20, drawing.StyleThin)
	s.Label(x+0.11, y+0.04, letter, 0.10, "middle", "ignore")
}

func hatch(s *drawing.Sheet, x, y, w, h, step float64) {
	if w <= 0 || h <= 0 {
		return
	}
	if step <= 0 {
		step = 0.07
	}
	minC := y - (x + w)
	maxC := (y + h) - x
	for c := minC; c <= maxC+1e-6; c += step {
		var hits [][2]float64
		if yy := x + c; yy >= y-1e-6 && yy <= y+h+1e-6 {
			hits = append(hits, [2]float64{x, clamp(yy, y, y+h)})
		}
		if yy := x + w + c; yy >= y-1e-6 && yy <= y+h+1e-6 {
			hits = append(hits, [2]float64{x + w, clamp(yy, y, y+h)})
		}
		if xx := y - c; xx >= x-1e-6 && xx <= x+w+1e-6 {
			hits = append(hits, [2]float64{clamp(xx, x, x+w), y})
		}
		if xx := y + h - c; xx >= x-1e-6 && xx <= x+w+1e-6 {
			hits = append(hits, [2]float64{clamp(xx, x, x+w), y + h})
		}
		if len(hits) < 2 {
			continue
		}
		// Pick the two farthest intersections so corner doubles collapse.
		a, b := hits[0], hits[1]
		best := -1.0
		for i := 0; i < len(hits); i++ {
			for j := i + 1; j < len(hits); j++ {
				d := math.Hypot(hits[j][0]-hits[i][0], hits[j][1]-hits[i][1])
				if d > best {
					best = d
					a, b = hits[i], hits[j]
				}
			}
		}
		if best < 0.02 {
			continue
		}
		s.Line(a[0], a[1], b[0], b[1], drawing.StyleHatch)
	}
}

func clamp(v, a, b float64) float64 {
	if v < a {
		return a
	}
	if v > b {
		return b
	}
	return v
}
