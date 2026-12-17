package export

import (
	"strconv"

	"github.com/snadrus/fairdraw/internal/drawing"
	"github.com/snadrus/fairdraw/internal/model"
)

// Marks converts Form 3 balloon coordinates into drawing marks.
func Marks(rows []model.Form3Row) []drawing.Mark {
	out := make([]drawing.Mark, 0, len(rows))
	for _, r := range rows {
		radius := r.BalloonR
		if radius <= 0 {
			radius = 0.16
		}
		out = append(out, drawing.Mark{
			Label:   strconv.Itoa(r.CharNo),
			X:       r.BalloonX,
			Y:       r.BalloonY,
			AnchorX: r.AnchorX,
			AnchorY: r.AnchorY,
			R:       radius,
		})
	}
	return out
}
