package pdfio

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Stamp appends a content stream to a page using an incremental update.
// The stream may reference the added Helvetica font as /Fd. pageIndex is 0-based.
// Classic xref tables are supported; xref streams return an error.
func Stamp(data []byte, pageIndex int, stream string) ([]byte, error) {
	f, err := openPDF(data)
	if err != nil {
		return nil, err
	}
	ids, err := f.pageObjectIDs()
	if err != nil {
		return nil, err
	}
	if pageIndex < 0 || pageIndex >= len(ids) {
		return nil, fmt.Errorf("pdf: page %d out of range", pageIndex+1)
	}
	page, err := f.load(ids[pageIndex])
	if err != nil {
		return nil, err
	}
	maxN := 0
	for n := range f.xref {
		if n > maxN {
			maxN = n
		}
	}
	streamNum := maxN + 1
	fontNum := maxN + 2
	updated, err := f.pageWithOverlay(page, streamNum, fontNum)
	if err != nil {
		return nil, err
	}
	body := map[int]string{
		streamNum:      streamObject(stream),
		fontNum:        "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		ids[pageIndex]: formatValue(updated),
	}
	return appendUpdate(data, f.root, f.size, body), nil
}

func (f *pdfFile) pageObjectIDs() ([]int, error) {
	root, err := f.resolve(Object{Kind: kRef, N: f.root})
	if err != nil {
		return nil, err
	}
	pages, ok := root.Dict["Pages"]
	if !ok {
		return nil, fmt.Errorf("pdf: catalog missing Pages")
	}
	return f.collectPageIDs(pages)
}

func (f *pdfFile) collectPageIDs(node Object) ([]int, error) {
	num := 0
	if node.Kind == kRef {
		num = node.N
	}
	resolved, err := f.resolve(node)
	if err != nil {
		return nil, err
	}
	if resolved.Kind != kDict && resolved.Kind != kStream {
		return nil, fmt.Errorf("pdf: page tree node is not a dict")
	}
	typ := nameOf(resolved.Dict["Type"])
	if typ == "Page" {
		if num == 0 {
			return nil, fmt.Errorf("pdf: page object is not indirect")
		}
		return []int{num}, nil
	}
	kids, ok := resolved.Dict["Kids"]
	if !ok || kids.Kind != kArray {
		return nil, fmt.Errorf("pdf: page tree missing Kids")
	}
	var ids []int
	for _, kid := range kids.Array {
		sub, err := f.collectPageIDs(kid)
		if err != nil {
			return nil, err
		}
		ids = append(ids, sub...)
	}
	return ids, nil
}

func (f *pdfFile) pageWithOverlay(page Object, streamNum, fontNum int) (Object, error) {
	cp := cloneObj(page)
	cp.Kind = kDict
	cp.Stream = nil
	if cp.Dict == nil {
		return Object{}, fmt.Errorf("pdf: page is not a dictionary")
	}
	res, err := f.dictCopy(cp.Dict["Resources"])
	if err != nil {
		return Object{}, err
	}
	fonts, err := f.dictCopy(res.Dict["Font"])
	if err != nil {
		return Object{}, err
	}
	fonts.Dict["Fd"] = Object{Kind: kRef, N: fontNum}
	res.Dict["Font"] = fonts
	cp.Dict["Resources"] = res

	old := cp.Dict["Contents"]
	var seq []Object
	switch old.Kind {
	case kRef:
		seq = []Object{old, {Kind: kRef, N: streamNum}}
	case kArray:
		seq = append([]Object{}, old.Array...)
		seq = append(seq, Object{Kind: kRef, N: streamNum})
	default:
		return Object{}, fmt.Errorf("pdf: page has no content stream")
	}
	cp.Dict["Contents"] = Object{Kind: kArray, Array: seq}
	return cp, nil
}

func (f *pdfFile) dictCopy(o Object) (Object, error) {
	if o.Kind == kNull && o.Dict == nil && o.Name == "" && o.Num == 0 && o.N == 0 {
		return Object{Kind: kDict, Dict: map[string]Object{}}, nil
	}
	resolved, err := f.resolve(o)
	if err != nil {
		return Object{}, err
	}
	if resolved.Kind != kDict && resolved.Kind != kStream {
		return Object{}, fmt.Errorf("pdf: expected a dictionary")
	}
	c := cloneObj(resolved)
	c.Kind = kDict
	c.Stream = nil
	if c.Dict == nil {
		c.Dict = map[string]Object{}
	}
	return c, nil
}

func cloneObj(o Object) Object {
	out := o
	if o.Dict != nil {
		out.Dict = make(map[string]Object, len(o.Dict))
		for k, v := range o.Dict {
			out.Dict[k] = cloneObj(v)
		}
	}
	if o.Array != nil {
		out.Array = make([]Object, len(o.Array))
		for i := range o.Array {
			out.Array[i] = cloneObj(o.Array[i])
		}
	}
	if o.Stream != nil {
		out.Stream = append([]byte(nil), o.Stream...)
	}
	return out
}

func streamObject(content string) string {
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content)
}

func appendUpdate(orig []byte, root, size int, bodies map[int]string) []byte {
	prev := 0
	if i := bytes.LastIndex(orig, []byte("startxref")); i >= 0 {
		p := parser{b: orig, i: i + len("startxref")}
		p.skip()
		if n, ok := p.number(); ok {
			prev = int(n)
		}
	}
	nums := make([]int, 0, len(bodies))
	for n := range bodies {
		nums = append(nums, n)
		if n+1 > size {
			size = n + 1
		}
	}
	sort.Ints(nums)
	var b bytes.Buffer
	b.Write(orig)
	if b.Len() == 0 || orig[len(orig)-1] != '\n' {
		b.WriteByte('\n')
	}
	off := map[int]int{}
	for _, n := range nums {
		off[n] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", n, bodies[n])
	}
	xrefAt := b.Len()
	b.WriteString("xref\n")
	for _, g := range groupConsecutive(nums) {
		fmt.Fprintf(&b, "%d %d\n", g[0], len(g))
		for _, n := range g {
			fmt.Fprintf(&b, "%010d 00000 n \n", off[n])
		}
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root %d 0 R /Prev %d >>\nstartxref\n%d\n%%%%EOF\n", size, root, prev, xrefAt)
	return b.Bytes()
}

func groupConsecutive(nums []int) [][]int {
	var out [][]int
	for _, n := range nums {
		if len(out) == 0 || n != out[len(out)-1][len(out[len(out)-1])-1]+1 {
			out = append(out, []int{n})
			continue
		}
		out[len(out)-1] = append(out[len(out)-1], n)
	}
	return out
}

func formatValue(o Object) string {
	var b strings.Builder
	writeValue(&b, o)
	return b.String()
}

func writeValue(b *strings.Builder, o Object) {
	switch o.Kind {
	case kNull:
		b.WriteString("null")
	case kBool:
		if o.Bool {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case kNum:
		if o.Num == float64(int(o.Num)) && !isHuge(o.Num) {
			b.WriteString(strconv.Itoa(int(o.Num)))
		} else {
			b.WriteString(strconv.FormatFloat(o.Num, 'f', -1, 64))
		}
	case kStr:
		b.WriteString(pdfLiteral(o.Str))
	case kName:
		b.WriteByte('/')
		b.WriteString(o.Name)
	case kRef:
		fmt.Fprintf(b, "%d %d R", o.N, o.G)
	case kArray:
		b.WriteByte('[')
		for i, el := range o.Array {
			if i > 0 {
				b.WriteByte(' ')
			}
			writeValue(b, el)
		}
		b.WriteByte(']')
	case kDict, kStream:
		b.WriteString("<<")
		keys := make([]string, 0, len(o.Dict))
		for k := range o.Dict {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			b.WriteString(" /")
			b.WriteString(k)
			b.WriteByte(' ')
			writeValue(b, o.Dict[k])
		}
		b.WriteString(" >>")
	default:
		b.WriteString("null")
	}
}

func isHuge(v float64) bool {
	return v > 1e15 || v < -1e15
}

func nameOf(o Object) string {
	if o.Kind == kName {
		return o.Name
	}
	return ""
}
