package service

import (
	"archive/zip"
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/snadrus/fairdraw/internal/export"
	"github.com/snadrus/fairdraw/internal/model"
	"github.com/snadrus/fairdraw/internal/pdfio"
	"github.com/xuri/excelize/v2"
)

func TestOpenSampleValidatesAndFailsOne(t *testing.T) {
	svc := New()
	dto, err := svc.OpenSample("actuator-bracket", "pdf", true)
	if err != nil {
		t.Fatal(err)
	}
	if dto.Form1.PartNumber != "NL-AB-4410" {
		t.Fatalf("part %s", dto.Form1.PartNumber)
	}
	if dto.Counts.Total < 15 {
		t.Fatalf("characteristics %d", dto.Counts.Total)
	}
	if dto.Counts.Fail != 1 {
		t.Fatalf("fails %d", dto.Counts.Fail)
	}
	errs := 0
	for _, issue := range dto.Validation {
		if issue.Level == "error" {
			errs++
			t.Errorf("validation error: %s", issue.Message)
		}
	}
	if errs != 0 {
		t.Fatalf("%d errors", errs)
	}
	var thick *model.Form3Row
	for i := range dto.Form3 {
		if strings.HasPrefix(dto.Form3[i].Requirement, "0.375") {
			thick = &dto.Form3[i]
		}
	}
	if thick == nil || thick.PassFail != "fail" {
		t.Fatalf("thickness row %+v", thick)
	}
	if thick.LowerLimit == nil || thick.UpperLimit == nil {
		t.Fatal("missing limits")
	}
	fixed := "0.375"
	dto, err = svc.UpdateChar(dto.ID, thick.CharNo, CharPatch{Results: &fixed})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range dto.Form3 {
		if row.CharNo == thick.CharNo && row.PassFail != "pass" {
			t.Fatalf("expected pass, got %s", row.PassFail)
		}
	}
	again := "0.382"
	dto, err = svc.UpdateChar(dto.ID, thick.CharNo, CharPatch{Results: &again})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range dto.Form3 {
		if row.CharNo == thick.CharNo && row.PassFail != "fail" {
			t.Fatalf("expected fail, got %s", row.PassFail)
		}
	}

	xlsx, err := svc.ExportXLSX(dto.ID)
	if err != nil {
		t.Fatal(err)
	}
	wb, err := excelize.OpenReader(bytes.NewReader(xlsx))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := wb.GetRows("Form 1")
	if err != nil {
		t.Fatal(err)
	}
	if !sheetContains(rows, "NL-AB-4410") {
		t.Fatal("workbook missing part number")
	}
	f3, err := wb.GetRows("Form 3")
	if err != nil {
		t.Fatal(err)
	}
	if !sheetContains(f3, "FAIL") || !sheetContains(f3, "0.375 ±0.005") {
		t.Fatal("workbook missing the failed characteristic")
	}

	pdf, err := svc.ExportPDF(dto.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Fatal("pdf header")
	}
	pages, err := pdfio.ExtractText(pdf)
	if err != nil {
		t.Fatal(err)
	}
	blob := ""
	for _, p := range pages {
		for _, sp := range p.Spans {
			blob += sp.Text + "\n"
		}
	}
	if !strings.Contains(blob, "4.500") {
		t.Fatal("ballooned pdf lost the overall length")
	}
	if !strings.Contains(blob, strconv.Itoa(thick.CharNo)) {
		t.Fatalf("ballooned pdf missing balloon %d", thick.CharNo)
	}

	z, err := svc.ExportZip(dto.ID)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	for _, name := range []string{"as9102-revc.xlsx", "ballooned.pdf", "fair.json"} {
		if !names[name] {
			t.Errorf("zip missing %s", name)
		}
	}

	js, err := svc.ExportJSON(dto.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(js, []byte(`"lowerLimit": 0`)) && !bytes.Contains(js, []byte(`"lowerLimit":0`)) {
		// GD&T flatness lower limit is zero and must survive encoding.
		found := false
		for _, row := range dto.Form3 {
			if row.Kind == "gdt" && row.LowerLimit != nil && *row.LowerLimit == 0 {
				found = true
			}
		}
		if found && !bytes.Contains(js, []byte("lowerLimit")) {
			t.Fatal("json dropped a zero lower limit")
		}
	}
}

func TestBushingAndManualBalloon(t *testing.T) {
	svc := New()
	dto, err := svc.OpenSample("flanged-bushing", "svg", true)
	if err != nil {
		t.Fatal(err)
	}
	if dto.Counts.Fail != 1 {
		t.Fatalf("fails %d", dto.Counts.Fail)
	}
	for _, issue := range dto.Validation {
		if issue.Level == "error" {
			t.Errorf("error: %s", issue.Message)
		}
	}
	before := dto.Counts.Total
	dto, err = svc.AddBalloon(dto.ID, 2.2, 3.4, "1.000 ±0.010")
	if err != nil {
		t.Fatal(err)
	}
	if dto.Counts.Total != before+1 {
		t.Fatalf("count %d", dto.Counts.Total)
	}
	var added model.Form3Row
	for _, row := range dto.Form3 {
		if row.Requirement == "1.000 ±0.010" {
			added = row
		}
	}
	if added.CharNo == 0 || added.LowerLimit == nil || added.UpperLimit == nil {
		t.Fatalf("manual row %+v", added)
	}
	dto, err = svc.MoveBalloon(dto.ID, added.CharNo, 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	dto, err = svc.DeleteBalloon(dto.ID, added.CharNo)
	if err != nil {
		t.Fatal(err)
	}
	if dto.Counts.Total != before {
		t.Fatalf("after delete %d", dto.Counts.Total)
	}
}

func TestUploadUsesSameService(t *testing.T) {
	svc := New()
	src, err := svc.OpenSample("actuator-bracket", "pdf", false)
	if err != nil {
		t.Fatal(err)
	}
	file, _, name, err := svc.Drawing(src.ID)
	if err != nil {
		t.Fatal(err)
	}
	up, err := svc.OpenUpload(name, file)
	if err != nil {
		t.Fatal(err)
	}
	if up.Form1.PartNumber != "NL-AB-4410" {
		t.Fatalf("scraped part %q", up.Form1.PartNumber)
	}
	if up.Counts.Total < 15 {
		t.Fatalf("uploaded characteristics %d", up.Counts.Total)
	}
	if up.Counts.Fail != 0 {
		t.Fatalf("upload should not invent results, fails=%d", up.Counts.Fail)
	}
	pdf, err := svc.ExportPDF(up.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Fatal("stamped pdf")
	}
	pages, err := pdfio.ExtractText(pdf)
	if err != nil {
		t.Fatal(err)
	}
	blob := spanBlob(pages)
	if !strings.Contains(blob, "NL-AB-4410") {
		t.Fatal("stamp dropped the title block")
	}
	if !strings.Contains(blob, "1") {
		t.Fatal("stamp dropped balloon numbers")
	}
}

func TestSameReviewerIsAnError(t *testing.T) {
	svc := New()
	dto, err := svc.OpenSample("flanged-bushing", "pdf", true)
	if err != nil {
		t.Fatal(err)
	}
	dto.Form1.ReviewedBy = dto.Form1.VerifiedBy
	dto, err = svc.UpdateForm1(dto.ID, dto.Form1)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, issue := range dto.Validation {
		if issue.Field == "22" && issue.Level == "error" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected field 22 error")
	}
}

func TestWorkbookStandalone(t *testing.T) {
	svc := New()
	dto, err := svc.OpenSample("actuator-bracket", "pdf", true)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := export.Workbook(model.Package{Standard: "AS9102C", Form1: dto.Form1, Form2: dto.Form2, Form3: dto.Form3})
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 1000 {
		t.Fatalf("workbook too small: %d", len(raw))
	}
}

func sheetContains(rows [][]string, needle string) bool {
	for _, r := range rows {
		for _, c := range r {
			if strings.Contains(c, needle) {
				return true
			}
		}
	}
	return false
}

func spanBlob(pages []pdfio.PageText) string {
	var b strings.Builder
	for _, p := range pages {
		for _, sp := range p.Spans {
			b.WriteString(sp.Text)
			b.WriteByte('\n')
		}
	}
	return b.String()
}
