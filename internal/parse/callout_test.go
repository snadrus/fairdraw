package parse

import (
	"math"
	"testing"
)

func near(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestParseTolerances(t *testing.T) {
	bi, ok := ParseTolerance("±0.005")
	if !ok || bi.Mode != "bilateral" || bi.Plus == nil || !near(*bi.Plus, 0.005) || !near(*bi.Minus, 0.005) {
		t.Fatalf("bilateral: %+v ok=%v", bi, ok)
	}
	uni, ok := ParseTolerance("+0.002/-0.000")
	if !ok || uni.Mode != "unilateral" || !near(*uni.Plus, 0.002) || !near(*uni.Minus, 0.000) {
		t.Fatalf("unilateral: %+v ok=%v", uni, ok)
	}
	uni2, ok := ParseTolerance("+.002/-.000")
	if !ok || !near(*uni2.Plus, 0.002) || !near(*uni2.Minus, 0) {
		t.Fatalf("compact unilateral: %+v", uni2)
	}
	ascii, ok := ParseTolerance("+/- 0.010")
	if !ok || ascii.Mode != "bilateral" || !near(*ascii.Plus, 0.010) {
		t.Fatalf("ascii bilateral: %+v ok=%v", ascii, ok)
	}
}

func TestParseCallouts(t *testing.T) {
	cases := []struct {
		in   string
		kind Kind
		nom  float64
		lo   float64
		hi   float64
		qty  int
		hasL bool
	}{
		{"4.500 ±0.010", KindLinear, 4.5, 4.49, 4.51, 1, true},
		{"Ø0.500", KindDiameter, 0.5, 0, 0, 1, false},
		{"R0.125", KindRadius, 0.125, 0, 0, 1, false},
		{"4X Ø0.250 ±0.005 THRU", KindDiameter, 0.25, 0.245, 0.255, 4, true},
		{"4X R0.125 ±0.010", KindRadius, 0.125, 0.115, 0.135, 4, true},
		{"0.500 +0.002/-0.000", KindLinear, 0.5, 0.5, 0.502, 1, true},
		{"Ø0.500 +0.001/-0.000", KindDiameter, 0.5, 0.5, 0.501, 1, true},
		{"30° ±0.5°", KindAngle, 30, 29.5, 30.5, 1, true},
		{"0.020 X 45°", KindChamfer, 0.020, 0, 0, 1, false},
		{"0.005-0.015", KindLinear, 0.010, 0.005, 0.015, 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			c, ok := ParseCallout(tc.in)
			if !ok {
				t.Fatalf("not parsed")
			}
			if c.Kind != tc.kind {
				t.Fatalf("kind %s want %s", c.Kind, tc.kind)
			}
			if c.Quantity != tc.qty {
				t.Fatalf("qty %d want %d", c.Quantity, tc.qty)
			}
			if c.Nominal == nil || !near(*c.Nominal, tc.nom) {
				t.Fatalf("nominal %+v want %v", c.Nominal, tc.nom)
			}
			if tc.hasL {
				if c.Lower == nil || c.Upper == nil || !near(*c.Lower, tc.lo) || !near(*c.Upper, tc.hi) {
					t.Fatalf("limits %v %v want %v %v", c.Lower, c.Upper, tc.lo, tc.hi)
				}
			}
		})
	}
}

func TestParseThreads(t *testing.T) {
	for _, in := range []string{"M6x1.0", "M6x1.0-6H", "M6 x 1.0", "1/4-20 UNC-2B", "#10-32 UNF-2B"} {
		c, ok := ParseCallout(in)
		if !ok || c.Kind != KindThread || !c.Attribute {
			t.Fatalf("%s -> %+v ok=%v", in, c, ok)
		}
	}
}

func TestParseGDT(t *testing.T) {
	c, ok := ParseCallout("POS Ø0.010(M) A|B|C")
	if !ok || c.GDT == nil {
		t.Fatal(c, ok)
	}
	if c.GDT.Symbol != "position" || !c.GDT.DiameterZone || c.GDT.Modifier != "MMC" {
		t.Fatalf("frame %+v", c.GDT)
	}
	if len(c.GDT.Datums) != 3 || c.GDT.Datums[0].Letter != "A" || c.GDT.Datums[2].Letter != "C" {
		t.Fatalf("datums %+v", c.GDT.Datums)
	}
	if c.Upper == nil || !near(*c.Upper, 0.010) || c.Lower == nil || !near(*c.Lower, 0) {
		t.Fatalf("limits %v %v", c.Lower, c.Upper)
	}

	unicode, ok := ParseCallout("⌖ Ø0.010 Ⓜ A|B|C")
	if !ok || unicode.GDT == nil || unicode.GDT.Symbol != "position" || unicode.GDT.Modifier != "MMC" {
		t.Fatalf("unicode position %+v", unicode)
	}

	flat, ok := ParseCallout("FLATNESS 0.005 A")
	if !ok || flat.GDT.Symbol != "flatness" || len(flat.GDT.Datums) != 1 || flat.GDT.Datums[0].Letter != "A" {
		t.Fatalf("flat %+v", flat.GDT)
	}
	perp, ok := ParseCallout("⊥ 0.003 A")
	if !ok || perp.GDT.Symbol != "perpendicularity" {
		t.Fatalf("perp %+v ok=%v", perp, ok)
	}
	conc, ok := ParseCallout("◎ Ø0.002 A")
	if !ok || conc.GDT.Symbol != "concentricity" || !conc.GDT.DiameterZone || !near(conc.GDT.Tolerance, 0.002) {
		t.Fatalf("conc %+v", conc.GDT)
	}
	posPhrase, ok := ParseCallout("TRUE POSITION Ø0.010 MMC TO A|B|C")
	if !ok || posPhrase.GDT.Symbol != "position" || len(posPhrase.GDT.Datums) != 3 {
		t.Fatalf("phrase %+v ok=%v", posPhrase.GDT, ok)
	}
}

func TestParseSurfaceAndNotes(t *testing.T) {
	ra, ok := ParseCallout("Ra 32")
	if !ok || ra.Kind != KindSurface || ra.Upper == nil || !near(*ra.Upper, 32) {
		t.Fatalf("ra %+v", ra)
	}
	ra2, ok := ParseCallout("32 Ra")
	if !ok || ra2.Kind != KindSurface || !near(*ra2.Upper, 32) {
		t.Fatalf("32 ra %+v", ra2)
	}
	note, ok := ParseCallout("1. MATERIAL: ALUMINUM ALLOY 6061-T6 PER AMS-QQ-A-250/11.")
	if !ok || note.Kind != KindNote || !note.Attribute {
		t.Fatalf("note %+v", note)
	}
}

func TestIgnoreTitleBlockAndGeneralTol(t *testing.T) {
	gen := GeneralTol{}
	var chars []Characteristic
	for _, line := range []string{
		"UNLESS OTHERWISE SPECIFIED",
		".X ±0.1",
		".XX ±0.01",
		".XXX ±0.005",
		"ANGLES ±0.5°",
		"PART NO: NL-AB-4410",
		"REV: C",
		"SHEET: 1 OF 1",
		"2026-02-02",
		"A",
		"NOTES:",
	} {
		var got []Characteristic
		got, gen = ExtractLine(line, gen)
		chars = append(chars, got...)
	}
	if len(chars) != 0 {
		t.Fatalf("expected no characteristics, got %+v", chars)
	}
	if gen.Linear[1] != 0.1 || gen.Linear[2] != 0.01 || gen.Linear[3] != 0.005 {
		t.Fatalf("linear block %+v", gen.Linear)
	}
	if !near(gen.Angle, 0.5) {
		t.Fatalf("angle block %v", gen.Angle)
	}
	got, _ := ExtractLine("1.250", gen)
	if len(got) != 1 || got[0].Lower == nil || !near(*got[0].Lower, 1.245) || !near(*got[0].Upper, 1.255) {
		t.Fatalf("general tol not applied: %+v", got)
	}
	if got[0].Decimals != 3 {
		t.Fatalf("decimals %d", got[0].Decimals)
	}
}

func TestDoesNotParseMultipliersAlone(t *testing.T) {
	if _, ok := ParseCallout("4X"); ok {
		t.Fatal("4X alone is a prefix, not a characteristic")
	}
	if _, ok := ParseCallout("NL-AB-4410"); ok {
		t.Fatal("part number parsed")
	}
}
