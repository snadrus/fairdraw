package api

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/snadrus/fairdraw/internal/service"
)

func TestAPISampleEditAndExport(t *testing.T) {
	svc := service.New()
	srv := httptest.NewServer(Handler(svc))
	defer srv.Close()

	res := postJSON(t, srv.URL+"/api/sessions", map[string]any{
		"sampleId": "actuator-bracket",
		"format":   "pdf",
		"demo":     true,
	})
	var dto service.DTO
	decode(t, res, &dto)
	if dto.Counts.Fail != 1 {
		t.Fatalf("fails %d", dto.Counts.Fail)
	}
	var charNo int
	for _, row := range dto.Form3 {
		if strings.HasPrefix(row.Requirement, "0.375") {
			charNo = row.CharNo
		}
	}
	res = patchJSON(t, srv.URL+"/api/sessions/"+dto.ID+"/characteristics/"+itoa(charNo), map[string]any{
		"results": "0.375",
	})
	decode(t, res, &dto)
	for _, row := range dto.Form3 {
		if row.CharNo == charNo && row.PassFail != "pass" {
			t.Fatalf("status %s", row.PassFail)
		}
	}

	drawing := get(t, srv.URL+"/api/sessions/"+dto.ID+"/drawing")
	body, _ := io.ReadAll(drawing.Body)
	drawing.Body.Close()
	if !bytes.HasPrefix(body, []byte("%PDF")) {
		t.Fatal("drawing is not a pdf")
	}

	zipRes := get(t, srv.URL+"/api/sessions/"+dto.ID+"/export/zip")
	zb, _ := io.ReadAll(zipRes.Body)
	zipRes.Body.Close()
	if !bytes.HasPrefix(zb, []byte("PK")) {
		t.Fatal("zip header")
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", "bracket.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(body); err != nil {
		t.Fatal(err)
	}
	w.Close()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/uploads", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	up, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var uploaded service.DTO
	decode(t, up, &uploaded)
	if uploaded.Form1.PartNumber != "NL-AB-4410" {
		t.Fatalf("upload part %q", uploaded.Form1.PartNumber)
	}
	if uploaded.Counts.Total == 0 {
		t.Fatal("upload produced no characteristics")
	}
}

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	raw, _ := json.Marshal(body)
	res, err := http.Post(url, "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("POST %s -> %d %s", url, res.StatusCode, b)
	}
	return res
}

func patchJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPatch, url, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("PATCH %s -> %d %s", url, res.StatusCode, b)
	}
	return res
}

func get(t *testing.T, url string) *http.Response {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("GET %s -> %d %s", url, res.StatusCode, b)
	}
	return res
}

func decode(t *testing.T, res *http.Response, dest any) {
	t.Helper()
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(dest); err != nil {
		t.Fatal(err)
	}
}

func itoa(n int) string {
	return strconvItoa(n)
}

func strconvItoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
