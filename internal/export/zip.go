package export

import (
	"archive/zip"
	"bytes"
)

// PackageZip bundles the workbook, the ballooned drawing, and the JSON package.
func PackageZip(xlsx, pdf, js []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := []struct {
		name string
		body []byte
	}{
		{"as9102-revc.xlsx", xlsx},
		{"ballooned.pdf", pdf},
		{"fair.json", js},
	}
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(f.body); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
