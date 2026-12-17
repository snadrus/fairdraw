package balloon

import (
	"math"
	"testing"

	"github.com/snadrus/fairdraw/internal/parse"
)

func TestPlaceAvoidsTextAndTitle(t *testing.T) {
	found := []parse.Found{
		{Characteristic: parse.Characteristic{Raw: "4.500 ±0.010", Kind: parse.KindLinear}, X: 2.2, Y: 1.3, W: 0.9, H: 0.1, Zone: "A1"},
		{Characteristic: parse.Characteristic{Raw: "Ø0.250 ±0.005", Kind: parse.KindDiameter}, X: 6.2, Y: 2.4, W: 1.0, H: 0.1, Zone: "A2"},
		{Characteristic: parse.Characteristic{Raw: "Ra 32", Kind: parse.KindSurface}, X: 8.4, Y: 4.0, W: 0.4, H: 0.1, Zone: "B3"},
	}
	opt := Options{
		PageW: 17, PageH: 11, Margin: 0.5, Radius: 0.16,
		Title: parse.Box{X: 9.7, Y: 8.2, W: 6.8, H: 2.3},
	}
	got := Place(found, opt)
	if len(got) != 3 {
		t.Fatalf("len %d", len(got))
	}
	for i, b := range got {
		if b.Number != i+1 {
			t.Fatalf("number %d", b.Number)
		}
		if b.X < 0.5 || b.Y < 0.5 || b.X > 16.5 || b.Y > 10.5 {
			t.Fatalf("balloon %d escaped the border: %+v", b.Number, b)
		}
		f := found[i]
		if circleHitsRect(b.X, b.Y, b.Radius, parse.Box{X: f.X, Y: f.Y, W: f.W, H: f.H}) {
			t.Fatalf("balloon %d covers its callout", b.Number)
		}
		if circleHitsRect(b.X, b.Y, b.Radius, opt.Title) {
			t.Fatalf("balloon %d sits on the title block", b.Number)
		}
		for _, o := range got[:i] {
			if math.Hypot(b.X-o.X, b.Y-o.Y) < b.Radius+o.Radius {
				t.Fatalf("balloons %d and %d overlap", b.Number, o.Number)
			}
		}
		if math.Hypot(b.AnchorX-clamp(b.X, f.X, f.X+f.W), b.AnchorY-clamp(b.Y, f.Y, f.Y+f.H)) > 0.001 {
			t.Fatalf("anchor not on the text box: %+v", b)
		}
	}
}
