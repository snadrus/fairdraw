package export

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/snadrus/fairdraw/internal/model"
	"github.com/xuri/excelize/v2"
)

// Workbook builds an AS9102 Revision C accountability workbook.
// Field numbers match Revision C. The sheets are not the SAE form artwork.
func Workbook(p model.Package) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", "Form 1"); err != nil {
		return nil, err
	}
	if _, err := f.NewSheet("Form 2"); err != nil {
		return nil, err
	}
	if _, err := f.NewSheet("Form 3"); err != nil {
		return nil, err
	}
	if _, err := f.NewSheet("Validation"); err != nil {
		return nil, err
	}

	title, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 16, Color: "1C2430"},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}
	note, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Italic: true, Size: 9, Color: "5C564C"},
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}
	head, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "F4F0E6", Size: 10},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1C2430"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
	})
	if err != nil {
		return nil, err
	}
	label, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "1C2430", Size: 10},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"E7E1D4"}, Pattern: 1},
	})
	if err != nil {
		return nil, err
	}
	passStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "1C6B43"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"D7E8DC"}, Pattern: 1},
	})
	if err != nil {
		return nil, err
	}
	failStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "8C2F2A"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"F4D6D2"}, Pattern: 1},
	})
	if err != nil {
		return nil, err
	}
	warnStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "8A5A12"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"F8E7C4"}, Pattern: 1},
	})
	if err != nil {
		return nil, err
	}

	if err := writeForm1(f, p.Form1, title, note, head, label); err != nil {
		return nil, err
	}
	if err := writeForm2(f, p, title, note, head); err != nil {
		return nil, err
	}
	if err := writeForm3(f, p, title, note, head, passStyle, failStyle); err != nil {
		return nil, err
	}
	if err := writeValidation(f, model.Validate(p), title, head, failStyle, warnStyle); err != nil {
		return nil, err
	}
	if err := f.SetDocProps(&excelize.DocProperties{
		Title:   "AS9102 Revision C accountability",
		Creator: "Fairdraw",
		Subject: disclaimer,
	}); err != nil {
		return nil, err
	}
	idx, err := f.GetSheetIndex("Form 1")
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(idx)
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeForm1(f *excelize.File, form model.Form1, title, note, head, label int) error {
	sheet := "Form 1"
	if err := f.SetCellValue(sheet, "A1", "AS9102 Rev C  ·  Form 1  ·  Part Number Accountability"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", "A1", title); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A1", "C1"); err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, "A2", disclaimer); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A2", "C2", note); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A2", "C2"); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 2, 32); err != nil {
		return err
	}
	for i, h := range []string{"Field", "Description", "Value"} {
		cell, _ := excelize.CoordinatesToCellName(i+1, 4)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A4", "C4", head); err != nil {
		return err
	}
	scope := form.FAIScope
	if form.BaselinePartNumber != "" && strings.EqualFold(form.FAIScope, "partial") {
		scope = form.FAIScope + " (baseline " + form.BaselinePartNumber + ")"
	}
	rows := [][3]string{
		{"1", "Part Number", form.PartNumber},
		{"2", "Part Name", form.PartName},
		{"3", "Serial Number", form.SerialNumber},
		{"4", "FAIR Identifier", form.FAIRIdentifier},
		{"5", "Part Revision Level", form.PartRevision},
		{"6", "Drawing Number", form.DrawingNumber},
		{"7", "Drawing Revision Level", form.DrawingRevision},
		{"8", "Additional Changes", form.AdditionalChanges},
		{"9", "Manufacturing Process Reference", form.ManufacturingProcessRef},
		{"10", "Organization Name", form.OrganizationName},
		{"11", "Supplier Code", form.SupplierCode},
		{"12", "Purchase Order Number", form.PurchaseOrder},
		{"13", "Detail FAI / Assembly FAI", form.FAIType},
		{"14", "Full FAI / Partial FAI", scope},
		{"14", "Reason for Full / Partial FAI", form.Reason},
		{"19", "FAIR Contains a Documented Nonconformance", form.DocumentedNonconformance},
		{"20", "FAIR Verified By", form.VerifiedBy},
		{"21", "Date", form.VerifiedDate},
		{"22", "FAIR Reviewed / Approved By", form.ReviewedBy},
		{"23", "Date", form.ReviewedDate},
		{"24", "Customer Approval", form.CustomerApproval},
		{"25", "Customer Approval Date", form.CustomerApprovalDate},
		{"26", "Comments", form.Comments},
	}
	for i, row := range rows {
		r := 5 + i
		a, _ := excelize.CoordinatesToCellName(1, r)
		b, _ := excelize.CoordinatesToCellName(2, r)
		c, _ := excelize.CoordinatesToCellName(3, r)
		if err := f.SetCellValue(sheet, a, row[0]); err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, b, row[1]); err != nil {
			return err
		}
		if err := f.SetCellValue(sheet, c, row[2]); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, a, b, label); err != nil {
			return err
		}
	}
	start := 5 + len(rows) + 2
	if err := f.SetCellValue(sheet, "A"+strconv.Itoa(start), "Index of part numbers (fields 15–18)"); err != nil {
		return err
	}
	headers := []string{"15 Part Number", "16 Part Name", "17 Part Type", "18 FAIR Identifier"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, start+1)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A"+strconv.Itoa(start+1), "D"+strconv.Itoa(start+1), head); err != nil {
		return err
	}
	index := form.Index
	if len(index) == 0 {
		index = []model.IndexRow{{}}
	}
	for i, row := range index {
		r := start + 2 + i
		vals := []string{row.PartNumber, row.PartName, row.PartType, row.FAIRIdentifier}
		for c, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(c+1, r)
			if err := f.SetCellValue(sheet, cell, v); err != nil {
				return err
			}
		}
	}
	if err := f.SetColWidth(sheet, "A", "A", 12); err != nil {
		return err
	}
	if err := f.SetColWidth(sheet, "B", "B", 52); err != nil {
		return err
	}
	if err := f.SetColWidth(sheet, "C", "D", 36); err != nil {
		return err
	}
	return nil
}

func writeForm2(f *excelize.File, p model.Package, title, note, head int) error {
	sheet := "Form 2"
	if err := f.SetCellValue(sheet, "A1", "AS9102 Rev C  ·  Form 2  ·  Product Accountability"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", "A1", title); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A1", "I1"); err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, "A2", disclaimer+"  Fields 1–4 repeat Form 1."); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A2", "I2", note); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A2", "I2"); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 2, 32); err != nil {
		return err
	}
	id := []string{
		"1 Part Number", p.Form1.PartNumber,
		"2 Part Name", p.Form1.PartName,
		"3 Serial Number", p.Form1.SerialNumber,
		"4 FAIR Identifier", p.Form1.FAIRIdentifier,
	}
	for i := 0; i < len(id); i += 2 {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		if err := f.SetCellValue(sheet, cell, id[i]+": "+id[i+1]); err != nil {
			return err
		}
	}
	headers := []string{
		"5 Material or Process Name",
		"6 Specification Number",
		"7 Code",
		"8 Supplier",
		"9 Customer Approval Verification",
		"10 Certificate of Conformance Number",
		"11 Functional Test Procedure Number",
		"12 Acceptance Report Number",
		"13 Comments",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 5)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A5", "I5", head); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 5, 30); err != nil {
		return err
	}
	for i, row := range p.Form2 {
		vals := []any{
			row.MaterialOrProcess, row.Specification, row.Code, row.Supplier,
			row.CustomerApproval, row.Certificate, row.FunctionalTestProc,
			row.AcceptanceReport, row.Comments,
		}
		r := 6 + i
		for c, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(c+1, r)
			if err := f.SetCellValue(sheet, cell, v); err != nil {
				return err
			}
		}
	}
	widths := []float64{36, 32, 14, 36, 22, 28, 32, 28, 36}
	for i, w := range widths {
		col, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(sheet, col, col, w); err != nil {
			return err
		}
	}
	return nil
}

func writeForm3(f *excelize.File, p model.Package, title, note, head, passStyle, failStyle int) error {
	sheet := "Form 3"
	if err := f.SetCellValue(sheet, "A1", "AS9102 Rev C  ·  Form 3  ·  Characteristic Accountability"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", "A1", title); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A1", "L1"); err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, "A2", disclaimer+"  Nominal, limits, and pass/fail are computed by Fairdraw from the requirement and the measured result."); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A2", "L2", note); err != nil {
		return err
	}
	if err := f.MergeCell(sheet, "A2", "L2"); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 2, 32); err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, "A3", "1 Part Number: "+p.Form1.PartNumber); err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, "D3", "2 Part Name: "+p.Form1.PartName); err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, "H3", "3 Serial Number: "+p.Form1.SerialNumber); err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, "J3", "4 FAIR Identifier: "+p.Form1.FAIRIdentifier); err != nil {
		return err
	}
	headers := []string{
		"5 Char No.",
		"6 Reference Location",
		"7 Characteristic Designator",
		"8 Requirement",
		"Nominal",
		"Lower Limit",
		"Upper Limit",
		"9 Results",
		"Pass / Fail",
		"10 Designed / Qualified Tooling",
		"11 Nonconformance Number",
		"12 Comments",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 5)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A5", "L5", head); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 5, 30); err != nil {
		return err
	}
	for i, row := range p.Form3 {
		r := 6 + i
		vals := []any{
			row.CharNo,
			row.ReferenceLocation,
			row.Designator,
			row.Requirement,
			numOrBlank(row.Nominal),
			numOrBlank(row.LowerLimit),
			numOrBlank(row.UpperLimit),
			row.Results,
			dispStatus(row.PassFail),
			row.Tooling,
			row.Nonconformance,
			row.Comments,
		}
		for c, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(c+1, r)
			if err := f.SetCellValue(sheet, cell, v); err != nil {
				return err
			}
		}
		statusCell, _ := excelize.CoordinatesToCellName(9, r)
		switch row.PassFail {
		case "pass":
			if err := f.SetCellStyle(sheet, statusCell, statusCell, passStyle); err != nil {
				return err
			}
		case "fail":
			if err := f.SetCellStyle(sheet, statusCell, statusCell, failStyle); err != nil {
				return err
			}
			resCell, _ := excelize.CoordinatesToCellName(8, r)
			if err := f.SetCellStyle(sheet, resCell, resCell, failStyle); err != nil {
				return err
			}
		}
	}
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      5,
		TopLeftCell: "A6",
		ActivePane:  "bottomLeft",
	}); err != nil {
		return err
	}
	widths := []float64{12, 20, 18, 42, 12, 14, 14, 16, 14, 28, 24, 28}
	for i, w := range widths {
		col, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(sheet, col, col, w); err != nil {
			return err
		}
	}
	return nil
}

func writeValidation(f *excelize.File, issues []model.Issue, title, head, failStyle, warnStyle int) error {
	sheet := "Validation"
	if err := f.SetCellValue(sheet, "A1", "Package validation"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", "A1", title); err != nil {
		return err
	}
	for i, h := range []string{"Level", "Form", "Field", "Message"} {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
	}
	if err := f.SetCellStyle(sheet, "A3", "D3", head); err != nil {
		return err
	}
	if len(issues) == 0 {
		if err := f.SetCellValue(sheet, "A4", "No findings."); err != nil {
			return err
		}
	}
	for i, issue := range issues {
		r := 4 + i
		vals := []string{issue.Level, issue.Form, issue.Field, issue.Message}
		for c, v := range vals {
			cell, _ := excelize.CoordinatesToCellName(c+1, r)
			if err := f.SetCellValue(sheet, cell, v); err != nil {
				return err
			}
		}
		style := warnStyle
		if issue.Level == "error" {
			style = failStyle
		}
		cell, _ := excelize.CoordinatesToCellName(1, r)
		if err := f.SetCellStyle(sheet, cell, cell, style); err != nil {
			return err
		}
	}
	if err := f.SetColWidth(sheet, "A", "C", 14); err != nil {
		return err
	}
	return f.SetColWidth(sheet, "D", "D", 88)
}

func numOrBlank(v *float64) any {
	if v == nil {
		return ""
	}
	return *v
}

func dispStatus(s string) string {
	switch s {
	case "pass":
		return "PASS"
	case "fail":
		return "FAIL"
	case "na":
		return "NA"
	default:
		return "PENDING"
	}
}
