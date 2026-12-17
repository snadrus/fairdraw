package samples

import (
	"github.com/snadrus/fairdraw/internal/drawing"
	"github.com/snadrus/fairdraw/internal/model"
)

// Info describes a bundled sample drawing.
type Info struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Part string `json:"part"`
}

// List describes the bundled drawings.
func List() []Info {
	return []Info{
		{ID: "actuator-bracket", Name: "Actuator Bracket", Part: "NL-AB-4410"},
		{ID: "flanged-bushing", Name: "Flanged Bushing", Part: "NL-FB-2280"},
	}
}

// Sheet builds a sample sheet. ok is false when id is unknown.
func Sheet(id string) (*drawing.Sheet, bool) {
	switch id {
	case "actuator-bracket":
		return Bracket(), true
	case "flanged-bushing":
		return Bushing(), true
	default:
		return nil, false
	}
}

// Header returns Form 1, Form 2, and the demonstration measured results.
func Header(id string) (model.Form1, []model.Form2Row, map[string]string, bool) {
	switch id {
	case "actuator-bracket":
		a, b, c := bracketForm()
		return a, b, c, true
	case "flanged-bushing":
		a, b, c := bushingForm()
		return a, b, c, true
	default:
		return model.Form1{}, nil, nil, false
	}
}

func bracketForm() (model.Form1, []model.Form2Row, map[string]string) {
	f1 := baseForm("NL-AB-4410", "ACTUATOR BRACKET", "C", "FAIR-2026-0142", "SN-00041", "WO-4410-118", "PO-77821")
	f1.Comments = "Sample FAIR. The 0.375 thickness is intentionally out of tolerance."
	f2 := []model.Form2Row{
		{
			MaterialOrProcess: "Aluminum alloy 6061-T6 sheet",
			Specification:     "AMS-QQ-A-250/11",
			Code:              "T6",
			Supplier:          "High Plains Metals, Wichita, KS",
			CustomerApproval:  "Yes",
			Certificate:       "HT-26118",
			Comments:          "Heat lot HP-44821. Sample certificate.",
		},
		{
			MaterialOrProcess: "Sulfuric acid anodize, clear",
			Specification:     "MIL-A-8625 Type II Class 1",
			Code:              "Type II",
			Supplier:          "Summit Coatings, Wichita, KS",
			CustomerApproval:  "Yes",
			Certificate:       "SC-88421",
			Comments:          "Coating thickness recorded on the certificate.",
		},
	}
	results := map[string]string{
		brLen: "4.503", brWid: "2.748", brThk: "0.382", brHole: "0.252",
		brSpX: "3.498", brSpY: "1.751", brRad: "0.128", brSlotW: "0.501",
		brSlotL: "1.249", brAng: "30.2", brPos: "0.007", brFlat: "0.003",
		brPerp: "0.002", brRa: "28", brThr: "Verified",
		brN1: "Verified", brN2: "Verified", brN3: "Verified", brN4: "Verified",
	}
	return f1, f2, results
}

func bushingForm() (model.Form1, []model.Form2Row, map[string]string) {
	f1 := baseForm("NL-FB-2280", "FLANGED BUSHING", "B", "FAIR-2026-0160", "SN-00018", "WO-2280-044", "PO-77890")
	f1.Comments = "Sample FAIR. The bore is intentionally out of tolerance."
	f2 := []model.Form2Row{
		{
			MaterialOrProcess: "Stainless steel 17-4PH bar",
			Specification:     "AMS 5643",
			Code:              "H900",
			Supplier:          "Great Lakes Specialty Steel, Gary, IN",
			CustomerApproval:  "Yes",
			Certificate:       "MTR-17-5520",
			Comments:          "Aged to condition H900. Sample certificate.",
		},
		{
			MaterialOrProcess: "Passivation",
			Specification:     "AMS 2700 Method 1 Type 2",
			Code:              "Type 2",
			Supplier:          "Summit Coatings, Wichita, KS",
			CustomerApproval:  "NA",
			Certificate:       "PV-1904",
			Comments:          "Customer approval is not required for this process.",
		},
	}
	results := map[string]string{
		buFlange: "1.123", buBody: "0.7502", buBore: "0.502",
		buLen: "0.876", buFlThk: "0.124", buBodyL: "0.749",
		buCham: "0.021", buConc: "0.0012", buRa: "14",
		buN1: "Verified", buN2: "Verified", buN3: "Verified", buN4: "Verified",
	}
	return f1, f2, results
}

func baseForm(part, name, rev, fair, serial, wo, po string) model.Form1 {
	return model.Form1{
		PartNumber:               part,
		PartName:                 name,
		SerialNumber:             serial,
		FAIRIdentifier:           fair,
		PartRevision:             rev,
		DrawingNumber:            part,
		DrawingRevision:          rev,
		AdditionalChanges:        "None",
		ManufacturingProcessRef:  wo,
		OrganizationName:         "Northline Precision LLC",
		SupplierCode:             "NL441",
		PurchaseOrder:            po,
		FAIType:                  "detail",
		FAIScope:                 "full",
		Reason:                   "Initial manufacture",
		DocumentedNonconformance: "yes",
		VerifiedBy:               "R. Patel",
		VerifiedDate:             "2026-03-12",
		ReviewedBy:               "S. Ng",
		ReviewedDate:             "2026-03-12",
	}
}
