// Package mcp is a stdio MCP server (protocol 2024-11-05) for Fairdraw.
package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/snadrus/fairdraw/internal/model"
	"github.com/snadrus/fairdraw/internal/samples"
	"github.com/snadrus/fairdraw/internal/service"
)

const protocolVersion = "2024-11-05"

type rpcRequest struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id"`
	Method  string           `json:"method"`
	Params  json.RawMessage  `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Serve reads JSON-RPC messages from r and writes responses to w.
// Framing is Content-Length. A single JSON line is also accepted.
func Serve(r io.Reader, w io.Writer, svc *service.Service) error {
	if svc == nil {
		svc = service.New()
	}
	br := bufio.NewReader(r)
	for {
		msg, err := readMsg(br)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		var req rpcRequest
		if err := json.Unmarshal(msg, &req); err != nil {
			continue
		}
		if req.ID == nil {
			continue
		}
		result, rpcErr := dispatch(svc, req)
		resp := map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(*req.ID)}
		if rpcErr != nil {
			resp["error"] = rpcErr
		} else {
			resp["result"] = result
		}
		raw, err := json.Marshal(resp)
		if err != nil {
			return err
		}
		if err := writeMsg(w, raw); err != nil {
			return err
		}
	}
}

func dispatch(svc *service.Service, req rpcRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		return map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "fairdraw", "version": "0.1.0"},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": toolDefs()}, nil
	case "tools/call":
		return callTool(svc, req.Params)
	default:
		return nil, &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}
}

func callTool(svc *service.Service, params json.RawMessage) (any, *rpcError) {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &call); err != nil {
			return nil, &rpcError{Code: -32602, Message: err.Error()}
		}
	}
	if len(call.Arguments) == 0 {
		call.Arguments = []byte("{}")
	}
	text, err := runTool(svc, call.Name, call.Arguments)
	if err != nil {
		return map[string]any{
			"content": []map[string]any{{"type": "text", "text": err.Error()}},
			"isError": true,
		}, nil
	}
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": false,
	}, nil
}

func runTool(svc *service.Service, name string, args json.RawMessage) (string, error) {
	switch name {
	case "list_samples":
		return mustJSON(samples.List())
	case "open_sample":
		var a struct {
			ID     string `json:"id"`
			Format string `json:"format"`
			Demo   *bool  `json:"demo"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "", err
		}
		demo := true
		if a.Demo != nil {
			demo = *a.Demo
		}
		dto, err := svc.OpenSample(a.ID, a.Format, demo)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "load_drawing":
		var a struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "", err
		}
		data, name, err := readLocal(a.Path)
		if err != nil {
			return "", err
		}
		dto, err := svc.OpenUpload(name, data)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "auto_balloon":
		id, err := sessionID(args)
		if err != nil {
			return "", err
		}
		dto, err := svc.Reballoon(id)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "get_session":
		id, err := sessionID(args)
		if err != nil {
			return "", err
		}
		dto, err := svc.Get(id)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "update_form1":
		var a struct {
			SessionID string      `json:"sessionId"`
			Form1     model.Form1 `json:"form1"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "", err
		}
		dto, err := svc.UpdateForm1(a.SessionID, a.Form1)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "update_form2":
		var a struct {
			SessionID string           `json:"sessionId"`
			Rows      []model.Form2Row `json:"rows"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "", err
		}
		dto, err := svc.UpdateForm2(a.SessionID, a.Rows)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "update_characteristic":
		var a struct {
			SessionID string `json:"sessionId"`
			CharNo    int    `json:"charNo"`
			service.CharPatch
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "", err
		}
		dto, err := svc.UpdateChar(a.SessionID, a.CharNo, a.CharPatch)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "add_balloon":
		var a struct {
			SessionID   string  `json:"sessionId"`
			X           float64 `json:"x"`
			Y           float64 `json:"y"`
			Requirement string  `json:"requirement"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "", err
		}
		dto, err := svc.AddBalloon(a.SessionID, a.X, a.Y, a.Requirement)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "move_balloon":
		var a struct {
			SessionID string  `json:"sessionId"`
			CharNo    int     `json:"charNo"`
			X         float64 `json:"x"`
			Y         float64 `json:"y"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "", err
		}
		dto, err := svc.MoveBalloon(a.SessionID, a.CharNo, a.X, a.Y)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "delete_balloon":
		var a struct {
			SessionID string `json:"sessionId"`
			CharNo    int    `json:"charNo"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "", err
		}
		dto, err := svc.DeleteBalloon(a.SessionID, a.CharNo)
		if err != nil {
			return "", err
		}
		return mustJSON(dto)
	case "validate":
		id, err := sessionID(args)
		if err != nil {
			return "", err
		}
		dto, err := svc.Get(id)
		if err != nil {
			return "", err
		}
		return mustJSON(map[string]any{"validation": dto.Validation, "counts": dto.Counts})
	case "export_package":
		var a struct {
			SessionID string `json:"sessionId"`
			OutputDir string `json:"outputDir"`
			Format    string `json:"format"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return "", err
		}
		paths, err := writeExport(svc, a.SessionID, a.OutputDir, a.Format)
		if err != nil {
			return "", err
		}
		return mustJSON(map[string]any{"files": paths})
	default:
		return "", fmt.Errorf("unknown tool %q", name)
	}
}

func writeExport(svc *service.Service, id, dir, format string) ([]string, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("outputDir is required")
	}
	dir = filepath.Clean(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" || format == "all" || format == "zip" {
		format = "all"
	}
	var paths []string
	write := func(name string, data []byte) error {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
		paths = append(paths, path)
		return nil
	}
	if format == "all" || format == "xlsx" {
		b, err := svc.ExportXLSX(id)
		if err != nil {
			return nil, err
		}
		if err := write("as9102-revc.xlsx", b); err != nil {
			return nil, err
		}
	}
	if format == "all" || format == "pdf" {
		b, err := svc.ExportPDF(id)
		if err != nil {
			return nil, err
		}
		if err := write("ballooned.pdf", b); err != nil {
			return nil, err
		}
	}
	if format == "all" || format == "json" {
		b, err := svc.ExportJSON(id)
		if err != nil {
			return nil, err
		}
		if err := write("fair.json", b); err != nil {
			return nil, err
		}
	}
	if format == "all" {
		b, err := svc.ExportZip(id)
		if err != nil {
			return nil, err
		}
		if err := write("as9102-package.zip", b); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

func readLocal(path string) ([]byte, string, error) {
	if strings.TrimSpace(path) == "" {
		return nil, "", fmt.Errorf("path is required")
	}
	path = filepath.Clean(path)
	info, err := os.Stat(path)
	if err != nil {
		return nil, "", err
	}
	if info.IsDir() {
		return nil, "", fmt.Errorf("path is a directory")
	}
	if info.Size() > service.MaxUpload {
		return nil, "", fmt.Errorf("file exceeds %d bytes", service.MaxUpload)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	return data, filepath.Base(path), nil
}

func sessionID(args json.RawMessage) (string, error) {
	var a struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return "", err
	}
	if a.SessionID == "" {
		return "", fmt.Errorf("sessionId is required")
	}
	return a.SessionID, nil
}

func mustJSON(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func readMsg(br *bufio.Reader) ([]byte, error) {
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		trim := strings.TrimRight(line, "\r\n")
		if trim == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(trim), "{") {
			return []byte(strings.TrimSpace(trim)), nil
		}
		if strings.HasPrefix(strings.ToLower(trim), "content-length:") {
			n := 0
			fmt.Sscanf(strings.TrimSpace(trim[len("content-length:"):]), "%d", &n)
			if n < 0 || n > 32<<20 {
				return nil, fmt.Errorf("invalid content length")
			}
			for {
				h, err := br.ReadString('\n')
				if err != nil {
					return nil, err
				}
				if strings.TrimSpace(h) == "" {
					break
				}
			}
			buf := make([]byte, n)
			if _, err := io.ReadFull(br, buf); err != nil {
				return nil, err
			}
			return buf, nil
		}
	}
}

func writeMsg(w io.Writer, body []byte) error {
	if _, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(body)); err != nil {
		return err
	}
	_, err := w.Write(body)
	return err
}

func toolDefs() []map[string]any {
	sid := map[string]any{"type": "object", "properties": map[string]any{
		"sessionId": map[string]any{"type": "string"},
	}, "required": []string{"sessionId"}}
	return []map[string]any{
		tool("list_samples", "List the bundled aerospace sample drawings.", map[string]any{"type": "object", "properties": map[string]any{}}),
		tool("open_sample", "Open a bundled sample and auto-balloon it. Returns the AS9102 session.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"id":     map[string]any{"type": "string", "description": "actuator-bracket or flanged-bushing"},
				"format": map[string]any{"type": "string", "description": "pdf or svg"},
				"demo":   map[string]any{"type": "boolean", "description": "Apply demonstration measurements, including one out-of-tolerance result."},
			},
			"required": []string{"id"},
		}),
		tool("load_drawing", "Load a local PDF, SVG, PNG, or JPEG drawing and auto-balloon it.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{"type": "string"},
			},
			"required": []string{"path"},
		}),
		tool("auto_balloon", "Re-run characteristic extraction and balloon placement. Measured results are kept when the requirement text matches.", sid),
		tool("get_session", "Return Form 1, Form 2, Form 3, validation, and counts for a session.", sid),
		tool("update_form1", "Replace Form 1 (part number accountability).", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sessionId": map[string]any{"type": "string"},
				"form1":     map[string]any{"type": "object"},
			},
			"required": []string{"sessionId", "form1"},
		}),
		tool("update_form2", "Replace Form 2 rows (materials, processes, functional tests).", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sessionId": map[string]any{"type": "string"},
				"rows":      map[string]any{"type": "array"},
			},
			"required": []string{"sessionId", "rows"},
		}),
		tool("update_characteristic", "Edit one Form 3 row and recompute pass/fail.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sessionId":         map[string]any{"type": "string"},
				"charNo":            map[string]any{"type": "integer"},
				"results":           map[string]any{"type": "string"},
				"requirement":       map[string]any{"type": "string"},
				"designator":        map[string]any{"type": "string"},
				"tooling":           map[string]any{"type": "string"},
				"nonconformance":    map[string]any{"type": "string"},
				"comments":          map[string]any{"type": "string"},
				"referenceLocation": map[string]any{"type": "string"},
			},
			"required": []string{"sessionId", "charNo"},
		}),
		tool("add_balloon", "Add a balloon at a point on the drawing, in page inches, y-down.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sessionId":   map[string]any{"type": "string"},
				"x":           map[string]any{"type": "number"},
				"y":           map[string]any{"type": "number"},
				"requirement": map[string]any{"type": "string"},
			},
			"required": []string{"sessionId", "x", "y"},
		}),
		tool("move_balloon", "Move a balloon circle. The leader anchor stays on the characteristic.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sessionId": map[string]any{"type": "string"},
				"charNo":    map[string]any{"type": "integer"},
				"x":         map[string]any{"type": "number"},
				"y":         map[string]any{"type": "number"},
			},
			"required": []string{"sessionId", "charNo", "x", "y"},
		}),
		tool("delete_balloon", "Delete a balloon without renumbering the others.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sessionId": map[string]any{"type": "string"},
				"charNo":    map[string]any{"type": "integer"},
			},
			"required": []string{"sessionId", "charNo"},
		}),
		tool("validate", "Validate Forms 1–3 against AS9102 Revision C field rules.", sid),
		tool("export_package", "Write the AS9102 workbook, ballooned PDF, and JSON package into a directory.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sessionId": map[string]any{"type": "string"},
				"outputDir": map[string]any{"type": "string"},
				"format":    map[string]any{"type": "string", "description": "all, zip, xlsx, pdf, or json"},
			},
			"required": []string{"sessionId", "outputDir"},
		}),
	}
}

func tool(name, description string, schema map[string]any) map[string]any {
	return map[string]any{
		"name":        name,
		"description": description,
		"inputSchema": schema,
	}
}
