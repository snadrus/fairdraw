package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/snadrus/fairdraw/internal/model"
	"github.com/snadrus/fairdraw/internal/samples"
	"github.com/snadrus/fairdraw/internal/service"
	"github.com/snadrus/fairdraw/internal/ui"
)

// Handler is the web application and JSON API.
func Handler(svc *service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "product": "fairdraw"})
	})
	mux.HandleFunc("GET /api/samples", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, samples.List())
	})
	mux.HandleFunc("POST /api/sessions", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			SampleID string `json:"sampleId"`
			Format   string `json:"format"`
			Demo     *bool  `json:"demo"`
		}
		if err := readJSON(w, r, &body); err != nil {
			return
		}
		demo := true
		if body.Demo != nil {
			demo = *body.Demo
		}
		dto, err := svc.OpenSample(body.SampleID, body.Format, demo)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("POST /api/uploads", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, service.MaxUpload)
		if err := r.ParseMultipartForm(service.MaxUpload); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		dto, err := svc.OpenUpload(hdr.Filename, data)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("GET /api/sessions/{id}", func(w http.ResponseWriter, r *http.Request) {
		dto, err := svc.Get(r.PathValue("id"))
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("PUT /api/sessions/{id}/form1", func(w http.ResponseWriter, r *http.Request) {
		var form model.Form1
		if err := readJSON(w, r, &form); err != nil {
			return
		}
		dto, err := svc.UpdateForm1(r.PathValue("id"), form)
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("PUT /api/sessions/{id}/form2", func(w http.ResponseWriter, r *http.Request) {
		var rows []model.Form2Row
		if err := readJSON(w, r, &rows); err != nil {
			return
		}
		dto, err := svc.UpdateForm2(r.PathValue("id"), rows)
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("PATCH /api/sessions/{id}/characteristics/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		var patch service.CharPatch
		if err := readJSON(w, r, &patch); err != nil {
			return
		}
		dto, err := svc.UpdateChar(r.PathValue("id"), n, patch)
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("POST /api/sessions/{id}/balloons", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			X           float64 `json:"x"`
			Y           float64 `json:"y"`
			Requirement string  `json:"requirement"`
		}
		if err := readJSON(w, r, &body); err != nil {
			return
		}
		dto, err := svc.AddBalloon(r.PathValue("id"), body.X, body.Y, body.Requirement)
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("PATCH /api/sessions/{id}/balloons/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		var body struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}
		if err := readJSON(w, r, &body); err != nil {
			return
		}
		dto, err := svc.MoveBalloon(r.PathValue("id"), n, body.X, body.Y)
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("DELETE /api/sessions/{id}/balloons/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		dto, err := svc.DeleteBalloon(r.PathValue("id"), n)
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("POST /api/sessions/{id}/reballoon", func(w http.ResponseWriter, r *http.Request) {
		dto, err := svc.Reballoon(r.PathValue("id"))
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("POST /api/sessions/{id}/texts", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Items []service.TextIn `json:"items"`
		}
		if err := readJSON(w, r, &body); err != nil {
			return
		}
		dto, err := svc.ReplaceTexts(r.PathValue("id"), body.Items)
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dto)
	})
	mux.HandleFunc("GET /api/sessions/{id}/drawing", func(w http.ResponseWriter, r *http.Request) {
		data, media, name, err := svc.Drawing(r.PathValue("id"))
		if err != nil {
			writeServiceErr(w, err)
			return
		}
		w.Header().Set("Content-Type", media)
		w.Header().Set("Content-Disposition", "inline; filename=\""+name+"\"")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(data)
	})
	mux.HandleFunc("GET /api/sessions/{id}/export/json", func(w http.ResponseWriter, r *http.Request) {
		sendExport(w, r, "fair.json", "application/json", svc.ExportJSON)
	})
	mux.HandleFunc("GET /api/sessions/{id}/export/xlsx", func(w http.ResponseWriter, r *http.Request) {
		sendExport(w, r, "as9102-revc.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", svc.ExportXLSX)
	})
	mux.HandleFunc("GET /api/sessions/{id}/export/pdf", func(w http.ResponseWriter, r *http.Request) {
		sendExport(w, r, "ballooned.pdf", "application/pdf", svc.ExportPDF)
	})
	mux.HandleFunc("GET /api/sessions/{id}/export/zip", func(w http.ResponseWriter, r *http.Request) {
		sendExport(w, r, "as9102-package.zip", "application/zip", svc.ExportZip)
	})
	mux.Handle("/", ui.Handler())
	return mux
}

func sendExport(w http.ResponseWriter, r *http.Request, name, media string, fn func(string) ([]byte, error)) {
	data, err := fn(r.PathValue("id"))
	if err != nil {
		writeServiceErr(w, err)
		return
	}
	w.Header().Set("Content-Type", media)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	w.Write(data)
}

func readJSON(w http.ResponseWriter, r *http.Request, dest any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dest); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeErr(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeServiceErr(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrNotFound) {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	msg := err.Error()
	if strings.Contains(msg, "unknown sample") || strings.Contains(msg, "unsupported") || strings.Contains(msg, "empty") {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeErr(w, http.StatusBadRequest, err)
}
