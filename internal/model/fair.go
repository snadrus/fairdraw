// Package model is the AS9102 Revision C accountability package: Form 1
// (part number), Form 2 (materials, special processes, functional tests),
// and Form 3 (characteristic accountability). Field numbers follow Revision C.
// This is a structured record, not a reproduction of the SAE form artwork.
package model

// Package is one first-article inspection package.
type Package struct {
	Standard string     `json:"standard"`
	Form1    Form1      `json:"form1"`
	Form2    []Form2Row `json:"form2"`
	Form3    []Form3Row `json:"form3"`
}

// Form1 is Part Number Accountability, fields 1–26.
type Form1 struct {
	PartNumber               string     `json:"partNumber"`
	PartName                 string     `json:"partName"`
	SerialNumber             string     `json:"serialNumber"`
	FAIRIdentifier           string     `json:"fairIdentifier"`
	PartRevision             string     `json:"partRevision"`
	DrawingNumber            string     `json:"drawingNumber"`
	DrawingRevision          string     `json:"drawingRevision"`
	AdditionalChanges        string     `json:"additionalChanges"`
	ManufacturingProcessRef  string     `json:"manufacturingProcessRef"`
	OrganizationName         string     `json:"organizationName"`
	SupplierCode             string     `json:"supplierCode"`
	PurchaseOrder            string     `json:"purchaseOrder"`
	FAIType                  string     `json:"faiType"`  // detail or assembly
	FAIScope                 string     `json:"faiScope"` // full or partial
	BaselinePartNumber       string     `json:"baselinePartNumber"`
	Reason                   string     `json:"reason"`
	Index                    []IndexRow `json:"index"`
	DocumentedNonconformance string     `json:"documentedNonconformance"` // yes or no
	VerifiedBy               string     `json:"verifiedBy"`
	VerifiedDate             string     `json:"verifiedDate"`
	ReviewedBy               string     `json:"reviewedBy"`
	ReviewedDate             string     `json:"reviewedDate"`
	CustomerApproval         string     `json:"customerApproval"`
	CustomerApprovalDate     string     `json:"customerApprovalDate"`
	Comments                 string     `json:"comments"`
}

// IndexRow is one Form 1 fields 15–18 entry.
type IndexRow struct {
	PartNumber     string `json:"partNumber"`
	PartName       string `json:"partName"`
	PartType       string `json:"partType"`
	FAIRIdentifier string `json:"fairIdentifier"`
}

// Form2Row is one product-accountability line, fields 5–13.
// Fields 1–4 are repeated from Form 1 and are not stored per row.
type Form2Row struct {
	MaterialOrProcess  string `json:"materialOrProcess"`
	Specification      string `json:"specification"`
	Code               string `json:"code"`
	Supplier           string `json:"supplier"`
	CustomerApproval   string `json:"customerApproval"` // Yes, No, NA
	Certificate        string `json:"certificate"`
	FunctionalTestProc string `json:"functionalTestProc"`
	AcceptanceReport   string `json:"acceptanceReport"`
	Comments           string `json:"comments"`
}

// Form3Row is one characteristic, fields 5–12, plus the numeric limits and
// pass/fail state this bench computes from the requirement and the result.
type Form3Row struct {
	CharNo            int      `json:"charNo"`
	ReferenceLocation string   `json:"referenceLocation"`
	Designator        string   `json:"designator"`
	Requirement       string   `json:"requirement"`
	Nominal           *float64 `json:"nominal,omitempty"`
	LowerLimit        *float64 `json:"lowerLimit,omitempty"`
	UpperLimit        *float64 `json:"upperLimit,omitempty"`
	Unit              string   `json:"unit,omitempty"`
	Kind              string   `json:"kind"`
	Quantity          int      `json:"quantity,omitempty"`
	Decimals          int      `json:"decimals,omitempty"`
	Reference         bool     `json:"reference,omitempty"`
	Results           string   `json:"results"`
	PassFail          string   `json:"passFail"` // pass, fail, pending, na
	Tooling           string   `json:"tooling"`
	Nonconformance    string   `json:"nonconformance"`
	Comments          string   `json:"comments"`
	BalloonX          float64  `json:"balloonX"`
	BalloonY          float64  `json:"balloonY"`
	AnchorX           float64  `json:"anchorX"`
	AnchorY           float64  `json:"anchorY"`
	BalloonR          float64  `json:"balloonR"`
}

// Issue is one validation finding.
type Issue struct {
	Level   string `json:"level"` // error or warning
	Form    string `json:"form"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Counts summarizes Form 3 dispositions.
type Counts struct {
	Total   int `json:"total"`
	Pass    int `json:"pass"`
	Fail    int `json:"fail"`
	Pending int `json:"pending"`
	NA      int `json:"na"`
}

// Count tallies pass/fail on Form 3.
func (p Package) Count() Counts {
	var c Counts
	c.Total = len(p.Form3)
	for _, row := range p.Form3 {
		switch row.PassFail {
		case "pass":
			c.Pass++
		case "fail":
			c.Fail++
		case "na":
			c.NA++
		default:
			c.Pending++
		}
	}
	return c
}
