package pdfio

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"io"
)

// zlibWrap encodes a PDF FlateDecode stream. The PDF filter is the zlib
// wrapper (RFC 1950), which is what readers such as pdf.js expect.
func zlibWrap(data []byte) []byte {
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	_, _ = zw.Write(data)
	_ = zw.Close()
	return buf.Bytes()
}

// zlibUnwrap decodes a FlateDecode stream. A raw deflate payload is accepted
// when the zlib header is absent.
func zlibUnwrap(raw []byte) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(raw))
	if err == nil {
		defer zr.Close()
		out, zerr := io.ReadAll(zr)
		if zerr == nil {
			return out, nil
		}
		err = zerr
	}
	fr := flate.NewReader(bytes.NewReader(raw))
	defer fr.Close()
	out, ferr := io.ReadAll(fr)
	if ferr != nil {
		if err != nil {
			return nil, err
		}
		return nil, ferr
	}
	return out, nil
}
