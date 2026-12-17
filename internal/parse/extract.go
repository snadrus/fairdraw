package parse

import (
	"math"
	"sort"
	"strconv"
)

// Item is one text run on a drawing, in page inches, y-down.
// X,Y is the left of the baseline. W,H bound the glyphs.
type Item struct {
	Text string
	X, Y float64
	W, H float64
	Role string // dim, note, title, zone, ignore, or empty
}

// Box is an axis-aligned rectangle, y-down.
type Box struct {
	X, Y, W, H float64
}

// Contains reports whether the point lies in the box.
func (b Box) Contains(x, y float64) bool {
	return x >= b.X && y >= b.Y && x <= b.X+b.W && y <= b.Y+b.H
}

// Found is a characteristic anchored on the drawing.
type Found struct {
	Characteristic
	X, Y, W, H float64
	Zone       string
}

// Options controls extraction against a sheet.
type Options struct {
	PageW, PageH float64
	Margin       float64
	TitleBlock   Box
	General      GeneralTol
	Unit         string
}

// Extract clusters text runs into callouts, applies the title-block tolerance,
// and tags each hit with a drawing zone (A1–D4).
func Extract(items []Item, opt Options) ([]Found, GeneralTol) {
	if opt.Unit == "" {
		opt.Unit = "in"
	}
	filtered := make([]Item, 0, len(items))
	for _, it := range items {
		if it.Text == "" {
			continue
		}
		switch it.Role {
		case "title", "zone", "ignore":
			continue
		}
		cx, cy := it.X+it.W/2, it.Y+it.H/2
		if opt.TitleBlock.W > 0 && opt.TitleBlock.H > 0 && opt.TitleBlock.Contains(cx, cy) {
			continue
		}
		if opt.Margin > 0 && opt.PageW > 0 && opt.PageH > 0 {
			if cx < opt.Margin || cy < opt.Margin || cx > opt.PageW-opt.Margin || cy > opt.PageH-opt.Margin {
				continue
			}
		}
		filtered = append(filtered, it)
	}
	groups := cluster(filtered)
	gen := opt.General
	// Pass 1: title-block style tolerances that survived filtering
	// (they usually live outside the title block rectangle).
	type prepared struct {
		text string
		box  Box
	}
	prep := make([]prepared, 0, len(groups))
	for _, g := range groups {
		text := joinGroup(g)
		if g2, ok := AbsorbGeneralTol(gen, text); ok {
			gen = g2
			continue
		}
		minX, minY := math.MaxFloat64, math.MaxFloat64
		maxX, maxY := -math.MaxFloat64, -math.MaxFloat64
		for _, it := range g {
			if it.X < minX {
				minX = it.X
			}
			if it.Y < minY {
				minY = it.Y
			}
			if it.X+it.W > maxX {
				maxX = it.X + it.W
			}
			if it.Y+it.H > maxY {
				maxY = it.Y + it.H
			}
		}
		prep = append(prep, prepared{text: text, box: Box{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}})
	}
	var found []Found
	for _, p := range prep {
		chars, g2 := ExtractLine(p.text, gen)
		gen = g2
		if len(chars) == 0 {
			continue
		}
		for i, c := range chars {
			if c.Unit == "" {
				c.Unit = opt.Unit
			}
			f := Found{Characteristic: c, X: p.box.X, Y: p.box.Y, W: p.box.W, H: p.box.H}
			// Nudge multi-hit lines so later balloons don't share an anchor.
			if len(chars) > 1 {
				f.X += float64(i) * (p.box.W / float64(len(chars)))
				f.W = p.box.W / float64(len(chars))
			}
			anchorX := f.X + f.W/2
			anchorY := f.Y + f.H/2
			f.Zone = Zone(anchorX, anchorY, opt.PageW, opt.PageH, opt.Margin)
			found = append(found, f)
		}
	}
	sort.SliceStable(found, func(i, j int) bool {
		const row = 0.18
		ri, rj := math.Floor(found[i].Y/row), math.Floor(found[j].Y/row)
		if ri != rj {
			return ri < rj
		}
		return found[i].X < found[j].X
	})
	return found, gen
}

// Zone maps a page point to an A1–D4 zone. Rows A–D run top to bottom,
// columns 1–4 run left to right, inside the border margin.
func Zone(x, y, pageW, pageH, margin float64) string {
	if pageW <= 2*margin || pageH <= 2*margin {
		return ""
	}
	iw := (pageW - 2*margin) / 4
	ih := (pageH - 2*margin) / 4
	col := int(math.Floor((x - margin) / iw))
	row := int(math.Floor((y - margin) / ih))
	if col < 0 {
		col = 0
	}
	if col > 3 {
		col = 3
	}
	if row < 0 {
		row = 0
	}
	if row > 3 {
		row = 3
	}
	return string(rune('A'+row)) + strconv.Itoa(col+1)
}

func cluster(items []Item) [][]Item {
	if len(items) == 0 {
		return nil
	}
	sorted := append([]Item(nil), items...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if math.Abs(sorted[i].Y-sorted[j].Y) > 0.02 {
			return sorted[i].Y < sorted[j].Y
		}
		return sorted[i].X < sorted[j].X
	})
	var lines [][]Item
	var cur []Item
	lineY := sorted[0].Y
	for _, it := range sorted {
		tol := math.Max(0.035, 0.55*math.Max(it.H, 0.08))
		if cur != nil && math.Abs(it.Y-lineY) > tol {
			lines = append(lines, splitGaps(cur)...)
			cur = nil
		}
		if cur == nil {
			lineY = it.Y
		}
		cur = append(cur, it)
	}
	if cur != nil {
		lines = append(lines, splitGaps(cur)...)
	}
	return lines
}

func splitGaps(line []Item) [][]Item {
	if len(line) == 0 {
		return nil
	}
	sort.SliceStable(line, func(i, j int) bool { return line[i].X < line[j].X })
	var groups [][]Item
	cur := []Item{line[0]}
	prev := line[0]
	for _, it := range line[1:] {
		gap := it.X - (prev.X + prev.W)
		if gap > 0.38 {
			groups = append(groups, cur)
			cur = nil
		}
		cur = append(cur, it)
		prev = it
	}
	groups = append(groups, cur)
	return groups
}

func joinGroup(g []Item) string {
	parts := make([]string, len(g))
	for i, it := range g {
		parts[i] = it.Text
	}
	return stringsJoin(parts)
}

func stringsJoin(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " "
		}
		out += p
	}
	return out
}
