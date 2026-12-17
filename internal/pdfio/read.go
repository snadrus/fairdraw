package pdfio

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Span is a text run in PDF user space (points, y up, baseline origin).
type Span struct {
	Text      string
	X, Y      float64
	Size      float64
	Width     float64
	PageW     float64
	PageH     float64
	PageIndex int
}

// PageText is the extracted text of one page.
type PageText struct {
	Width, Height float64
	Spans         []Span
}

type kind int

const (
	kNull kind = iota
	kBool
	kNum
	kStr
	kName
	kRef
	kArray
	kDict
	kStream
)

// Object is a PDF object. Stream bytes are decoded when Kind is kStream.
type Object struct {
	Kind   kind
	Bool   bool
	Num    float64
	Str    string
	Name   string
	N, G   int
	Array  []Object
	Dict   map[string]Object
	Stream []byte
}

type pdfFile struct {
	b     []byte
	xref  map[int]int
	root  int
	size  int
	cache map[int]Object
}

// ExtractText pulls WinAnsi text runs with positions from a classic-xref PDF.
func ExtractText(data []byte) ([]PageText, error) {
	f, err := openPDF(data)
	if err != nil {
		return nil, err
	}
	root, err := f.resolve(Object{Kind: kRef, N: f.root})
	if err != nil {
		return nil, err
	}
	pages, err := f.walkPages(root.Dict["Pages"])
	if err != nil {
		return nil, err
	}
	out := make([]PageText, 0, len(pages))
	for i, pg := range pages {
		box, err := f.mediaBox(pg)
		if err != nil {
			return nil, err
		}
		w := box[2] - box[0]
		h := box[3] - box[1]
		streams, err := f.contentStreams(pg)
		if err != nil {
			return nil, err
		}
		var spans []Span
		for _, s := range streams {
			spans = append(spans, interpret(s, w, h, i)...)
		}
		out = append(out, PageText{Width: w, Height: h, Spans: spans})
	}
	return out, nil
}

func openPDF(data []byte) (*pdfFile, error) {
	f := &pdfFile{b: data, xref: map[int]int{}, cache: map[int]Object{}}
	start := bytes.LastIndex(data, []byte("startxref"))
	if start < 0 {
		return nil, fmt.Errorf("pdf: missing startxref")
	}
	p := parser{b: data, i: start + len("startxref")}
	p.skip()
	off, ok := p.number()
	if !ok {
		return nil, fmt.Errorf("pdf: bad startxref offset")
	}
	seen := map[int]bool{}
	if err := f.readXref(int(off), seen); err != nil {
		return nil, err
	}
	if f.root == 0 {
		return nil, fmt.Errorf("pdf: trailer missing Root")
	}
	return f, nil
}

// readXref loads one classic xref table and, via /Prev, the tables it
// supersedes. Newer entries override older ones.
func (f *pdfFile) readXref(at int, seen map[int]bool) error {
	if at < 0 || at >= len(f.b) {
		return fmt.Errorf("pdf: startxref out of range")
	}
	if seen[at] {
		return nil
	}
	seen[at] = true
	if !bytes.HasPrefix(bytes.TrimLeft(f.b[at:], " \t\r\n"), []byte("xref")) {
		return fmt.Errorf("pdf: xref streams are not supported")
	}
	p := parser{b: f.b, i: at}
	p.skip()
	if !p.consumeWord("xref") {
		return fmt.Errorf("pdf: expected xref")
	}
	entries := map[int]int{}
	for {
		p.skip()
		if p.consumeWord("trailer") {
			break
		}
		startNum, ok1 := p.intToken()
		count, ok2 := p.intToken()
		if !ok1 || !ok2 {
			return fmt.Errorf("pdf: bad xref subsection")
		}
		for n := 0; n < count; n++ {
			p.skip()
			if p.i+18 > len(p.b) {
				return fmt.Errorf("pdf: truncated xref")
			}
			line := string(p.b[p.i : p.i+18])
			p.i += 18
			if p.i < len(p.b) && (p.b[p.i] == ' ' || p.b[p.i] == '\r') {
				p.i++
			}
			if p.i < len(p.b) && p.b[p.i] == '\n' {
				p.i++
			} else if p.i < len(p.b) && p.b[p.i] == '\r' {
				p.i++
			}
			if len(line) < 18 || line[17] != 'n' {
				continue
			}
			pos, err := strconv.Atoi(strings.TrimSpace(line[:10]))
			if err != nil {
				return err
			}
			entries[startNum+n] = pos
		}
	}
	trailer := p.value()
	if trailer.Kind != kDict {
		return fmt.Errorf("pdf: trailer is not a dict")
	}
	if prev, ok := trailer.Dict["Prev"]; ok && prev.Kind == kNum {
		if err := f.readXref(int(prev.Num), seen); err != nil {
			return err
		}
	}
	for n, pos := range entries {
		f.xref[n] = pos
	}
	if root, ok := trailer.Dict["Root"]; ok && root.Kind == kRef {
		f.root = root.N
	}
	if sz, ok := trailer.Dict["Size"]; ok && sz.Kind == kNum {
		f.size = int(sz.Num)
	}
	return nil
}

func (f *pdfFile) load(n int) (Object, error) {
	if o, ok := f.cache[n]; ok {
		return o, nil
	}
	off, ok := f.xref[n]
	if !ok {
		return Object{}, fmt.Errorf("pdf: object %d not in xref", n)
	}
	p := parser{b: f.b, i: off}
	p.skip()
	objN, ok1 := p.intToken()
	gen, ok2 := p.intToken()
	if !ok1 || !ok2 || objN != n || !p.consumeWord("obj") {
		return Object{}, fmt.Errorf("pdf: bad object header at %d", off)
	}
	_ = gen
	val := p.value()
	p.skip()
	if p.consumeWord("stream") {
		if p.i < len(p.b) && p.b[p.i] == '\r' {
			p.i++
		}
		if p.i < len(p.b) && p.b[p.i] == '\n' {
			p.i++
		}
		length, err := f.streamLen(val)
		if err != nil {
			return Object{}, err
		}
		if p.i+length > len(p.b) {
			return Object{}, fmt.Errorf("pdf: stream overruns file")
		}
		raw := f.b[p.i : p.i+length]
		decoded, err := decodeStream(val, raw)
		if err != nil {
			return Object{}, err
		}
		val.Kind = kStream
		val.Stream = decoded
		if val.Dict == nil {
			val.Dict = map[string]Object{}
		}
	}
	f.cache[n] = val
	return val, nil
}

func (f *pdfFile) resolve(o Object) (Object, error) {
	if o.Kind != kRef {
		return o, nil
	}
	return f.load(o.N)
}

func (f *pdfFile) streamLen(o Object) (int, error) {
	if o.Kind != kDict && o.Kind != kStream {
		return 0, fmt.Errorf("pdf: stream without dict")
	}
	L, ok := o.Dict["Length"]
	if !ok {
		return 0, fmt.Errorf("pdf: stream missing Length")
	}
	if L.Kind == kRef {
		var err error
		L, err = f.load(L.N)
		if err != nil {
			return 0, err
		}
	}
	if L.Kind != kNum {
		return 0, fmt.Errorf("pdf: bad Length")
	}
	return int(L.Num), nil
}

func decodeStream(dict Object, raw []byte) ([]byte, error) {
	filter := ""
	if dict.Dict != nil {
		if fl, ok := dict.Dict["Filter"]; ok {
			switch fl.Kind {
			case kName:
				filter = fl.Name
			case kArray:
				if len(fl.Array) == 1 && fl.Array[0].Kind == kName {
					filter = fl.Array[0].Name
				} else if len(fl.Array) > 1 {
					return nil, fmt.Errorf("pdf: multi-filter streams are not supported")
				}
			}
		}
	}
	switch filter {
	case "", "None":
		return append([]byte(nil), raw...), nil
	case "FlateDecode":
		out, err := zlibUnwrap(raw)
		if err != nil {
			return nil, fmt.Errorf("pdf: flate: %w", err)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("pdf: unsupported filter %s", filter)
	}
}

func (f *pdfFile) walkPages(node Object) ([]Object, error) {
	n, err := f.resolve(node)
	if err != nil {
		return nil, err
	}
	if n.Kind != kDict && n.Kind != kStream {
		return nil, fmt.Errorf("pdf: pages node is not a dict")
	}
	typ := ""
	if t, ok := n.Dict["Type"]; ok && t.Kind == kName {
		typ = t.Name
	}
	if typ == "Page" {
		return []Object{n}, nil
	}
	kids, ok := n.Dict["Kids"]
	if !ok || kids.Kind != kArray {
		return nil, fmt.Errorf("pdf: pages node missing Kids")
	}
	var out []Object
	for _, k := range kids.Array {
		sub, err := f.walkPages(k)
		if err != nil {
			return nil, err
		}
		out = append(out, sub...)
	}
	return out, nil
}

func (f *pdfFile) mediaBox(page Object) ([4]float64, error) {
	cur := page
	for {
		if mb, ok := cur.Dict["MediaBox"]; ok {
			box, err := f.asRect(mb)
			if err != nil {
				return [4]float64{}, err
			}
			return box, nil
		}
		parent, ok := cur.Dict["Parent"]
		if !ok {
			break
		}
		var err error
		cur, err = f.resolve(parent)
		if err != nil {
			return [4]float64{}, err
		}
	}
	return [4]float64{}, fmt.Errorf("pdf: page missing MediaBox")
}

func (f *pdfFile) asRect(o Object) ([4]float64, error) {
	var err error
	o, err = f.resolve(o)
	if err != nil {
		return [4]float64{}, err
	}
	if o.Kind != kArray || len(o.Array) != 4 {
		return [4]float64{}, fmt.Errorf("pdf: bad rectangle")
	}
	var r [4]float64
	for i := 0; i < 4; i++ {
		if o.Array[i].Kind != kNum {
			return [4]float64{}, fmt.Errorf("pdf: bad rectangle number")
		}
		r[i] = o.Array[i].Num
	}
	return r, nil
}

func (f *pdfFile) contentStreams(page Object) ([][]byte, error) {
	c, ok := page.Dict["Contents"]
	if !ok {
		return nil, nil
	}
	var refs []Object
	switch c.Kind {
	case kRef:
		refs = []Object{c}
	case kArray:
		refs = c.Array
	default:
		return nil, fmt.Errorf("pdf: bad Contents")
	}
	var out [][]byte
	for _, r := range refs {
		obj, err := f.resolve(r)
		if err != nil {
			return nil, err
		}
		if obj.Kind == kStream {
			out = append(out, obj.Stream)
			continue
		}
		return nil, fmt.Errorf("pdf: content is not a stream")
	}
	return out, nil
}

type parser struct {
	b []byte
	i int
}

func (p *parser) skip() {
	for p.i < len(p.b) {
		c := p.b[p.i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == 0 {
			p.i++
			continue
		}
		if c == '%' {
			for p.i < len(p.b) && p.b[p.i] != '\n' && p.b[p.i] != '\r' {
				p.i++
			}
			continue
		}
		return
	}
}

func (p *parser) consumeWord(w string) bool {
	p.skip()
	if p.i+len(w) > len(p.b) || string(p.b[p.i:p.i+len(w)]) != w {
		return false
	}
	if p.i+len(w) < len(p.b) && isReg(p.b[p.i+len(w)]) {
		return false
	}
	p.i += len(w)
	return true
}

func isReg(c byte) bool {
	return c > 32 && c != '(' && c != ')' && c != '<' && c != '>' && c != '[' && c != ']' && c != '{' && c != '}' && c != '/' && c != '%'
}

func (p *parser) intToken() (int, bool) {
	p.skip()
	start := p.i
	if p.i < len(p.b) && (p.b[p.i] == '+' || p.b[p.i] == '-') {
		p.i++
	}
	n := 0
	for p.i < len(p.b) && p.b[p.i] >= '0' && p.b[p.i] <= '9' {
		p.i++
		n++
	}
	if n == 0 {
		p.i = start
		return 0, false
	}
	// Don't consume a real number.
	if p.i < len(p.b) && (p.b[p.i] == '.' || p.b[p.i] == 'e' || p.b[p.i] == 'E') {
		p.i = start
		return 0, false
	}
	v, err := strconv.Atoi(string(p.b[start:p.i]))
	if err != nil {
		p.i = start
		return 0, false
	}
	return v, true
}

func (p *parser) number() (float64, bool) {
	p.skip()
	start := p.i
	if p.i < len(p.b) && (p.b[p.i] == '+' || p.b[p.i] == '-') {
		p.i++
	}
	digits := 0
	for p.i < len(p.b) && p.b[p.i] >= '0' && p.b[p.i] <= '9' {
		p.i++
		digits++
	}
	if p.i < len(p.b) && p.b[p.i] == '.' {
		p.i++
		for p.i < len(p.b) && p.b[p.i] >= '0' && p.b[p.i] <= '9' {
			p.i++
			digits++
		}
	}
	if digits == 0 {
		p.i = start
		return 0, false
	}
	v, err := strconv.ParseFloat(string(p.b[start:p.i]), 64)
	if err != nil {
		p.i = start
		return 0, false
	}
	return v, true
}

func (p *parser) value() Object {
	p.skip()
	if p.i >= len(p.b) {
		return Object{}
	}
	switch p.b[p.i] {
	case '/':
		return Object{Kind: kName, Name: p.name()}
	case '(':
		return Object{Kind: kStr, Str: p.literal()}
	case '[':
		return p.array()
	case '<':
		if p.i+1 < len(p.b) && p.b[p.i+1] == '<' {
			return p.dict()
		}
		return Object{Kind: kStr, Str: p.hexString()}
	default:
		if p.consumeWord("true") {
			return Object{Kind: kBool, Bool: true}
		}
		if p.consumeWord("false") {
			return Object{Kind: kBool, Bool: false}
		}
		if p.consumeWord("null") {
			return Object{Kind: kNull}
		}
		save := p.i
		if n1, ok := p.number(); ok {
			save2 := p.i
			if n2, ok2 := p.intToken(); ok2 {
				if p.consumeWord("R") {
					return Object{Kind: kRef, N: int(n1), G: n2}
				}
			}
			p.i = save2
			return Object{Kind: kNum, Num: n1}
		}
		p.i = save
		return Object{}
	}
}

func (p *parser) name() string {
	p.i++ // slash
	start := p.i
	var b strings.Builder
	for p.i < len(p.b) && isReg(p.b[p.i]) && p.b[p.i] != '#' {
		// names end at delimiters; isReg covers that
		if p.b[p.i] == '#' && p.i+2 < len(p.b) {
			break
		}
		p.i++
	}
	b.Write(p.b[start:p.i])
	for p.i < len(p.b) && p.b[p.i] == '#' && p.i+2 < len(p.b) {
		h, err := strconv.ParseUint(string(p.b[p.i+1:p.i+3]), 16, 8)
		if err != nil {
			break
		}
		b.WriteByte(byte(h))
		p.i += 3
		start = p.i
		for p.i < len(p.b) && isReg(p.b[p.i]) && p.b[p.i] != '#' {
			p.i++
		}
		b.Write(p.b[start:p.i])
	}
	return b.String()
}

func (p *parser) literal() string {
	p.i++ // (
	var raw []byte
	depth := 1
	for p.i < len(p.b) && depth > 0 {
		c := p.b[p.i]
		p.i++
		if c == '\\' {
			if p.i >= len(p.b) {
				break
			}
			e := p.b[p.i]
			p.i++
			switch e {
			case 'n':
				raw = append(raw, '\n')
			case 'r':
				raw = append(raw, '\r')
			case 't':
				raw = append(raw, '\t')
			case 'b':
				raw = append(raw, '\b')
			case 'f':
				raw = append(raw, '\f')
			case '(', ')', '\\':
				raw = append(raw, e)
			case '\n':
			case '\r':
				if p.i < len(p.b) && p.b[p.i] == '\n' {
					p.i++
				}
			default:
				if e >= '0' && e <= '7' {
					oct := int(e - '0')
					count := 1
					for count < 3 && p.i < len(p.b) && p.b[p.i] >= '0' && p.b[p.i] <= '7' {
						oct = oct*8 + int(p.b[p.i]-'0')
						p.i++
						count++
					}
					raw = append(raw, byte(oct))
				} else {
					raw = append(raw, e)
				}
			}
			continue
		}
		if c == '(' {
			depth++
			raw = append(raw, c)
			continue
		}
		if c == ')' {
			depth--
			if depth == 0 {
				break
			}
			raw = append(raw, c)
			continue
		}
		raw = append(raw, c)
	}
	return decodeWinAnsi(raw)
}

func (p *parser) hexString() string {
	p.i++ // <
	var hex []byte
	for p.i < len(p.b) && p.b[p.i] != '>' {
		c := p.b[p.i]
		p.i++
		if c == ' ' || c == '\n' || c == '\r' || c == '\t' {
			continue
		}
		hex = append(hex, c)
	}
	if p.i < len(p.b) && p.b[p.i] == '>' {
		p.i++
	}
	if len(hex)%2 == 1 {
		hex = append(hex, '0')
	}
	raw := make([]byte, len(hex)/2)
	for i := 0; i < len(raw); i++ {
		v, _ := strconv.ParseUint(string(hex[i*2:i*2+2]), 16, 8)
		raw[i] = byte(v)
	}
	return decodeWinAnsi(raw)
}

func (p *parser) array() Object {
	p.i++ // [
	var arr []Object
	for {
		p.skip()
		if p.i >= len(p.b) {
			break
		}
		if p.b[p.i] == ']' {
			p.i++
			break
		}
		arr = append(arr, p.value())
	}
	return Object{Kind: kArray, Array: arr}
}

func (p *parser) dict() Object {
	p.i += 2 // <<
	d := map[string]Object{}
	for {
		p.skip()
		if p.i >= len(p.b) {
			break
		}
		if p.i+1 < len(p.b) && p.b[p.i] == '>' && p.b[p.i+1] == '>' {
			p.i += 2
			break
		}
		if p.b[p.i] != '/' {
			break
		}
		k := p.name()
		d[k] = p.value()
	}
	return Object{Kind: kDict, Dict: d}
}

func interpret(content []byte, pageW, pageH float64, page int) []Span {
	toks := tokenize(content)
	type mat [6]float64
	ident := mat{1, 0, 0, 1, 0, 0}
	ctm := ident
	var stack []mat
	var textStack []struct {
		tm, tlm mat
		size    float64
		lead    float64
	}
	tm, tlm := ident, ident
	fontSize := 12.0
	leading := 0.0
	inText := false
	var ops []token
	var spans []Span

	flushOp := func(op string) {
		switch op {
		case "q":
			stack = append(stack, ctm)
		case "Q":
			if len(stack) > 0 {
				ctm = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			}
		case "cm":
			if len(ops) >= 6 {
				m := nums(ops[len(ops)-6:])
				ctm = mul(mat{m[0], m[1], m[2], m[3], m[4], m[5]}, ctm)
			}
		case "BT":
			inText = true
			tm, tlm = ident, ident
		case "ET":
			inText = false
		case "Tm":
			if len(ops) >= 6 {
				m := nums(ops[len(ops)-6:])
				tm = mat{m[0], m[1], m[2], m[3], m[4], m[5]}
				tlm = tm
			}
		case "Td", "TD":
			if len(ops) >= 2 {
				tx := ops[len(ops)-2].num
				ty := ops[len(ops)-1].num
				if op == "TD" {
					leading = -ty
				}
				tlm = mul(tlm, mat{1, 0, 0, 1, tx, ty})
				tm = tlm
			}
		case "T*":
			tlm = mul(tlm, mat{1, 0, 0, 1, 0, -leading})
			tm = tlm
		case "TL":
			if len(ops) >= 1 {
				leading = ops[len(ops)-1].num
			}
		case "Tf":
			if len(ops) >= 1 {
				fontSize = ops[len(ops)-1].num
			}
		case "Tj", "'", "\"":
			var s string
			if op == "\"" && len(ops) >= 1 {
				s = ops[len(ops)-1].str
			} else if len(ops) >= 1 {
				s = ops[len(ops)-1].str
			}
			if op == "'" || op == "\"" {
				tlm = mul(tlm, mat{1, 0, 0, 1, 0, -leading})
				tm = tlm
			}
			if s != "" && inText {
				spans = append(spans, placeSpan(s, tm, ctm, fontSize, pageW, pageH, page))
			}
		case "TJ":
			if len(ops) >= 1 && ops[len(ops)-1].kind == tArray {
				var b strings.Builder
				for _, el := range ops[len(ops)-1].arr {
					if el.kind == tStr {
						b.WriteString(el.str)
					}
				}
				if b.Len() > 0 && inText {
					spans = append(spans, placeSpan(b.String(), tm, ctm, fontSize, pageW, pageH, page))
				}
			}
		}
		_ = textStack
		ops = nil
	}

	for _, t := range toks {
		if t.kind == tOp {
			flushOp(t.str)
			continue
		}
		ops = append(ops, t)
	}
	return spans
}

func placeSpan(s string, tm, ctm mat6, fontSize, pageW, pageH float64, page int) Span {
	x, y := apply(mul(ctm, tm), 0, 0)
	// Font size in user space.
	vx := tm[0] * fontSize
	vy := tm[1] * fontSize
	ux := ctm[0]*vx + ctm[2]*vy
	uy := ctm[1]*vx + ctm[3]*vy
	size := math.Hypot(ux, uy)
	if size == 0 {
		size = fontSize
	}
	return Span{
		Text: s, X: x, Y: y, Size: size, Width: estimateWidth(s, size),
		PageW: pageW, PageH: pageH, PageIndex: page,
	}
}

type mat6 = [6]float64

func mul(m, n mat6) mat6 {
	return mat6{
		m[0]*n[0] + m[2]*n[1],
		m[1]*n[0] + m[3]*n[1],
		m[0]*n[2] + m[2]*n[3],
		m[1]*n[2] + m[3]*n[3],
		m[0]*n[4] + m[2]*n[5] + m[4],
		m[1]*n[4] + m[3]*n[5] + m[5],
	}
}

func apply(m mat6, x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

func nums(ops []token) []float64 {
	out := make([]float64, len(ops))
	for i, o := range ops {
		out[i] = o.num
	}
	return out
}

func estimateWidth(s string, size float64) float64 {
	w := 0.0
	for _, r := range s {
		switch r {
		case ' ', 'i', 'l', '.', ':', '|':
			w += 0.28
		case 'j', 't', 'f', 'r', 'I', '1':
			w += 0.33
		case 'm', 'w', 'M', 'W', 'O', 'Q', 'G', 'Ø':
			w += 0.74
		default:
			w += 0.52
		}
	}
	return w * size
}

type tokKind int

const (
	tNum tokKind = iota
	tStr
	tName
	tOp
	tArray
)

type token struct {
	kind tokKind
	num  float64
	str  string
	arr  []token
}

func tokenize(content []byte) []token {
	p := parser{b: content}
	var toks []token
	for {
		p.skip()
		if p.i >= len(p.b) {
			break
		}
		c := p.b[p.i]
		switch {
		case c == '(':
			toks = append(toks, token{kind: tStr, str: p.literal()})
		case c == '<':
			if p.i+1 < len(p.b) && p.b[p.i+1] == '<' {
				// inline dict — skip by parsing a value
				_ = p.value()
			} else {
				toks = append(toks, token{kind: tStr, str: p.hexString()})
			}
		case c == '[':
			toks = append(toks, p.contentArray())
		case c == ']':
			p.i++
		case c == '/':
			toks = append(toks, token{kind: tName, str: p.name()})
		default:
			if v, ok := p.number(); ok {
				toks = append(toks, token{kind: tNum, num: v})
				break
			}
			// operator or unknown word
			start := p.i
			for p.i < len(p.b) && isReg(p.b[p.i]) {
				p.i++
			}
			if p.i == start {
				p.i++
				break
			}
			word := string(p.b[start:p.i])
			if word == "BI" {
				// Skip an inline image until EI.
				rest := p.b[p.i:]
				idx := bytes.Index(rest, []byte("EI"))
				if idx < 0 {
					p.i = len(p.b)
				} else {
					p.i += idx + 2
				}
				break
			}
			toks = append(toks, token{kind: tOp, str: word})
		}
	}
	return toks
}

func (p *parser) contentArray() token {
	p.i++ // [
	var arr []token
	for {
		p.skip()
		if p.i >= len(p.b) || p.b[p.i] == ']' {
			if p.i < len(p.b) {
				p.i++
			}
			break
		}
		if p.b[p.i] == '(' {
			arr = append(arr, token{kind: tStr, str: p.literal()})
			continue
		}
		if p.b[p.i] == '<' {
			arr = append(arr, token{kind: tStr, str: p.hexString()})
			continue
		}
		if v, ok := p.number(); ok {
			arr = append(arr, token{kind: tNum, num: v})
			continue
		}
		p.i++
	}
	return token{kind: tArray, arr: arr}
}
