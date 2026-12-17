package export

import (
	"github.com/snadrus/fairdraw/internal/drawing"
	"github.com/snadrus/fairdraw/internal/model"
	"github.com/snadrus/fairdraw/internal/pdfio"
)

// BalloonPDF draws numbered balloons onto the drawing.
// Vector sheets and raster backgrounds are redrawn. An uploaded PDF is stamped
// in place. Anything else is reconstructed from the extracted text.
func BalloonPDF(sh *drawing.Sheet, file []byte, media string, pageW, pageH float64, rows []model.Form3Row) ([]byte, error) {
	marks := Marks(rows)
	if sh != nil && (sh.HasVectors() || len(sh.Raster) > 0) {
		return sh.RenderPDF(marks), nil
	}
	if media == "application/pdf" && len(file) > 0 && pageW > 0 && pageH > 0 {
		stream := drawing.BalloonStream(pageW, pageH, marks)
		if out, err := pdfio.Stamp(file, 0, stream); err == nil {
			return out, nil
		}
	}
	blank := reconstruct(pageW, pageH, sh)
	return blank.RenderPDF(marks), nil
}

func reconstruct(pageW, pageH float64, src *drawing.Sheet) *drawing.Sheet {
	if pageW <= 0 {
		pageW = 17
	}
	if pageH <= 0 {
		pageH = 11
	}
	s := &drawing.Sheet{PageW: pageW, PageH: pageH, Margin: 0.5, Unit: "in", Name: "reconstructed"}
	if src != nil {
		s.Texts = append([]drawing.Text(nil), src.Texts...)
		s.TitleBlock = src.TitleBlock
		s.Margin = src.Margin
		s.General = src.General
		if src.Name != "" {
			s.Name = src.Name
		}
	}
	m := s.Margin
	if m <= 0 {
		m = 0.5
	}
	s.Rect(m, m, pageW-2*m, pageH-2*m, drawing.StyleBorder)
	return s
}
