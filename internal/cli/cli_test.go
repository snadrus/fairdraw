package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestCLISamplesBalloonAndExport(t *testing.T) {
	dir := t.TempDir()
	if code := Run([]string{"samples", "-out", dir}); code != 0 {
		t.Fatalf("samples exit %d", code)
	}
	pdf := filepath.Join(dir, "actuator-bracket.pdf")
	if _, err := os.Stat(pdf); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "flanged-bushing.svg")); err != nil {
		t.Fatal(err)
	}
	outPDF := filepath.Join(dir, "ballooned.pdf")
	if code := Run([]string{"balloon", "-in", pdf, "-out", outPDF}); code != 0 {
		t.Fatalf("balloon exit %d", code)
	}
	b, err := os.ReadFile(outPDF)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatal("balloon output is not a pdf")
	}
	xlsx := filepath.Join(dir, "fair.xlsx")
	if code := Run([]string{"export", "-in", pdf, "-out", xlsx}); code != 0 {
		t.Fatalf("export exit %d", code)
	}
	wb, err := excelize.OpenFile(xlsx)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := wb.GetRows("Form 3")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 5 {
		t.Fatalf("form 3 rows %d", len(rows))
	}
	found := false
	for _, row := range rows {
		for _, cell := range row {
			if cell == "NL-AB-4410" || cell == "4.500 ±0.010" {
				found = true
			}
		}
	}
	part, err := wb.GetRows("Form 1")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range part {
		for _, cell := range row {
			if cell == "NL-AB-4410" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("exported workbook is missing the bracket part number and callouts")
	}
	if code := Run([]string{"help"}); code != 0 {
		t.Fatal(code)
	}
	if code := Run([]string{"nope"}); code != 2 {
		t.Fatalf("exit %d", code)
	}
}
