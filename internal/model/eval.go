package model

import (
	"strconv"
	"strings"
	"unicode"
)

// Evaluate sets PassFail from the measured result and the limits.
// Empty results stay pending. Limits are inclusive.
func Evaluate(row *Form3Row) {
	if row == nil {
		return
	}
	if row.Reference {
		row.PassFail = "na"
		return
	}
	res := strings.TrimSpace(row.Results)
	if res == "" {
		row.PassFail = "pending"
		return
	}
	hasLimits := row.LowerLimit != nil || row.UpperLimit != nil
	if v, ok := ParseMeasured(res); ok && hasLimits {
		const eps = 1e-6
		if row.LowerLimit != nil && v < *row.LowerLimit-eps {
			row.PassFail = "fail"
			return
		}
		if row.UpperLimit != nil && v > *row.UpperLimit+eps {
			row.PassFail = "fail"
			return
		}
		row.PassFail = "pass"
		return
	}
	row.PassFail = attributeStatus(res)
}

// ParseMeasured reads a leading number, ignoring a diameter or radius prefix.
func ParseMeasured(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimLeftFunc(s, func(r rune) bool {
		return r == 'Ø' || r == '⌀' || r == '∅' || r == 'R' || r == 'r' || unicode.IsSpace(r)
	})
	if s == "" {
		return 0, false
	}
	i := 0
	if s[0] == '+' || s[0] == '-' {
		i++
	}
	start := i
	dot := false
	for i < len(s) {
		c := s[i]
		if c >= '0' && c <= '9' {
			i++
			continue
		}
		if c == '.' && !dot {
			dot = true
			i++
			continue
		}
		break
	}
	if i == start || (dot && i == start+1) {
		return 0, false
	}
	v, err := strconv.ParseFloat(s[:i], 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func attributeStatus(res string) string {
	s := strings.ToLower(strings.TrimSpace(res))
	s = strings.Trim(s, ". ")
	switch s {
	case "pass", "passed", "accept", "accepted", "ok", "verified", "verify",
		"complies", "compliant", "yes", "sat", "satisfactory", "good", "go", "conforms":
		return "pass"
	case "fail", "failed", "reject", "rejected", "no", "nogo", "no-go",
		"nonconforming", "unsat", "bad", "oot", "out of tolerance":
		return "fail"
	default:
		return "pending"
	}
}
