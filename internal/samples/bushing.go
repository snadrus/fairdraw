package samples

import "github.com/snadrus/fairdraw/internal/drawing"

// Flanged bushing callouts. Requirements are true inch sizes; the views are at 4:1.
const (
	buFlange = "Ø1.125 ±0.005"
	buBody   = "Ø0.750 ±0.001"
	buBore   = "Ø0.500 +0.001/-0.000"
	buLen    = "0.875 ±0.005"
	buFlThk  = "0.125 ±0.005"
	buBodyL  = "0.750 ±0.005"
	buCham   = "0.020 X 45°"
	buConc   = "CONC Ø0.002 A"
	buRa     = "Ra 16"
	buN1     = "1. MATERIAL: 17-4PH STAINLESS STEEL BAR PER AMS 5643, CONDITION H900."
	buN2     = "2. PASSIVATE PER AMS 2700, METHOD 1, TYPE 2."
	buN3     = "3. BREAK SHARP EDGES AND DEBURR."
	buN4     = "4. DATUM A IS THE BODY OUTSIDE DIAMETER."
)

// Bushing is a size-B detail of a 17-4PH flanged bushing, drawn at 4:1.
func Bushing() *drawing.Sheet {
	s := baseSheet("Flanged Bushing")
	drawFrame(s)
	drawTitle(s, titleMeta{
		Name: "FLANGED BUSHING", Part: "NL-FB-2280", Drawing: "NL-FB-2280",
		Rev: "B", Scale: "4:1",
	})

	const sc = 4.0
	ox, cy := 1.65, 4.35
	L := 0.875 * sc
	ft := 0.125 * sc
	flR := (1.125 / 2) * sc
	bdR := (0.750 / 2) * sc
	boR := (0.500 / 2) * sc
	ch := 0.020 * sc

	// Section outer profile.
	s.Polyline([][2]float64{
		{ox, cy - flR},
		{ox + ft, cy - flR},
		{ox + ft, cy - bdR},
		{ox + L, cy - bdR},
		{ox + L, cy + bdR},
		{ox + ft, cy + bdR},
		{ox + ft, cy + flR},
		{ox, cy + flR},
		{ox, cy - flR},
	}, drawing.StyleVisible)
	// Bore, opened at both ends with a small chamfer.
	s.Line(ox+ch, cy-boR, ox+L-ch, cy-boR, drawing.StyleVisible)
	s.Line(ox+ch, cy+boR, ox+L-ch, cy+boR, drawing.StyleVisible)
	s.Line(ox, cy-boR+ch, ox+ch, cy-boR, drawing.StyleVisible)
	s.Line(ox, cy+boR-ch, ox+ch, cy+boR, drawing.StyleVisible)
	s.Line(ox+L, cy-boR+ch, ox+L-ch, cy-boR, drawing.StyleVisible)
	s.Line(ox+L, cy+boR-ch, ox+L-ch, cy+boR, drawing.StyleVisible)
	s.Line(ox-0.35, cy, ox+L+0.45, cy, drawing.StyleCenter)

	// Hatch the flange and the body, skipping the bore.
	hatch(s, ox, cy-flR, ft, flR-boR, 0.08)
	hatch(s, ox, cy+boR, ft, flR-boR, 0.08)
	hatch(s, ox+ft, cy-bdR, L-ft, bdR-boR, 0.08)
	hatch(s, ox+ft, cy+boR, L-ft, bdR-boR, 0.08)

	// End view.
	ex, ey := 9.35, cy
	s.AddCircle(ex, ey, flR, drawing.StyleVisible)
	s.AddCircle(ex, ey, bdR, drawing.StyleVisible)
	s.AddCircle(ex, ey, boR, drawing.StyleVisible)
	s.Line(ex-flR-0.25, ey, ex+flR+0.25, ey, drawing.StyleCenter)
	s.Line(ex, ey-flR-0.25, ex, ey+flR+0.25, drawing.StyleCenter)

	// Length dimensions under the section.
	s.Line(ox, cy+flR, ox, cy+flR+0.85, drawing.StyleDim)
	s.Line(ox+L, cy+flR, ox+L, cy+flR+0.85, drawing.StyleDim)
	s.Line(ox+ft, cy+bdR, ox+ft, cy+flR+0.48, drawing.StyleDim)
	s.DimH(ox+ft, ox+L, cy+flR+0.42, buBodyL)
	s.DimH(ox, ox+L, cy+flR+0.78, buLen)

	// Flange thickness above the section.
	s.Line(ox, cy-flR, ox, cy-flR-0.42, drawing.StyleDim)
	s.Line(ox+ft, cy-flR, ox+ft, cy-flR-0.42, drawing.StyleDim)
	s.Label(ox+ft+0.12, cy-flR-0.22, buFlThk, 0.09, "start", "dim")
	s.DimH(ox, ox+ft, cy-flR-0.36, "")

	// Diameter, GD&T, finish, chamfer.
	s.Label(7.15, 1.55, buFlange, 0.09, "start", "dim")
	s.Leader(7.55, 1.62, ex, ey-flR)

	s.Label(7.15, 1.95, buBody, 0.09, "start", "dim")
	s.Leader(7.70, 2.02, ox+L*0.65, cy-bdR)

	s.Label(11.85, 3.15, buBore, 0.09, "start", "dim")
	s.Leader(11.85, 3.08, ex+boR, ey-0.15)

	s.Label(11.85, 3.70, buConc, 0.09, "start", "dim")
	s.Leader(11.85, 3.62, ex+bdR*0.7, ey-bdR*0.7)

	s.Label(11.85, 4.25, buRa, 0.09, "start", "dim")
	s.Leader(11.85, 4.17, ox+L*0.55, cy-boR)

	s.Label(11.85, 4.80, buCham, 0.09, "start", "dim")
	s.Leader(11.85, 4.72, ox+ch, cy-boR)

	datumFlag(s, ox+L*0.45, cy-bdR-0.38, "A")
	s.Leader(ox+L*0.45+0.11, cy-bdR-0.18, ox+L*0.45, cy-bdR)

	drawNotes(s, 0.68, 7.85, []string{buN1, buN2, buN3, buN4})
	drawTolBlock(s, 5.15, 8.35)
	return s
}
