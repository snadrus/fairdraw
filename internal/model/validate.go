package model

import (
	"fmt"
	"regexp"
	"strings"
)

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

var designators = map[string]bool{
	"": true, "Critical": true, "Key": true, "Major": true, "Minor": true, "Flight Safety": true,
}

var partTypes = map[string]bool{
	"Detail": true, "Sub-Assembly": true, "Assembly": true, "COTS": true,
	"Software": true, "Standard Catalogue": true,
}

// Validate checks an AS9102C package. Export is still allowed when issues exist;
// callers surface them in the workbook and the UI.
func Validate(p Package) []Issue {
	var out []Issue
	f := p.Form1
	req := func(field, name, val string) {
		if strings.TrimSpace(val) == "" {
			out = append(out, Issue{Level: "error", Form: "1", Field: field, Message: name + " is required."})
		}
	}
	req("1", "Part number", f.PartNumber)
	req("2", "Part name", f.PartName)
	req("4", "FAIR identifier", f.FAIRIdentifier)
	req("10", "Organization name", f.OrganizationName)
	req("14", "Reason for full / partial FAI", f.Reason)

	switch strings.ToLower(strings.TrimSpace(f.FAIType)) {
	case "detail", "assembly":
	default:
		out = append(out, Issue{Level: "error", Form: "1", Field: "13", Message: "Field 13 must be detail or assembly."})
	}
	switch strings.ToLower(strings.TrimSpace(f.FAIScope)) {
	case "full":
	case "partial":
		if strings.TrimSpace(f.BaselinePartNumber) == "" {
			out = append(out, Issue{Level: "error", Form: "1", Field: "14", Message: "A partial FAI needs the baseline part number and revision."})
		}
	default:
		out = append(out, Issue{Level: "error", Form: "1", Field: "14", Message: "Field 14 must be full or partial."})
	}
	nc := strings.ToLower(strings.TrimSpace(f.DocumentedNonconformance))
	if nc != "yes" && nc != "no" {
		out = append(out, Issue{Level: "error", Form: "1", Field: "19", Message: "Field 19 must be yes or no."})
	}
	if strings.TrimSpace(f.VerifiedBy) == "" || strings.TrimSpace(f.ReviewedBy) == "" {
		out = append(out, Issue{Level: "error", Form: "1", Field: "20", Message: "Field 20 (verified by) and field 22 (reviewed/approved by) are both required."})
	} else if strings.EqualFold(strings.TrimSpace(f.VerifiedBy), strings.TrimSpace(f.ReviewedBy)) {
		out = append(out, Issue{Level: "error", Form: "1", Field: "22", Message: "Field 22 must be a different person than field 20."})
	}
	if f.VerifiedDate != "" && !dateRe.MatchString(f.VerifiedDate) {
		out = append(out, Issue{Level: "warning", Form: "1", Field: "21", Message: "Verified date should be YYYY-MM-DD."})
	}
	if f.ReviewedDate != "" && !dateRe.MatchString(f.ReviewedDate) {
		out = append(out, Issue{Level: "warning", Form: "1", Field: "23", Message: "Reviewed date should be YYYY-MM-DD."})
	}
	if strings.EqualFold(f.FAIType, "assembly") && len(f.Index) == 0 {
		out = append(out, Issue{Level: "error", Form: "1", Field: "15", Message: "An assembly FAI must list component part numbers in fields 15–18."})
	}
	for i, row := range f.Index {
		if strings.TrimSpace(row.PartNumber) == "" {
			out = append(out, Issue{Level: "error", Form: "1", Field: "15", Message: fmt.Sprintf("Index row %d is missing a part number.", i+1)})
		}
		if row.PartType != "" && !partTypes[row.PartType] {
			out = append(out, Issue{Level: "warning", Form: "1", Field: "17", Message: fmt.Sprintf("Index row %d part type %q is not a Revision C part type.", i+1, row.PartType)})
		}
	}

	anyBad := false
	for _, row := range p.Form3 {
		if row.PassFail == "fail" || strings.TrimSpace(row.Nonconformance) != "" {
			anyBad = true
			break
		}
	}
	if anyBad && nc == "no" {
		out = append(out, Issue{Level: "error", Form: "1", Field: "19", Message: "Field 19 must be yes when a characteristic fails or carries a nonconformance number."})
	}
	if !anyBad && nc == "yes" {
		out = append(out, Issue{Level: "warning", Form: "1", Field: "19", Message: "Field 19 is yes, but no Form 3 row is failed or tied to a nonconformance number."})
	}

	for i, row := range p.Form2 {
		n := i + 1
		if strings.TrimSpace(row.MaterialOrProcess) == "" && strings.TrimSpace(row.FunctionalTestProc) == "" {
			out = append(out, Issue{Level: "warning", Form: "2", Field: "5", Message: fmt.Sprintf("Form 2 row %d has neither a material/process nor a functional test.", n)})
			continue
		}
		if strings.TrimSpace(row.MaterialOrProcess) != "" {
			if strings.TrimSpace(row.Specification) == "" {
				out = append(out, Issue{Level: "error", Form: "2", Field: "6", Message: fmt.Sprintf("Form 2 row %d needs a specification.", n)})
			}
			switch strings.ToUpper(strings.TrimSpace(row.CustomerApproval)) {
			case "YES", "NO", "NA":
			default:
				out = append(out, Issue{Level: "error", Form: "2", Field: "9", Message: fmt.Sprintf("Form 2 row %d customer approval must be Yes, No, or NA.", n)})
			}
		}
	}

	seen := map[int]bool{}
	for _, row := range p.Form3 {
		if row.CharNo <= 0 {
			out = append(out, Issue{Level: "error", Form: "3", Field: "5", Message: "Characteristic number must be a positive integer."})
		} else if seen[row.CharNo] {
			out = append(out, Issue{Level: "error", Form: "3", Field: "5", Message: fmt.Sprintf("Characteristic %d is duplicated.", row.CharNo)})
		}
		seen[row.CharNo] = true
		if strings.TrimSpace(row.Requirement) == "" {
			out = append(out, Issue{Level: "error", Form: "3", Field: "8", Message: fmt.Sprintf("Characteristic %d has an empty requirement.", row.CharNo)})
		}
		if !designators[row.Designator] {
			out = append(out, Issue{Level: "warning", Form: "3", Field: "7", Message: fmt.Sprintf("Characteristic %d designator %q is not a standard designator.", row.CharNo, row.Designator)})
		}
		if row.PassFail == "fail" && strings.TrimSpace(row.Nonconformance) == "" {
			out = append(out, Issue{Level: "warning", Form: "3", Field: "11", Message: fmt.Sprintf("Characteristic %d is out of tolerance and has no nonconformance number.", row.CharNo)})
		}
		if strings.TrimSpace(row.Results) != "" && row.PassFail == "pending" && (row.LowerLimit != nil || row.UpperLimit != nil) {
			out = append(out, Issue{Level: "warning", Form: "3", Field: "9", Message: fmt.Sprintf("Characteristic %d result %q is not a number or an accept/reject word.", row.CharNo, row.Results)})
		}
	}
	return out
}
