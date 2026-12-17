package service

import (
	"strings"

	"github.com/snadrus/fairdraw/internal/balloon"
	"github.com/snadrus/fairdraw/internal/drawing"
	"github.com/snadrus/fairdraw/internal/model"
	"github.com/snadrus/fairdraw/internal/parse"
)

func characteristics(sh *drawing.Sheet) ([]model.Form3Row, parse.GeneralTol) {
	if sh == nil {
		return []model.Form3Row{}, parse.GeneralTol{}
	}
	found, gen := parse.Extract(sh.TextItems(), sh.ExtractOptions())
	marks := balloon.Place(found, balloon.Options{
		PageW: sh.PageW, PageH: sh.PageH, Margin: sh.Margin, Radius: 0.16,
		Title: parse.Box{X: sh.TitleBlock.X, Y: sh.TitleBlock.Y, W: sh.TitleBlock.W, H: sh.TitleBlock.H},
	})
	rows := make([]model.Form3Row, len(found))
	for i, f := range found {
		m := marks[i]
		rows[i] = model.Form3Row{
			CharNo:            i + 1,
			ReferenceLocation: refLoc(f.Zone),
			Designator:        designatorOf(f.Characteristic),
			Requirement:       f.Raw,
			Nominal:           f.Nominal,
			LowerLimit:        f.Lower,
			UpperLimit:        f.Upper,
			Unit:              f.Unit,
			Kind:              string(f.Kind),
			Quantity:          f.Quantity,
			Decimals:          f.Decimals,
			Reference:         f.Reference,
			Tooling:           toolingFor(f.Kind),
			BalloonX:          m.X,
			BalloonY:          m.Y,
			AnchorX:           m.AnchorX,
			AnchorY:           m.AnchorY,
			BalloonR:          m.Radius,
		}
		model.Evaluate(&rows[i])
	}
	return rows, gen
}

func refLoc(zone string) string {
	if zone == "" {
		return "Sh 1"
	}
	return "Sh 1 / " + zone
}

func designatorOf(c parse.Characteristic) string {
	switch c.Kind {
	case parse.KindGDT:
		if c.GDT != nil && c.GDT.Symbol == "position" {
			return "Key"
		}
		return "Major"
	case parse.KindDiameter:
		if tight(c.Plus) && tight(c.Minus) && (c.Plus != nil || c.Minus != nil) {
			return "Critical"
		}
		return "Major"
	case parse.KindSurface, parse.KindThread, parse.KindLinear:
		return "Major"
	case parse.KindRadius, parse.KindChamfer, parse.KindAngle:
		return "Minor"
	default:
		return ""
	}
}

func tight(p *float64) bool {
	return p != nil && *p <= 0.001+1e-9
}

func toolingFor(k parse.Kind) string {
	switch k {
	case parse.KindGDT:
		return "CMM-NL-01"
	case parse.KindAngle:
		return "SINE BAR"
	case parse.KindSurface:
		return "PROFILOMETER-PR-4"
	case parse.KindThread:
		return "THREAD GAGE"
	case parse.KindNote:
		return "CERT / VISUAL"
	case parse.KindDiameter, parse.KindLinear, parse.KindRadius, parse.KindChamfer:
		return "MIC-0-1"
	default:
		return "VISUAL"
	}
}

func applyResults(rows []model.Form3Row, results map[string]string) {
	for i := range rows {
		if v, ok := results[rows[i].Requirement]; ok {
			rows[i].Results = v
		}
		model.Evaluate(&rows[i])
		if rows[i].PassFail == "fail" && strings.TrimSpace(rows[i].Nonconformance) == "" {
			rows[i].Nonconformance = "NCR-26-018"
			rows[i].Comments = "Sample nonconformance. Intentionally out of tolerance."
		}
	}
}

func applyRequirement(row *model.Form3Row, req string, gen parse.GeneralTol) {
	row.Requirement = strings.TrimSpace(req)
	c, ok := parse.ParseCallout(row.Requirement)
	if !ok {
		row.Kind = string(parse.KindNote)
		row.Nominal, row.LowerLimit, row.UpperLimit = nil, nil, nil
		row.Reference = false
		row.Unit = ""
		row.Quantity = 1
		if row.Tooling == "" {
			row.Tooling = toolingFor(parse.KindNote)
		}
		model.Evaluate(row)
		return
	}
	parse.ApplyGeneral(&c, gen)
	row.Kind = string(c.Kind)
	row.Nominal = c.Nominal
	row.LowerLimit = c.Lower
	row.UpperLimit = c.Upper
	row.Unit = c.Unit
	row.Decimals = c.Decimals
	row.Quantity = c.Quantity
	row.Reference = c.Reference
	if row.Designator == "" {
		row.Designator = designatorOf(c)
	}
	if row.Tooling == "" {
		row.Tooling = toolingFor(c.Kind)
	}
	model.Evaluate(row)
}

func restoreEdits(next, prev []model.Form3Row) []model.Form3Row {
	byReq := map[string]model.Form3Row{}
	for _, r := range prev {
		byReq[r.Requirement] = r
	}
	seen := map[string]bool{}
	used := map[int]bool{}
	maxNo := 0
	for i := range next {
		seen[next[i].Requirement] = true
		if old, ok := byReq[next[i].Requirement]; ok {
			next[i].Results = old.Results
			next[i].Designator = old.Designator
			next[i].Tooling = old.Tooling
			next[i].Nonconformance = old.Nonconformance
			next[i].Comments = old.Comments
			model.Evaluate(&next[i])
		}
		used[next[i].CharNo] = true
		if next[i].CharNo > maxNo {
			maxNo = next[i].CharNo
		}
	}
	for _, old := range prev {
		if seen[old.Requirement] {
			continue
		}
		row := old
		if used[row.CharNo] {
			maxNo++
			row.CharNo = maxNo
		}
		used[row.CharNo] = true
		if row.CharNo > maxNo {
			maxNo = row.CharNo
		}
		next = append(next, row)
	}
	if next == nil {
		next = []model.Form3Row{}
	}
	return next
}

func scrapeTitle(sh *drawing.Sheet) model.Form1 {
	var f model.Form1
	if sh == nil {
		return f
	}
	for _, t := range sh.Texts {
		line := strings.TrimSpace(t.S)
		if line == "" {
			continue
		}
		u := strings.ToUpper(line)
		val := afterColon(line)
		switch {
		case strings.HasPrefix(u, "PART NO"):
			f.PartNumber = val
			if f.DrawingNumber == "" {
				f.DrawingNumber = val
			}
		case strings.HasPrefix(u, "TITLE"), strings.HasPrefix(u, "PART NAME"):
			f.PartName = val
		case strings.HasPrefix(u, "DWG"):
			if val != "" {
				f.DrawingNumber = val
			}
		case strings.HasPrefix(u, "REV"):
			f.PartRevision = val
			f.DrawingRevision = val
		}
	}
	return f
}

func afterColon(s string) string {
	i := strings.Index(s, ":")
	if i < 0 {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(s[i+1:])
}

func normApproval(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "YES":
		return "Yes"
	case "NO":
		return "No"
	case "NA", "N/A":
		return "NA"
	default:
		return strings.TrimSpace(s)
	}
}

func normDesignator(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		return ""
	case "critical":
		return "Critical"
	case "key":
		return "Key"
	case "major":
		return "Major"
	case "minor":
		return "Minor"
	case "flight safety", "flightsafety":
		return "Flight Safety"
	default:
		return strings.TrimSpace(s)
	}
}

func normLower(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
