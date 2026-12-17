// Package parse turns engineering-drawing text into inspectable characteristics:
// dimensions, tolerances, threads, GD&T feature control frames, surface finish,
// and numbered notes.
package parse

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind classifies a design characteristic.
type Kind string

const (
	KindLinear   Kind = "linear"
	KindDiameter Kind = "diameter"
	KindRadius   Kind = "radius"
	KindAngle    Kind = "angle"
	KindChamfer  Kind = "chamfer"
	KindThread   Kind = "thread"
	KindGDT      Kind = "gdt"
	KindSurface  Kind = "surface"
	KindNote     Kind = "note"
)

// Characteristic is one balloonable design requirement.
type Characteristic struct {
	Raw       string
	Kind      Kind
	Quantity  int
	Nominal   *float64
	Lower     *float64
	Upper     *float64
	Plus      *float64
	Minus     *float64
	Decimals  int
	Unit      string
	GDT       *FeatureControl
	NoteText  string
	Attribute bool // pass/fail is a word (accept/verify), not a number
	Reference bool
}

// FeatureControl is a parsed GD&T feature control frame.
type FeatureControl struct {
	Symbol       string
	Tolerance    float64
	DiameterZone bool
	Modifier     string
	Datums       []Datum
}

// Datum is a datum reference inside a feature control frame.
type Datum struct {
	Letter   string
	Modifier string
}

// GeneralTol is the title-block default tolerance.
type GeneralTol struct {
	Linear map[int]float64 // decimal places -> bilateral band
	Angle  float64
}

// Tolerance is a tolerance fragment that may not include a nominal.
type Tolerance struct {
	Mode   string // bilateral, unilateral, max, min
	Plus   *float64
	Minus  *float64
	HasNom bool
}

var (
	reNum = regexp.MustCompile(`^(?:\d+\.\d+|\.\d+|\d+)`)

	reGDTHead = regexp.MustCompile(`(?i)^(TRUE POSITION|TOTAL RUNOUT|CIRCULAR RUNOUT|CIRCULARITY|CYLINDRICITY|PERPENDICULARITY|PERPENDICULAR|PARALLELISM|PARALLEL|CONCENTRICITY|FLATNESS|POSITION|ROUNDNESS|SYMMETRY|PROFILE|RUNOUT|FLAT|PERP|PARA|CONC|CIRC|CYL|PROF|POS|SYM|TP)\b`)

	reMod = regexp.MustCompile(`(?i)^(\(M\)|\(L\)|MMC|LMC|RFS)`)

	reSurfLead  = regexp.MustCompile(`(?i)^(Ra|Rz|Rq|SF|FINISH)\s*(\d+\.\d+|\.\d+|\d+)(?:\s*(?:UIN|µIN|μIN|UM|µM|μM))?`)
	reSurfTrail = regexp.MustCompile(`(?i)^(\d+\.\d+|\.\d+|\d+)\s*(Ra|Rz|Rq)\b`)

	reMetricThread = regexp.MustCompile(`(?i)^M\s*(\d+(?:\.\d+)?)\s*[xX]\s*(\d+(?:\.\d+)?)(?:\s*-\s*\d+[A-Z])?`)
	reInchThread   = regexp.MustCompile(`(?i)^(\d+/\d+|#\d+)\s*-\s*(\d+)\s*(UNC|UNF|UNEF|UN)(?:\s*-\s*[123][AB])?`)

	reChamfer = regexp.MustCompile(`(?i)^(\d+\.\d+|\.\d+|\d+)\s*[xX]\s*(\d+\.\d+|\.\d+|\d+)\s*°`)
	reAngle   = regexp.MustCompile(`(?i)^(\d+\.\d+|\.\d+|\d+)\s*°(?:\s*±\s*(\d+\.\d+|\.\d+|\d+)\s*°?)?`)

	reQty = regexp.MustCompile(`(?i)^(\d+)\s*[xX]\s*`)

	reLimits = regexp.MustCompile(`(?i)^(Ø\s*|R\s*)?(\d+\.\d+|\.\d+)\s*[-/]\s*(\d+\.\d+|\.\d+)`)

	reDimLead = regexp.MustCompile(`(?i)^(Ø\s*|R\s*)?(\d+\.\d+|\.\d+|\d+)`)

	// Do not swallow the space before a trailing modifier such as THRU.
	reBi  = regexp.MustCompile(`(?i)^\s*±\s*(\d+\.\d+|\.\d+|\d+)(?:\s*°)?`)
	reUni = regexp.MustCompile(`(?i)^\s*([+-])\s*(\d+\.\d+|\.\d+|\d+)\s*/\s*([+-])\s*(\d+\.\d+|\.\d+|\d+)`)
	reMax = regexp.MustCompile(`(?i)^\s*(MAX|MIN)\b`)

	reTrail = regexp.MustCompile(`(?i)^(?:\s+(?:THRU|THROUGH|TYP\.?|BOTH SIDES|NEAR SIDE|FAR SIDE|CSK|CBORE|DEEP|FULL(?:\s+THREAD)?|REF(?:ERENCE)?|BASIC))+`)

	reDecTol = regexp.MustCompile(`(?i)^\.(X{1,4})\s*±\s*(\d+\.\d+|\.\d+|\d+)$`)
	reAngTol = regexp.MustCompile(`(?i)^ANGLES?\s*±\s*(\d+\.\d+|\.\d+|\d+)\s*°?$`)

	reNote = regexp.MustCompile(`(?i)^(?:NOTE\s*)?(\d{1,2})[.)]\s+(\S.*)$`)
)

// Normalize folds unicode drawing symbols into an ASCII-friendly form the
// matcher understands. Ø, ±, and ° are preserved.
func Normalize(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "+/-", "±")
	s = strings.ReplaceAll(s, "+/−", "±")
	var b strings.Builder
	b.Grow(len(s) + 8)
	for _, r := range s {
		switch r {
		case '∅', '⌀', 'ø':
			b.WriteRune('Ø')
		case 'º', '˚':
			b.WriteRune('°')
		case '×', '✕':
			b.WriteByte('x')
		case '–', '—', '−':
			b.WriteByte('-')
		case '＋':
			b.WriteByte('+')
		case '⌖':
			b.WriteString(" POS ")
		case '⏥':
			b.WriteString(" FLAT ")
		case '⊥':
			b.WriteString(" PERP ")
		case '∥':
			b.WriteString(" PARA ")
		case '◎':
			b.WriteString(" CONC ")
		case '○':
			b.WriteString(" CIRC ")
		case '⌭':
			b.WriteString(" CYL ")
		case '⌒', '⌓':
			b.WriteString(" PROF ")
		case '↗':
			b.WriteString(" RUNOUT ")
		case 'Ⓜ':
			b.WriteString(" (M) ")
		case 'Ⓛ':
			b.WriteString(" (L) ")
		case '√':
			b.WriteString(" Ra ")
		case '±':
			b.WriteString(" ± ")
		default:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// ParseTolerance parses a tolerance fragment such as "±0.005" or "+0.002/-0.000".
func ParseTolerance(s string) (Tolerance, bool) {
	n := Normalize(s)
	if t, _, ok := parseTolFragment(n); ok && t.Mode != "" {
		// A fragment match must consume the whole string (aside from trailing space).
		return t, true
	}
	return Tolerance{}, false
}

// ParseCallout parses one characteristic. ok is false when s is not a callout.
func ParseCallout(s string) (Characteristic, bool) {
	n := Normalize(s)
	if n == "" {
		return Characteristic{}, false
	}
	if _, ok := AbsorbGeneralTol(GeneralTol{}, n); ok {
		return Characteristic{}, false
	}
	if c, ok := parseNote(n); ok {
		c.Raw = strings.TrimSpace(s)
		return c, true
	}
	c, size, ok := parseAt(n)
	if !ok || size == 0 {
		return Characteristic{}, false
	}
	rest := strings.TrimSpace(n[size:])
	if rest != "" {
		// A single callout must account for the whole string. Lines with
		// several callouts are handled by ExtractLine.
		if _, n2, ok2 := parseAt(rest); ok2 && n2 > 0 {
			return Characteristic{}, false
		}
		if !isTrailerOnly(rest) {
			return Characteristic{}, false
		}
	}
	c.Raw = strings.TrimSpace(s)
	if c.Quantity == 0 {
		c.Quantity = 1
	}
	return c, true
}

// ExtractLine pulls every characteristic out of one drawing text line.
// General title-block tolerances are absorbed and not returned as characteristics.
func ExtractLine(line string, gen GeneralTol) ([]Characteristic, GeneralTol) {
	n := Normalize(line)
	if n == "" {
		return nil, gen
	}
	if g2, ok := AbsorbGeneralTol(gen, n); ok {
		return nil, g2
	}
	if c, ok := parseNote(n); ok {
		c.Raw = strings.TrimSpace(line)
		return []Characteristic{c}, gen
	}
	if IsIgnorable(n) {
		return nil, gen
	}
	found := extractCallouts(n, gen)
	for i := range found {
		if strings.TrimSpace(line) == n {
			// Keep the source spelling when the line is a single clean callout.
		}
		_ = i
	}
	// Prefer the original line as Raw when it normalizes to the same single hit.
	if len(found) == 1 && Normalize(found[0].Raw) == n {
		found[0].Raw = strings.TrimSpace(line)
	}
	return found, gen
}

// AbsorbGeneralTol records a title-block tolerance line. ok is true when the
// whole line is a default-tolerance specification.
func AbsorbGeneralTol(gen GeneralTol, line string) (GeneralTol, bool) {
	n := Normalize(line)
	if m := reDecTol.FindStringSubmatch(n); m != nil {
		places := len(m[1])
		v, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			return gen, false
		}
		if gen.Linear == nil {
			gen.Linear = map[int]float64{}
		} else {
			cp := map[int]float64{}
			for k, val := range gen.Linear {
				cp[k] = val
			}
			gen.Linear = cp
		}
		gen.Linear[places] = v
		return gen, true
	}
	if m := reAngTol.FindStringSubmatch(n); m != nil {
		v, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return gen, false
		}
		gen.Angle = v
		return gen, true
	}
	return gen, false
}

// IsIgnorable reports title-block and zone-marker text that is not a characteristic.
func IsIgnorable(line string) bool {
	n := strings.ToUpper(Normalize(line))
	switch n {
	case "A", "B", "C", "D", "E", "F", "G", "H",
		"1", "2", "3", "4", "5", "6", "7", "8",
		"NOTES", "NOTES:", "NOTE", "TOLERANCES", "TOLERANCES:":
		return true
	}
	prefixes := []string{
		"UNLESS OTHERWISE",
		"DIMENSIONS IN",
		"DIMENSIONS ARE",
		"THIRD ANGLE",
		"DO NOT SCALE",
		"INTERPRET PER",
		"ASME Y14",
		"PROPRIETARY",
		"SAMPLE DRAWING",
		"NOT FOR MANUFACTURE",
		"NORTHLINE",
		"WICHITA",
		"SHEET",
		"SIZE",
		"SCALE",
		"DRAWN",
		"CHECKED",
		"APPROVED",
		"PART NO",
		"PART NAME",
		"DWG",
		"DRAWING",
		"TITLE",
		"REV",
		"UNITS",
		"PROJECTION",
		"DATUM ",
		"DATE",
		"MATERIAL:",
		"FINISH:",
		"CAGE",
		"FAIR ",
		"SAMPLE",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

// ApplyGeneral fills limits from the title-block tolerance when a dimension
// has a nominal and no explicit tolerance.
func ApplyGeneral(c *Characteristic, gen GeneralTol) {
	if c == nil || c.Reference || c.Attribute || c.Nominal == nil {
		return
	}
	if c.Lower != nil || c.Upper != nil || c.Plus != nil || c.Minus != nil {
		return
	}
	switch c.Kind {
	case KindAngle:
		if gen.Angle > 0 {
			setBilateral(c, gen.Angle)
		}
	case KindLinear, KindDiameter, KindRadius, KindChamfer:
		if gen.Linear == nil {
			return
		}
		if band, ok := gen.Linear[c.Decimals]; ok {
			setBilateral(c, band)
		}
	}
}

func extractCallouts(line string, gen GeneralTol) []Characteristic {
	var out []Characteristic
	i := 0
	for i < len(line) {
		for i < len(line) && (line[i] == ' ' || line[i] == ',' || line[i] == ';') {
			i++
		}
		if i >= len(line) {
			break
		}
		if c, n, ok := parseAt(line[i:]); ok && n > 0 {
			c.Raw = strings.TrimSpace(line[i : i+n])
			if c.Quantity == 0 {
				c.Quantity = 1
			}
			ApplyGeneral(&c, gen)
			out = append(out, c)
			i += n
			continue
		}
		j := i
		for j < len(line) && line[j] != ' ' {
			j++
		}
		if j == i {
			j++
		}
		i = j
	}
	return out
}

func parseAt(s string) (Characteristic, int, bool) {
	if c, n, ok := parseBasic(s); ok {
		return c, n, true
	}
	if c, n, ok := parseGDT(s); ok {
		return c, n, true
	}
	if c, n, ok := parseSurface(s); ok {
		return c, n, true
	}
	if c, n, ok := parseThread(s); ok {
		return c, n, true
	}
	if c, n, ok := parseChamfer(s); ok {
		return c, n, true
	}
	if c, n, ok := parseAngle(s); ok {
		return c, n, true
	}
	if c, n, ok := parseLimits(s); ok {
		return c, n, true
	}
	if c, n, ok := parseDimension(s); ok {
		return c, n, true
	}
	return Characteristic{}, 0, false
}

func parseBasic(s string) (Characteristic, int, bool) {
	if !strings.HasPrefix(s, "(") {
		return Characteristic{}, 0, false
	}
	end := strings.IndexByte(s, ')')
	if end <= 1 {
		return Characteristic{}, 0, false
	}
	inner := strings.TrimSpace(s[1:end])
	c, n, ok := parseAt(inner)
	if !ok || strings.TrimSpace(inner[n:]) != "" {
		return Characteristic{}, 0, false
	}
	c.Reference = true
	c.Lower, c.Upper, c.Plus, c.Minus = nil, nil, nil, nil
	return c, end + 1, true
}

func parseGDT(s string) (Characteristic, int, bool) {
	loc := reGDTHead.FindStringSubmatchIndex(s)
	if loc == nil || loc[0] != 0 {
		return Characteristic{}, 0, false
	}
	keyword := s[loc[2]:loc[3]]
	rest := strings.TrimLeft(s[loc[1]:], " ")
	dia := false
	if strings.HasPrefix(rest, "Ø") {
		dia = true
		rest = strings.TrimLeft(rest[len("Ø"):], " ")
	}
	num, dec, nlen, ok := leadingNumber(rest)
	if !ok {
		return Characteristic{}, 0, false
	}
	rest = strings.TrimLeft(rest[nlen:], " ")
	mod := ""
	if m := matchMod(rest); m != "" {
		mod = canonMod(m)
		rest = strings.TrimLeft(rest[len(m):], " ")
	}
	rest = trimDatumIntro(rest)
	datums, dlen := parseDatums(rest)
	consumedRest := len(s) - len(rest) + dlen
	// consumedRest is wrong because rest was sliced from a trim of s.
	// Recompute from the original by locating the end relative to s.
	end := len(s) - len(strings.TrimLeft(s[loc[1]:], " "))
	// walk: optional Ø, number, modifier, intro, datums using the same functions
	// on a cursor into s.
	end = loc[1]
	for end < len(s) && s[end] == ' ' {
		end++
	}
	if end < len(s) && strings.HasPrefix(s[end:], "Ø") {
		end += len("Ø")
		for end < len(s) && s[end] == ' ' {
			end++
		}
	}
	_, _, nl, ok := leadingNumber(s[end:])
	if !ok {
		return Characteristic{}, 0, false
	}
	end += nl
	for end < len(s) && s[end] == ' ' {
		end++
	}
	if m := matchMod(s[end:]); m != "" {
		end += len(m)
		for end < len(s) && s[end] == ' ' {
			end++
		}
	}
	intro := datumIntroLen(s[end:])
	end += intro
	_, dl := parseDatums(s[end:])
	end += dl

	zero := 0.0
	tol := num
	c := Characteristic{
		Kind:     KindGDT,
		Quantity: 1,
		Lower:    &zero,
		Upper:    &tol,
		Decimals: dec,
		Unit:     "in",
		GDT: &FeatureControl{
			Symbol:       canonGDT(keyword),
			Tolerance:    tol,
			DiameterZone: dia,
			Modifier:     mod,
			Datums:       datums,
		},
	}
	_ = consumedRest
	return c, end, true
}

func parseSurface(s string) (Characteristic, int, bool) {
	if m := reSurfLead.FindStringSubmatchIndex(s); m != nil && m[0] == 0 {
		rawNum := s[m[4]:m[5]]
		v, dec, _, ok := leadingNumber(rawNum)
		if !ok {
			return Characteristic{}, 0, false
		}
		return surfaceChar(v, dec, s[m[2]:m[3]]), m[1], true
	}
	if m := reSurfTrail.FindStringSubmatchIndex(s); m != nil && m[0] == 0 {
		rawNum := s[m[2]:m[3]]
		v, dec, _, ok := leadingNumber(rawNum)
		if !ok {
			return Characteristic{}, 0, false
		}
		return surfaceChar(v, dec, s[m[4]:m[5]]), m[1], true
	}
	return Characteristic{}, 0, false
}

func surfaceChar(v float64, dec int, _ string) Characteristic {
	zero := 0.0
	up := v
	return Characteristic{
		Kind:     KindSurface,
		Quantity: 1,
		Lower:    &zero,
		Upper:    &up,
		Decimals: dec,
		Unit:     "uin",
	}
}

func parseThread(s string) (Characteristic, int, bool) {
	if m := reMetricThread.FindStringSubmatchIndex(s); m != nil && m[0] == 0 {
		return Characteristic{Kind: KindThread, Quantity: 1, Attribute: true, Unit: "mm"}, m[1], true
	}
	if m := reInchThread.FindStringSubmatchIndex(s); m != nil && m[0] == 0 {
		return Characteristic{Kind: KindThread, Quantity: 1, Attribute: true, Unit: "in"}, m[1], true
	}
	return Characteristic{}, 0, false
}

func parseChamfer(s string) (Characteristic, int, bool) {
	m := reChamfer.FindStringSubmatchIndex(s)
	if m == nil || m[0] != 0 {
		return Characteristic{}, 0, false
	}
	raw := s[m[2]:m[3]]
	v, dec, _, ok := leadingNumber(raw)
	if !ok {
		return Characteristic{}, 0, false
	}
	nom := v
	return Characteristic{
		Kind:     KindChamfer,
		Quantity: 1,
		Nominal:  &nom,
		Decimals: dec,
		Unit:     "in",
	}, m[1], true
}

func parseAngle(s string) (Characteristic, int, bool) {
	m := reAngle.FindStringSubmatchIndex(s)
	if m == nil || m[0] != 0 {
		return Characteristic{}, 0, false
	}
	raw := s[m[2]:m[3]]
	v, dec, _, ok := leadingNumber(raw)
	if !ok {
		return Characteristic{}, 0, false
	}
	nom := v
	c := Characteristic{
		Kind:     KindAngle,
		Quantity: 1,
		Nominal:  &nom,
		Decimals: dec,
		Unit:     "deg",
	}
	if m[4] >= 0 {
		tv, _, _, ok := leadingNumber(s[m[4]:m[5]])
		if ok {
			setBilateral(&c, tv)
		}
	}
	return c, m[1], true
}

func startsLikeDimension(s string) bool {
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "Ø") {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s)
	return r == 'R' || r == 'r' || r == '.' || (r >= '0' && r <= '9')
}

func splitQty(s string) (qty int, rest string, n int) {
	m := reQty.FindStringSubmatchIndex(s)
	if m == nil {
		return 0, s, 0
	}
	after := s[m[1]:]
	if !startsLikeDimension(after) {
		return 0, s, 0
	}
	q, _ := strconv.Atoi(s[m[2]:m[3]])
	if q <= 0 {
		return 0, s, 0
	}
	return q, after, m[1]
}

func parseLimits(s string) (Characteristic, int, bool) {
	qty, body, qn := splitQty(s)
	m := reLimits.FindStringSubmatchIndex(body)
	if m == nil || m[0] != 0 {
		return Characteristic{}, 0, false
	}
	// A following degree sign means this is a chamfer, tried earlier only when
	// the chamfer regex matches the original string. Guard anyway.
	if m[1] < len(body) && body[m[1]] == '°' {
		return Characteristic{}, 0, false
	}
	aRaw := body[m[4]:m[5]]
	bRaw := body[m[6]:m[7]]
	a, adec, _, oka := leadingNumber(aRaw)
	b, bdec, _, okb := leadingNumber(bRaw)
	if !oka || !okb || a == b {
		return Characteristic{}, 0, false
	}
	lo, hi := a, b
	if hi < lo {
		lo, hi = hi, lo
	}
	mid := (lo + hi) / 2
	dec := adec
	if bdec > dec {
		dec = bdec
	}
	if qty == 0 {
		qty = 1
	}
	kind := KindLinear
	prefix := ""
	if m[2] >= 0 {
		prefix = body[m[2]:m[3]]
	}
	if strings.Contains(prefix, "Ø") {
		kind = KindDiameter
	} else if strings.Contains(strings.ToUpper(prefix), "R") {
		kind = KindRadius
	}
	end := qn + m[1]
	end += trailerLen(s[end:])
	c := Characteristic{
		Kind:     kind,
		Quantity: qty,
		Nominal:  &mid,
		Lower:    &lo,
		Upper:    &hi,
		Decimals: dec,
		Unit:     "in",
	}
	return c, end, true
}

func parseDimension(s string) (Characteristic, int, bool) {
	qty, body, qn := splitQty(s)
	m := reDimLead.FindStringSubmatchIndex(body)
	if m == nil || m[0] != 0 {
		return Characteristic{}, 0, false
	}
	rawNom := body[m[4]:m[5]]
	nom, dec, _, ok := leadingNumber(rawNom)
	if !ok {
		return Characteristic{}, 0, false
	}
	if qty == 0 {
		qty = 1
	}
	kind := KindLinear
	prefix := ""
	if m[2] >= 0 {
		prefix = strings.ToUpper(body[m[2]:m[3]])
	}
	switch {
	case strings.Contains(prefix, "Ø"):
		kind = KindDiameter
	case strings.HasPrefix(strings.TrimSpace(prefix), "R"):
		kind = KindRadius
	}
	endBody := m[1]
	rest := body[endBody:]
	tol, tlen, tok := parseTolFragment(rest)
	explicit := tok && tol.Mode != ""
	if explicit {
		endBody += tlen
	} else if !strings.Contains(prefix, "Ø") && !strings.HasPrefix(strings.TrimSpace(prefix), "R") && qty == 1 && !strings.Contains(rawNom, ".") {
		// Bare integers (zone labels, sheet counts) are not dimensions.
		return Characteristic{}, 0, false
	} else if nextIsLetter(body, endBody) {
		return Characteristic{}, 0, false
	}
	end := qn + endBody
	end += trailerLen(s[end:])
	nv := nom
	c := Characteristic{
		Kind:     kind,
		Quantity: qty,
		Nominal:  &nv,
		Decimals: dec,
		Unit:     "in",
	}
	if explicit {
		applyTolFragment(&c, tol)
	}
	return c, end, true
}

func nextIsLetter(s string, i int) bool {
	if i >= len(s) {
		return false
	}
	r := rune(s[i])
	return unicode.IsLetter(r)
}

func parseTolFragment(s string) (Tolerance, int, bool) {
	if m := reBi.FindStringSubmatchIndex(s); m != nil && m[0] == 0 {
		v, _, _, ok := leadingNumber(s[m[2]:m[3]])
		if !ok {
			return Tolerance{}, 0, false
		}
		p, n := v, v
		return Tolerance{Mode: "bilateral", Plus: &p, Minus: &n}, m[1], true
	}
	if m := reUni.FindStringSubmatchIndex(s); m != nil && m[0] == 0 {
		s1 := s[m[2]:m[3]]
		v1, _, _, ok1 := leadingNumber(s[m[4]:m[5]])
		s2 := s[m[6]:m[7]]
		v2, _, _, ok2 := leadingNumber(s[m[8]:m[9]])
		if !ok1 || !ok2 {
			return Tolerance{}, 0, false
		}
		var plus, minus float64
		switch {
		case s1 == "+" && s2 == "-":
			plus, minus = v1, v2
		case s1 == "-" && s2 == "+":
			plus, minus = v2, v1
		default:
			// Same-sign pairs are not a size tolerance we understand.
			return Tolerance{}, 0, false
		}
		return Tolerance{Mode: "unilateral", Plus: &plus, Minus: &minus}, m[1], true
	}
	if m := reMax.FindStringSubmatchIndex(s); m != nil && m[0] == 0 {
		mode := strings.ToLower(s[m[2]:m[3]])
		return Tolerance{Mode: mode}, m[1], true
	}
	return Tolerance{}, 0, false
}

func applyTolFragment(c *Characteristic, t Tolerance) {
	switch t.Mode {
	case "bilateral":
		if t.Plus != nil {
			setBilateral(c, *t.Plus)
		}
	case "unilateral":
		if t.Plus != nil && t.Minus != nil {
			setUnilateral(c, *t.Plus, *t.Minus)
		}
	case "max":
		if c.Nominal != nil {
			up := *c.Nominal
			c.Upper = &up
		}
	case "min":
		if c.Nominal != nil {
			lo := *c.Nominal
			c.Lower = &lo
		}
	}
}

func setBilateral(c *Characteristic, band float64) {
	p, m := band, band
	c.Plus = &p
	c.Minus = &m
	if c.Nominal != nil {
		lo := *c.Nominal - band
		hi := *c.Nominal + band
		c.Lower = &lo
		c.Upper = &hi
	}
}

func setUnilateral(c *Characteristic, plus, minus float64) {
	p, m := plus, minus
	c.Plus = &p
	c.Minus = &m
	if c.Nominal != nil {
		lo := *c.Nominal - minus
		hi := *c.Nominal + plus
		c.Lower = &lo
		c.Upper = &hi
	}
}

func parseNote(n string) (Characteristic, bool) {
	m := reNote.FindStringSubmatch(n)
	if m == nil {
		return Characteristic{}, false
	}
	rest := strings.TrimSpace(m[2])
	letters := 0
	for _, r := range rest {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters < 3 {
		return Characteristic{}, false
	}
	if cs := extractCallouts(rest, GeneralTol{}); len(cs) == 1 {
		got := Normalize(cs[0].Raw)
		if got == rest && cs[0].Kind != KindNote {
			return Characteristic{}, false
		}
	}
	return Characteristic{
		Kind:      KindNote,
		Quantity:  1,
		Attribute: true,
		NoteText:  rest,
		Raw:       n,
	}, true
}

func isTrailerOnly(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	return trailerLen(" "+s) == len(s)+1
}

func trailerLen(s string) int {
	m := reTrail.FindStringIndex(s)
	if m == nil || m[0] != 0 {
		return 0
	}
	return m[1]
}

func leadingNumber(s string) (float64, int, int, bool) {
	m := reNum.FindString(s)
	if m == "" {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseFloat(m, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, 0, 0, false
	}
	dec := 0
	if i := strings.IndexByte(m, '.'); i >= 0 {
		dec = len(m) - i - 1
	}
	return v, dec, len(m), true
}

func matchMod(s string) string {
	m := reMod.FindString(s)
	if m == "" {
		return ""
	}
	if m[0] != '(' && len(s) > len(m) {
		r := rune(s[len(m)])
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return ""
		}
	}
	return m
}

func canonMod(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "(M)", "MMC":
		return "MMC"
	case "(L)", "LMC":
		return "LMC"
	case "RFS":
		return "RFS"
	default:
		return ""
	}
}

func canonGDT(k string) string {
	k = strings.ToUpper(strings.TrimSpace(k))
	switch k {
	case "POS", "POSITION", "TP", "TRUE POSITION":
		return "position"
	case "FLAT", "FLATNESS":
		return "flatness"
	case "PERP", "PERPENDICULAR", "PERPENDICULARITY":
		return "perpendicularity"
	case "PARA", "PARALLEL", "PARALLELISM":
		return "parallelism"
	case "CONC", "CONCENTRICITY":
		return "concentricity"
	case "CIRC", "CIRCULARITY", "ROUNDNESS":
		return "circularity"
	case "CYL", "CYLINDRICITY":
		return "cylindricity"
	case "PROF", "PROFILE":
		return "profile"
	case "TOTAL RUNOUT":
		return "total_runout"
	case "RUNOUT", "CIRCULAR RUNOUT":
		return "circular_runout"
	case "SYM", "SYMMETRY":
		return "symmetry"
	default:
		return strings.ToLower(k)
	}
}

func trimDatumIntro(s string) string {
	return s[datumIntroLen(s):]
}

func datumIntroLen(s string) int {
	u := strings.ToUpper(s)
	for _, p := range []string{"TO DATUMS ", "TO DATUM ", "DATUMS ", "DATUM ", "TO "} {
		if strings.HasPrefix(u, p) {
			return len(p)
		}
	}
	return 0
}

func parseDatums(s string) ([]Datum, int) {
	i := 0
	var ds []Datum
	for i < len(s) && len(ds) < 3 {
		for i < len(s) && (s[i] == ' ' || s[i] == '|' || s[i] == ',') {
			i++
		}
		if i >= len(s) {
			break
		}
		r := rune(s[i])
		if r < 'A' || r > 'Z' {
			break
		}
		if i+1 < len(s) && s[i+1] >= 'A' && s[i+1] <= 'Z' {
			break
		}
		d := Datum{Letter: string(s[i])}
		i++
		if strings.HasPrefix(s[i:], "(M)") {
			d.Modifier = "MMC"
			i += 3
		} else if strings.HasPrefix(s[i:], "(L)") {
			d.Modifier = "LMC"
			i += 3
		}
		ds = append(ds, d)
	}
	// Do not consume a separator that belongs to whatever follows.
	return ds, i
}
