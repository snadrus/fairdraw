package drawing

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"strconv"
	"strings"

	"github.com/snadrus/fairdraw/internal/pdfio"
)

// ParseSVG reads a simple engineering SVG (line, rect, circle, polyline, text).
func ParseSVG(data []byte) (*Sheet, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	s := &Sheet{Unit: "in", Margin: 0.5, PageW: 17, PageH: 11}
	var stack []string
	var textBuf strings.Builder
	var textAttrs map[string]string
	textDepth := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			attrs := attrMap(t.Attr)
			if name == "svg" && len(stack) == 0 {
				if vb := attrs["viewbox"]; vb != "" {
					if w, h, ok := viewBoxSize(vb); ok {
						s.PageW, s.PageH = w, h
					}
				}
				if m := attrs["data-margin"]; m != "" {
					if v, err := strconv.ParseFloat(m, 64); err == nil {
						s.Margin = v
					}
				}
			}
			if name == "text" && textDepth == 0 {
				textAttrs = attrs
				textBuf.Reset()
				textDepth = 1
			} else if textDepth > 0 {
				textDepth++
			} else {
				s.consumeShape(name, attrs)
			}
			stack = append(stack, name)
		case xml.EndElement:
			name := strings.ToLower(t.Name.Local)
			if textDepth > 0 {
				textDepth--
				if textDepth == 0 && name == "text" {
					s.consumeText(textAttrs, strings.TrimSpace(textBuf.String()))
					textAttrs = nil
				}
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if textDepth > 0 {
				textBuf.Write(t)
			}
		}
	}
	if s.PageW <= 0 || s.PageH <= 0 {
		return nil, fmt.Errorf("svg: missing page size")
	}
	return s, nil
}

func (s *Sheet) consumeShape(name string, a map[string]string) {
	st := styleFromClass(a["class"])
	switch name {
	case "line":
		x1, y1 := fnum(a["x1"]), fnum(a["y1"])
		x2, y2 := fnum(a["x2"]), fnum(a["y2"])
		s.Line(x1, y1, x2, y2, st)
	case "rect":
		x, y := fnum(a["x"]), fnum(a["y"])
		w, h := fnum(a["width"]), fnum(a["height"])
		if a["id"] == "titleblock" {
			s.TitleBlock = Box{X: x, Y: y, W: w, H: h}
		}
		if w > 0 && h > 0 && a["id"] != "titleblock" {
			s.Rect(x, y, w, h, st)
		}
	case "circle":
		s.AddCircle(fnum(a["cx"]), fnum(a["cy"]), fnum(a["r"]), st)
	case "polyline", "polygon":
		pts := parsePoints(a["points"])
		s.Polyline(pts, st)
	}
}

func (s *Sheet) consumeText(a map[string]string, text string) {
	if text == "" {
		return
	}
	size := fnum(a["font-size"])
	if size <= 0 {
		size = 0.09
	}
	align := "start"
	switch a["text-anchor"] {
	case "middle":
		align = "middle"
	case "end":
		align = "end"
	}
	role := roleFromClass(a["class"])
	s.Label(fnum(a["x"]), fnum(a["y"]), text, size, align, role)
}

func attrMap(attrs []xml.Attr) map[string]string {
	m := make(map[string]string, len(attrs))
	for _, a := range attrs {
		m[strings.ToLower(a.Name.Local)] = a.Value
	}
	return m
}

func fnum(s string) float64 {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(s, "in"), "px"))
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func viewBoxSize(v string) (float64, float64, bool) {
	f := strings.Fields(strings.ReplaceAll(v, ",", " "))
	if len(f) != 4 {
		return 0, 0, false
	}
	w, err1 := strconv.ParseFloat(f[2], 64)
	h, err2 := strconv.ParseFloat(f[3], 64)
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return 0, 0, false
	}
	return w, h, true
}

func parsePoints(s string) [][2]float64 {
	s = strings.ReplaceAll(s, ",", " ")
	f := strings.Fields(s)
	var pts [][2]float64
	for i := 0; i+1 < len(f); i += 2 {
		x, err1 := strconv.ParseFloat(f[i], 64)
		y, err2 := strconv.ParseFloat(f[i+1], 64)
		if err1 != nil || err2 != nil {
			continue
		}
		pts = append(pts, [2]float64{x, y})
	}
	return pts
}

func styleFromClass(class string) Style {
	for _, c := range strings.Fields(class) {
		switch c {
		case "border", "visible", "thin", "center", "hidden", "dim", "hatch":
			return Style(c)
		}
	}
	return StyleVisible
}

func roleFromClass(class string) string {
	for _, c := range strings.Fields(class) {
		if strings.HasPrefix(c, "t-") {
			return strings.TrimPrefix(c, "t-")
		}
	}
	return ""
}

// FromPDF extracts text positions from the first page. Vectors are not rebuilt;
// the original file can still be stamped with balloons.
func FromPDF(data []byte) (*Sheet, error) {
	pages, err := pdfio.ExtractText(data)
	if err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("pdf: no pages")
	}
	pg := pages[0]
	s := &Sheet{
		PageW:  pg.Width / 72,
		PageH:  pg.Height / 72,
		Margin: 0.35,
		Unit:   "in",
	}
	// Title blocks on these sheets sit in the lower-right. The rectangle is a
	// hint; phrase filters still drop title lines that fall outside it.
	s.TitleBlock = Box{X: s.PageW * 0.55, Y: s.PageH * 0.74, W: s.PageW * 0.42, H: s.PageH * 0.24}
	for _, sp := range pg.Spans {
		size := sp.Size / 72
		if size <= 0 {
			size = 0.09
		}
		baseline := s.PageH - sp.Y/72
		s.Texts = append(s.Texts, Text{
			S: sp.Text, X: sp.X / 72, Y: baseline, Size: size, Align: "start",
		})
	}
	return s, nil
}

// PageSizeOfImage returns a sheet size in inches that preserves pixel aspect,
// fitting the long side to a B-size sheet.
func PageSizeOfImage(data []byte) (w, h float64, err error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0, fmt.Errorf("image: empty")
	}
	aspect := float64(cfg.Width) / float64(cfg.Height)
	if aspect >= 1 {
		w = 17
		h = 17 / aspect
	} else {
		h = 11
		w = 11 * aspect
	}
	return w, h, nil
}
