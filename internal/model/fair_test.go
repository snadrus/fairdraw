package model

import "testing"

func fptr(v float64) *float64 { return &v }

func TestEvaluateLimits(t *testing.T) {
	row := Form3Row{Nominal: fptr(0.375), LowerLimit: fptr(0.370), UpperLimit: fptr(0.380), Results: "0.382"}
	Evaluate(&row)
	if row.PassFail != "fail" {
		t.Fatalf("got %s", row.PassFail)
	}
	row.Results = "0.380"
	Evaluate(&row)
	if row.PassFail != "pass" {
		t.Fatalf("boundary should pass, got %s", row.PassFail)
	}
	row.Results = ""
	Evaluate(&row)
	if row.PassFail != "pending" {
		t.Fatalf("empty got %s", row.PassFail)
	}
	row.Results = "Verified"
	row.LowerLimit, row.UpperLimit = nil, nil
	row.Kind = "note"
	Evaluate(&row)
	if row.PassFail != "pass" {
		t.Fatalf("attribute got %s", row.PassFail)
	}
	row.Reference = true
	row.Results = "1.250"
	Evaluate(&row)
	if row.PassFail != "na" {
		t.Fatalf("reference got %s", row.PassFail)
	}
}

func TestValidateSignoffAndNonconformance(t *testing.T) {
	p := Package{Form1: Form1{
		PartNumber: "NL-AB-4410", PartName: "ACTUATOR BRACKET", FAIRIdentifier: "FAIR-1",
		OrganizationName: "Northline Precision LLC", Reason: "Initial manufacture",
		FAIType: "detail", FAIScope: "full", DocumentedNonconformance: "no",
		VerifiedBy: "R. Patel", ReviewedBy: "R. Patel",
	}}
	issues := Validate(p)
	if !has(issues, "error", "22") {
		t.Fatalf("expected same-person error, got %+v", issues)
	}
	p.Form1.ReviewedBy = "S. Ng"
	p.Form3 = []Form3Row{{
		CharNo: 1, Requirement: "0.375 ±0.005", Results: "0.382", PassFail: "fail",
		LowerLimit: fptr(0.370), UpperLimit: fptr(0.380),
	}}
	issues = Validate(p)
	if !has(issues, "error", "19") {
		t.Fatalf("expected field 19 error, got %+v", issues)
	}
	p.Form1.DocumentedNonconformance = "yes"
	p.Form3[0].Nonconformance = "NCR-26-018"
	issues = Validate(p)
	for _, is := range issues {
		if is.Level == "error" {
			t.Fatalf("unexpected error %+v", is)
		}
	}
}

func TestPartialNeedsBaseline(t *testing.T) {
	p := Package{Form1: Form1{
		PartNumber: "X", PartName: "Y", FAIRIdentifier: "Z", OrganizationName: "Org",
		Reason: "Design change", FAIType: "detail", FAIScope: "partial",
		DocumentedNonconformance: "no", VerifiedBy: "A", ReviewedBy: "B",
	}}
	if !has(Validate(p), "error", "14") {
		t.Fatal("expected baseline error")
	}
}

func has(issues []Issue, level, field string) bool {
	for _, is := range issues {
		if is.Level == level && is.Field == field {
			return true
		}
	}
	return false
}
