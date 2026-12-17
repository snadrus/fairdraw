// Package balloon places numbered inspection balloons and leader anchors.
package balloon

import (
	"math"

	"github.com/snadrus/fairdraw/internal/parse"
)

// Balloon is a numbered circle and the point its leader touches.
type Balloon struct {
	Number           int
	X, Y             float64
	AnchorX, AnchorY float64
	Radius           float64
}

// Options describes the sheet the balloons must stay on.
type Options struct {
	PageW, PageH float64
	Margin       float64
	Title        parse.Box
	Radius       float64
}

// Place numbers characteristics in their current order and parks each balloon
// where it does not cover the callout text, the title block, or another balloon.
func Place(found []parse.Found, opt Options) []Balloon {
	r := opt.Radius
	if r <= 0 {
		r = 0.16
	}
	boxes := make([]parse.Box, len(found))
	for i, f := range found {
		boxes[i] = parse.Box{X: f.X, Y: f.Y, W: f.W, H: f.H}
	}
	dirs := [][2]float64{
		{1, -1}, {0.65, -1}, {1, -0.25}, {1, 0.35},
		{-1, -1}, {0, -1}, {1, 1}, {-0.4, -1},
		{-1, 0.2}, {0.2, 1}, {-1, 1}, {0, 1},
	}
	dists := []float64{0.46, 0.70, 0.96, 1.28, 1.62}
	out := make([]Balloon, 0, len(found))
	for i, f := range found {
		cx0 := f.X + f.W/2
		cy0 := f.Y + f.H/2
		bestX, bestY := cx0+0.55, cy0-0.55
		bestScore := math.MaxFloat64
		placed := false
		for _, edge := range []float64{opt.Margin, 0.08} {
			for _, dist := range dists {
				for _, d := range dirs {
					mag := math.Hypot(d[0], d[1])
					dx, dy := d[0]/mag, d[1]/mag
					x := cx0 + dx*(dist+r)
					y := cy0 + dy*(dist+r)
					if !inside(x, y, r, opt.PageW, opt.PageH, edge) {
						continue
					}
					if blocked(x, y, r, boxes, out, opt.Title) {
						continue
					}
					score := dist + 0.15*math.Max(dy, 0) + 0.05*math.Max(-dx, 0)
					if score < bestScore {
						bestScore = score
						bestX, bestY = x, y
						placed = true
					}
				}
			}
			if placed {
				break
			}
		}
		ax, ay := closestOnRect(bestX, bestY, f.X, f.Y, f.W, f.H)
		out = append(out, Balloon{
			Number: i + 1, X: bestX, Y: bestY,
			AnchorX: ax, AnchorY: ay, Radius: r,
		})
	}
	return out
}

func inside(x, y, r, pageW, pageH, edge float64) bool {
	return x >= edge+r && y >= edge+r && x <= pageW-edge-r && y <= pageH-edge-r
}

func blocked(x, y, r float64, boxes []parse.Box, have []Balloon, title parse.Box) bool {
	if title.W > 0 && title.H > 0 && circleHitsRect(x, y, r+0.02, title) {
		return true
	}
	for _, b := range boxes {
		if b.W <= 0 && b.H <= 0 {
			continue
		}
		pad := parse.Box{X: b.X - 0.03, Y: b.Y - 0.03, W: b.W + 0.06, H: b.H + 0.06}
		if circleHitsRect(x, y, r, pad) {
			return true
		}
	}
	for _, o := range have {
		if math.Hypot(x-o.X, y-o.Y) < r+o.Radius+0.06 {
			return true
		}
	}
	return false
}

func circleHitsRect(cx, cy, r float64, b parse.Box) bool {
	nx := clamp(cx, b.X, b.X+b.W)
	ny := clamp(cy, b.Y, b.Y+b.H)
	dx, dy := cx-nx, cy-ny
	return dx*dx+dy*dy < r*r
}

func closestOnRect(px, py, x, y, w, h float64) (float64, float64) {
	return clamp(px, x, x+w), clamp(py, y, y+h)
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
