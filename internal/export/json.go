package export

import (
	"encoding/json"

	"github.com/snadrus/fairdraw/internal/model"
)

// Meta is the drawing identity stored beside the forms.
type Meta struct {
	FileName   string  `json:"fileName"`
	MediaType  string  `json:"mediaType"`
	PageWidth  float64 `json:"pageWidth"`
	PageHeight float64 `json:"pageHeight"`
	Unit       string  `json:"unit"`
}

// Document is the JSON accountability package.
type Document struct {
	Standard   string           `json:"standard"`
	Disclaimer string           `json:"disclaimer"`
	Drawing    Meta             `json:"drawing"`
	Form1      model.Form1      `json:"form1"`
	Form2      []model.Form2Row `json:"form2"`
	Form3      []model.Form3Row `json:"form3"`
	Validation []model.Issue    `json:"validation"`
	Counts     model.Counts     `json:"counts"`
}

const disclaimer = "AS9102 Revision C accountability data. Field numbers follow Revision C. This package is not the SAE/IAQG form artwork."

// JSONDocument serializes the package and its validation state.
func JSONDocument(p model.Package, meta Meta) ([]byte, error) {
	if p.Form2 == nil {
		p.Form2 = []model.Form2Row{}
	}
	if p.Form3 == nil {
		p.Form3 = []model.Form3Row{}
	}
	doc := Document{
		Standard:   p.Standard,
		Disclaimer: disclaimer,
		Drawing:    meta,
		Form1:      p.Form1,
		Form2:      p.Form2,
		Form3:      p.Form3,
		Validation: model.Validate(p),
		Counts:     p.Count(),
	}
	if doc.Validation == nil {
		doc.Validation = []model.Issue{}
	}
	if doc.Standard == "" {
		doc.Standard = "AS9102C"
	}
	return json.MarshalIndent(doc, "", "  ")
}
