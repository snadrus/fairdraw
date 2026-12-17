package samples

import (
	"math"
	"testing"

	"github.com/snadrus/fairdraw/internal/balloon"
	"github.com/snadrus/fairdraw/internal/drawing"
	"github.com/snadrus/fairdraw/internal/parse"
)

func TestSamplesExtractExpectedCallouts(t *testing.T) {
	cases := []struct {
		id   string
		want []string
		zone string
		at   string
	}{
		{"actuator-bracket", []string{
			brLen, brWid, brThk, brHole, brSpX, brSpY, brRad, brSlotW, brSlotL,
			brAng, brPos, brFlat, brPerp, brRa, brThr, brN1, brN2, brN3, brN4,
		}, "A1", brLen},
		{"flanged-bushing", []string{
			buFlange, buBody, buBore, buLen, buFlThk, buBodyL, buCham, buConc, buRa,
			buN1, buN2, buN3, buN4,
		}, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			sh, ok := Sheet(tc.id)
			if !ok {
				t.Fatal("missing sample")
			}
			found := extract(sh)
			got := map[string]parse.Found{}
			for _, f := range found {
				if _, dup := got[f.Raw]; dup {
					t.Errorf("duplicate requirement %q", f.Raw)
				}
				got[f.Raw] = f
			}
			for _, w := range tc.want {
				f, ok := got[w]
				if !ok {
					t.Errorf("missing %q", w)
					continue
				}
				if f.Zone == "" || len(f.Zone) != 2 {
					t.Errorf("%q zone %q", w, f.Zone)
				}
			}
			if len(got) != len(tc.want) {
				var extra []string
				want := map[string]bool{}
				for _, w := range tc.want {
					want[w] = true
				}
				for k := range got {
					if !want[k] {
						extra = append(extra, k)
					}
				}
				t.Errorf("found %d want %d extra=%v", len(got), len(tc.want), extra)
			}
			if tc.at != "" {
				if got[tc.at].Zone != tc.zone {
					t.Errorf("%s zone %s want %s (bbox %.3f,%.3f)", tc.at, got[tc.at].Zone, tc.zone, got[tc.at].X, got[tc.at].Y)
				}
			}
			assertTextClear(t, sh)
			assertBalloons(t, sh, found)
			assertPDFAgrees(t, sh, got)
		})
	}
}

func extract(sh *drawing.Sheet) []parse.Found {
	found, _ := parse.Extract(sh.TextItems(), sh.ExtractOptions())
	return found
}

func assertTextClear(t *testing.T, sh *drawing.Sheet) {
	t.Helper()
	items := sh.TextItems()
	for i := 0; i < len(items); i++ {
		a := items[i]
		if a.Role == "tol" || a.Role == "ignore" {
			continue
		}
		for j := i + 1; j < len(items); j++ {
			b := items[j]
			if b.Role == "tol" || b.Role == "ignore" {
				continue
			}
			area := overlapArea(a, b)
			if area > 0.012 {
				t.Errorf("text overlap %.3f in² between %q and %q", area, a.Text, b.Text)
			}
		}
		cx, cy := a.X+a.W/2, a.Y+a.H/2
		if sh.TitleBlock.W > 0 && cx >= sh.TitleBlock.X && cx <= sh.TitleBlock.X+sh.TitleBlock.W &&
			cy >= sh.TitleBlock.Y && cy <= sh.TitleBlock.Y+sh.TitleBlock.H {
			t.Errorf("callout %q sits in the title block", a.Text)
		}
	}
}

func overlapArea(a, b parse.Item) float64 {
	x1 := math.Max(a.X, b.X)
	y1 := math.Max(a.Y, b.Y)
	x2 := math.Min(a.X+a.W, b.X+b.W)
	y2 := math.Min(a.Y+a.H, b.Y+b.H)
	if x2 <= x1 || y2 <= y1 {
		return 0
	}
	return (x2 - x1) * (y2 - y1)
}

func assertBalloons(t *testing.T, sh *drawing.Sheet, found []parse.Found) {
	t.Helper()
	marks := balloon.Place(found, balloon.Options{
		PageW: sh.PageW, PageH: sh.PageH, Margin: sh.Margin, Radius: 0.16,
		Title: parse.Box{X: sh.TitleBlock.X, Y: sh.TitleBlock.Y, W: sh.TitleBlock.W, H: sh.TitleBlock.H},
	})
	if len(marks) != len(found) {
		t.Fatalf("balloons %d found %d", len(marks), len(found))
	}
	for i, m := range marks {
		if m.X < 0.15 || m.Y < 0.15 || m.X > sh.PageW-0.15 || m.Y > sh.PageH-0.15 {
			t.Errorf("balloon %d off page %+v", m.Number, m)
		}
		f := found[i]
		if circleHits(m.X, m.Y, m.Radius*0.6, f.X, f.Y, f.W, f.H) {
			t.Errorf("balloon %d covers %q", m.Number, f.Raw)
		}
		for _, o := range marks[:i] {
			if math.Hypot(m.X-o.X, m.Y-o.Y) < (m.Radius+o.Radius)*0.85 {
				t.Errorf("balloons %d and %d overlap", m.Number, o.Number)
			}
		}
	}
}

func circleHits(cx, cy, r, x, y, w, h float64) bool {
	nx := cx
	if nx < x {
		nx = x
	} else if nx > x+w {
		nx = x + w
	}
	ny := cy
	if ny < y {
		ny = y
	} else if ny > y+h {
		ny = y + h
	}
	dx, dy := cx-nx, cy-ny
	return dx*dx+dy*dy < r*r
}

func assertPDFAgrees(t *testing.T, sh *drawing.Sheet, want map[string]parse.Found) {
	t.Helper()
	raw := sh.RenderPDF(nil)
	back, err := drawing.FromPDF(raw)
	if err != nil {
		t.Fatal(err)
	}
	// Use the authored title block and margin so zone filtering matches.
	back.TitleBlock = sh.TitleBlock
	back.Margin = sh.Margin
	found, _ := parse.Extract(back.TextItems(), back.ExtractOptions())
	got := map[string]bool{}
	for _, f := range found {
		got[f.Raw] = true
	}
	for k := range want {
		if !got[k] {
			t.Errorf("PDF extract missed %q", k)
		}
	}
}
