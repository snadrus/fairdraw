package samples

import (
	"math"

	"github.com/snadrus/fairdraw/internal/drawing"
)

// Actuator bracket callouts. These strings are the Form 3 requirements.
const (
	brLen   = "4.500 ±0.010"
	brWid   = "2.750 ±0.005"
	brThk   = "0.375 ±0.005"
	brHole  = "4X Ø0.250 ±0.005 THRU"
	brSpX   = "3.500 ±0.005"
	brSpY   = "1.750 ±0.005"
	brRad   = "3X R0.125 ±0.010"
	brSlotW = "0.500 +0.002/-0.000"
	brSlotL = "1.250"
	brAng   = "30° ±0.5°"
	brPos   = "POS Ø0.010(M) A|B|C"
	brFlat  = "FLAT 0.005 A"
	brPerp  = "PERP 0.003 A"
	brRa    = "Ra 32"
	brThr   = "M6x1.0-6H"
	brN1    = "1. MATERIAL: ALUMINUM ALLOY 6061-T6 PER AMS-QQ-A-250/11."
	brN2    = "2. FINISH: ANODIZE PER MIL-A-8625, TYPE II, CLASS 1, CLEAR."
	brN3    = "3. BREAK SHARP EDGES 0.005-0.015 AND DEBURR."
	brN4    = "4. IDENTIFY WITH PART NUMBER AND REVISION."
)

// Bracket is a size-B detail of a machined 6061-T6 actuator bracket.
func Bracket() *drawing.Sheet {
	s := baseSheet("Actuator Bracket")
	drawFrame(s)
	drawTitle(s, titleMeta{
		Name: "ACTUATOR BRACKET", Part: "NL-AB-4410", Drawing: "NL-AB-4410",
		Rev: "C", Scale: "1:1",
	})

	// Plate, y-down. Top-right corner is clipped 30° from the top edge.
	x, y, w, h := 1.45, 1.95, 4.50, 2.75
	r := 0.125
	clip := 0.55
	drop := clip * math.Tan(30*math.Pi/180)
	s.Line(x+r, y, x+w-clip, y, drawing.StyleVisible)
	s.Line(x+w-clip, y, x+w, y+drop, drawing.StyleVisible)
	s.Line(x+w, y+drop, x+w, y+h-r, drawing.StyleVisible)
	s.Arc(x+w-r, y+h-r, r, 0, math.Pi/2, drawing.StyleVisible)
	s.Line(x+w-r, y+h, x+r, y+h, drawing.StyleVisible)
	s.Arc(x+r, y+h-r, r, math.Pi/2, math.Pi, drawing.StyleVisible)
	s.Line(x, y+h-r, x, y+r, drawing.StyleVisible)
	s.Arc(x+r, y+r, r, math.Pi, 3*math.Pi/2, drawing.StyleVisible)
	s.Arc(x+w-clip, y, 0.28, 0, 30*math.Pi/180, drawing.StyleDim)

	// 4X hole pattern, 0.50 edge margin → 3.500 × 1.750.
	hx1, hx2 := x+0.50, x+w-0.50
	hy1, hy2 := y+0.50, y+h-0.50
	for _, pt := range [][2]float64{{hx1, hy1}, {hx2, hy1}, {hx1, hy2}, {hx2, hy2}} {
		hole(s, pt[0], pt[1], 0.125)
	}

	// Slot 1.250 × 0.500, stadium, centered on the plate.
	cx, cy := x+w/2, y+h/2
	lc, rc := cx-0.375, cx+0.375
	sr := 0.25
	s.Line(lc, cy-sr, rc, cy-sr, drawing.StyleVisible)
	s.Line(lc, cy+sr, rc, cy+sr, drawing.StyleVisible)
	s.Arc(lc, cy, sr, math.Pi/2, 3*math.Pi/2, drawing.StyleVisible)
	s.Arc(rc, cy, sr, -math.Pi/2, math.Pi/2, drawing.StyleVisible)
	s.Line(lc-0.15, cy, rc+0.15, cy, drawing.StyleCenter)

	// M6 tapped hole.
	mx, my := 4.85, 3.95
	hole(s, mx, my, 0.12)

	// Side view — thickness.
	sx, sy, sw, sh := 7.70, 1.95, 0.375, 2.75
	s.Rect(sx, sy, sw, sh, drawing.StyleVisible)
	s.Line(sx-0.25, sy+sh/2, sx+sw+0.25, sy+sh/2, drawing.StyleCenter)

	// Extension lines and dimensions.
	s.Line(x, y, x, 1.36, drawing.StyleDim)
	s.Line(x+w, y+drop, x+w, 1.36, drawing.StyleDim)
	s.DimH(x, x+w, 1.48, brLen)

	s.Line(x, y, 0.92, y, drawing.StyleDim)
	s.Line(x, y+h, 0.92, y+h, drawing.StyleDim)
	s.DimV(1.05, y, y+h, brWid)

	s.Line(hx1, hy2, hx1, 5.05, drawing.StyleDim)
	s.Line(hx2, hy2, hx2, 5.05, drawing.StyleDim)
	s.DimH(hx1, hx2, 4.98, brSpX)

	s.Line(hx2, hy1, 6.55, hy1, drawing.StyleDim)
	s.Line(hx2, hy2, 6.55, hy2, drawing.StyleDim)
	s.DimV(6.42, hy1, hy2, brSpY)

	s.Line(sx, sy, sx, 1.48, drawing.StyleDim)
	s.Line(sx+sw, sy, sx+sw, 1.48, drawing.StyleDim)
	s.DimH(sx, sx+sw, 1.42, "") // arrows only; the value sits beside the view
	s.Label(8.28, 1.58, brThk, 0.09, "start", "dim")

	s.DimH(lc, rc, 3.78, brSlotL)
	s.Label(4.42, 2.88, brSlotW, 0.082, "start", "dim")
	s.Leader(4.42, 2.80, rc+sr, cy-sr)

	s.Label(1.50, 5.42, brRad, 0.09, "start", "dim")
	s.Leader(2.35, 5.34, x+r, y+h)

	s.Label(4.15, 5.42, brHole, 0.09, "start", "dim")
	s.Leader(4.15, 5.34, hx2, hy2-0.125)

	s.Label(1.50, 5.88, brPos, 0.09, "start", "dim")
	s.Leader(2.40, 5.80, hx1, hy2)

	s.Label(6.15, 2.18, brAng, 0.09, "start", "dim")
	s.Leader(6.15, 2.10, x+w-clip+0.15, y+0.08)

	s.Label(4.55, 4.58, brThr, 0.09, "start", "dim")
	s.Leader(4.70, 4.50, mx, my+0.12)

	s.Label(8.28, 2.35, brPerp, 0.09, "start", "dim")
	s.Leader(8.28, 2.27, sx+sw, sy+0.15)

	s.Label(8.28, 3.35, brFlat, 0.09, "start", "dim")
	s.Leader(8.28, 3.27, sx, sy+sh/2)

	s.Label(8.28, 4.15, brRa, 0.09, "start", "dim")
	s.Leader(8.28, 4.07, sx+sw, sy+sh*0.72)

	datumFlag(s, 7.28, 3.55, "A")
	s.Leader(7.50, 3.55, sx, sy+sh*0.62)
	datumFlag(s, 2.15, 4.42, "B")
	datumFlag(s, 1.58, 2.55, "C")

	drawNotes(s, 0.68, 6.40, []string{brN1, brN2, brN3, brN4})
	drawTolBlock(s, 0.68, 8.35)
	return s
}
