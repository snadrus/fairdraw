package parse

import "testing"

func TestExtractJoinsSplitToleranceAndZones(t *testing.T) {
	items := []Item{
		{Text: "4.500", X: 2.4, Y: 1.40, W: 0.42, H: 0.10, Role: "dim"},
		{Text: "±0.010", X: 2.86, Y: 1.40, W: 0.40, H: 0.10, Role: "dim"},
		{Text: "A", X: 0.20, Y: 1.5, W: 0.12, H: 0.14, Role: "zone"},
		{Text: "PART NO: NL-AB-4410", X: 11.2, Y: 9.2, W: 2.4, H: 0.12, Role: "title"},
		{Text: "1. MATERIAL: ALUMINUM ALLOY 6061-T6.", X: 0.7, Y: 6.4, W: 4.2, H: 0.10, Role: "note"},
	}
	found, _ := Extract(items, Options{PageW: 17, PageH: 11, Margin: 0.5})
	if len(found) != 2 {
		t.Fatalf("found %d: %+v", len(found), found)
	}
	if found[0].Kind != KindLinear || found[0].Nominal == nil || !near(*found[0].Nominal, 4.5) {
		t.Fatalf("joined dim %+v", found[0])
	}
	if found[0].Zone != "A1" {
		t.Fatalf("zone %s want A1", found[0].Zone)
	}
	if found[1].Kind != KindNote {
		t.Fatalf("note %+v", found[1])
	}
}

func TestZoneGrid(t *testing.T) {
	// Inner area x 0.5–16.5, y 0.5–10.5 on a 17×11 sheet. Bands are 4 × 2.5.
	cases := map[string][2]float64{
		"A1": {1.0, 1.0},
		"A4": {15.0, 1.2},
		"B2": {6.0, 4.0},
		"D4": {14.0, 9.5},
		"C3": {10.0, 6.5},
	}
	for want, pt := range cases {
		if got := Zone(pt[0], pt[1], 17, 11, 0.5); got != want {
			t.Errorf("Zone(%v,%v)=%s want %s", pt[0], pt[1], got, want)
		}
	}
}

func TestTitleBlockExcludedByRectangle(t *testing.T) {
	items := []Item{
		{Text: "4.500 ±0.010", X: 11.5, Y: 9.4, W: 1.2, H: 0.1},
		{Text: "Ø0.250 ±0.005", X: 2, Y: 2, W: 1.2, H: 0.1},
	}
	found, _ := Extract(items, Options{
		PageW: 17, PageH: 11, Margin: 0.5,
		TitleBlock: Box{X: 10, Y: 8.5, W: 6.5, H: 2},
	})
	if len(found) != 1 || found[0].Kind != KindDiameter {
		t.Fatalf("%+v", found)
	}
}
