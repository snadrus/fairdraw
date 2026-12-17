package pdfio

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestFlateUsesZlibWrapper(t *testing.T) {
	d := &Doc{}
	p := d.AddPage(200, 200)
	p.Text(20, 20, 12, "Hello — dash", RGB{0, 0, 0})
	raw := d.Bytes()
	if !bytes.Contains(raw, []byte{0x78, 0x9c}) && !bytes.Contains(raw, []byte{0x78, 0x01}) && !bytes.Contains(raw, []byte{0x78, 0xda}) {
		t.Fatal("FlateDecode stream is missing a zlib header")
	}
	if !bytes.Contains(raw, []byte("/Encoding /WinAnsiEncoding")) {
		t.Fatal("Helvetica is not WinAnsi encoded")
	}
	pages, err := ExtractText(raw)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range pages[0].Spans {
		if s.Text == "Hello — dash" {
			found = true
		}
	}
	if !found {
		t.Fatal("em dash did not round-trip")
	}
}

func TestRoundTripText(t *testing.T) {
	d := &Doc{}
	p := d.AddPage(17*72, 11*72)
	ink := RGB{0.1, 0.12, 0.16}
	p.Line(36, 36, 200, 36, 1.2, ink, nil)
	p.Text(144, 500, 9, "4.500 ±0.010", ink)
	p.Text(144, 470, 9, "POS Ø0.010(M) A|B|C", ink)
	p.Text(144, 440, 9, "M6x1.0-6H", ink)
	p.Text(144, 410, 9, "30° ±0.5°", ink)
	raw := d.Bytes()
	if !bytesHas(raw, "%PDF-1.4") {
		t.Fatal("missing header")
	}
	pages, err := ExtractText(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 {
		t.Fatalf("pages %d", len(pages))
	}
	if math.Abs(pages[0].Width-17*72) > 0.1 || math.Abs(pages[0].Height-11*72) > 0.1 {
		t.Fatalf("mediabox %v %v", pages[0].Width, pages[0].Height)
	}
	got := map[string]Span{}
	for _, s := range pages[0].Spans {
		got[s.Text] = s
	}
	for _, want := range []string{"4.500 ±0.010", "POS Ø0.010(M) A|B|C", "M6x1.0-6H", "30° ±0.5°"} {
		s, ok := got[want]
		if !ok {
			t.Fatalf("missing %q in %#v", want, keys(got))
		}
		if math.Abs(s.X-144) > 0.2 || s.Size < 8 || s.Size > 10 {
			t.Fatalf("%q position/size %+v", want, s)
		}
	}
	if math.Abs(got["4.500 ±0.010"].Y-500) > 0.2 {
		t.Fatalf("y %v", got["4.500 ±0.010"].Y)
	}
}

func keys(m map[string]Span) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func bytesHas(b []byte, s string) bool {
	return strings.Contains(string(b), s)
}

func TestStampPreservesAndAddsText(t *testing.T) {
	d := &Doc{}
	p := d.AddPage(612, 792)
	p.Text(72, 700, 12, "4.500 ±0.010", RGB{0, 0, 0})
	raw := d.Bytes()
	stamped, err := Stamp(raw, 0, "BT /Fd 12 Tf 0 0 0 rg 1 0 0 1 72 640 Tm (BALLOON-9) Tj ET\n")
	if err != nil {
		t.Fatal(err)
	}
	pages, err := ExtractText(stamped)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, s := range pages[0].Spans {
		got[s.Text] = true
	}
	if !got["4.500 ±0.010"] || !got["BALLOON-9"] {
		t.Fatalf("spans %+v", got)
	}
}
