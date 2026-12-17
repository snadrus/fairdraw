package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/snadrus/fairdraw/internal/service"
)

func TestMCPTools(t *testing.T) {
	svc := service.New()
	msgs := roundTrip(t, svc, []any{
		rpc("initialize", 1, map[string]any{"protocolVersion": protocolVersion}),
		rpc("tools/list", 2, map[string]any{}),
		rpc("tools/call", 3, map[string]any{
			"name":      "open_sample",
			"arguments": map[string]any{"id": "flanged-bushing", "format": "pdf"},
		}),
	})
	var init struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	unmarshalResult(t, msgs[0], &init)
	if init.ProtocolVersion != protocolVersion {
		t.Fatalf("protocol %s", init.ProtocolVersion)
	}
	var listed struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	unmarshalResult(t, msgs[1], &listed)
	if len(listed.Tools) < 10 {
		t.Fatalf("tools %d", len(listed.Tools))
	}
	var call toolResult
	unmarshalResult(t, msgs[2], &call)
	if call.IsError || len(call.Content) == 0 {
		t.Fatalf("open_sample failed: %+v", call)
	}
	var dto service.DTO
	if err := json.Unmarshal([]byte(call.Content[0].Text), &dto); err != nil {
		t.Fatal(err)
	}
	if dto.Counts.Fail != 1 || dto.Form1.PartNumber != "NL-FB-2280" {
		t.Fatalf("counts %+v part %s", dto.Counts, dto.Form1.PartNumber)
	}
	bore := 0
	for _, row := range dto.Form3 {
		if row.PassFail == "fail" {
			bore = row.CharNo
		}
	}
	if bore == 0 {
		t.Fatal("no failing characteristic")
	}
	dir := t.TempDir()
	msgs = roundTrip(t, svc, []any{
		rpc("tools/call", 4, map[string]any{
			"name": "update_characteristic",
			"arguments": map[string]any{
				"sessionId": dto.ID,
				"charNo":    bore,
				"results":   "0.5005",
			},
		}),
		rpc("tools/call", 5, map[string]any{
			"name":      "validate",
			"arguments": map[string]any{"sessionId": dto.ID},
		}),
		rpc("tools/call", 6, map[string]any{
			"name": "export_package",
			"arguments": map[string]any{
				"sessionId": dto.ID,
				"outputDir": dir,
				"format":    "all",
			},
		}),
		rpc("tools/call", 7, map[string]any{
			"name": "load_drawing",
			"arguments": map[string]any{
				"path": mustSamplePDF(t, svc),
			},
		}),
	})
	unmarshalResult(t, msgs[0], &call)
	if err := json.Unmarshal([]byte(call.Content[0].Text), &dto); err != nil {
		t.Fatal(err)
	}
	if dto.Counts.Fail != 0 {
		t.Fatalf("bore still failing: %d", dto.Counts.Fail)
	}
	var validation struct {
		Validation []struct {
			Level string `json:"level"`
		} `json:"validation"`
	}
	unmarshalResult(t, msgs[1], &call)
	if err := json.Unmarshal([]byte(call.Content[0].Text), &validation); err != nil {
		t.Fatal(err)
	}
	for _, issue := range validation.Validation {
		if issue.Level == "error" {
			t.Fatalf("unexpected error after the bore was corrected: %+v", validation.Validation)
		}
	}
	for _, name := range []string{"as9102-revc.xlsx", "ballooned.pdf", "fair.json", "as9102-package.zip"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("missing %s", name)
		}
	}
	unmarshalResult(t, msgs[3], &call)
	if call.IsError {
		t.Fatal(call.Content)
	}
}

type toolResult struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
	IsError bool `json:"isError"`
}

func rpc(method string, id int, params any) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}
}

func roundTrip(t *testing.T, svc *service.Service, reqs []any) [][]byte {
	t.Helper()
	var in bytes.Buffer
	for _, req := range reqs {
		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		if err := writeMsg(&in, raw); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err := Serve(&in, &out, svc); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(&out)
	var msgs [][]byte
	for {
		msg, err := readMsg(br)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		msgs = append(msgs, msg)
	}
	if len(msgs) != len(reqs) {
		t.Fatalf("responses %d want %d", len(msgs), len(reqs))
	}
	return msgs
}

func unmarshalResult(t *testing.T, msg []byte, dest any) {
	t.Helper()
	var env struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(msg, &env); err != nil {
		t.Fatalf("response: %s", msg)
	}
	if env.Error != nil {
		t.Fatal(env.Error.Message)
	}
	if err := json.Unmarshal(env.Result, dest); err != nil {
		t.Fatal(err)
	}
}

func mustSamplePDF(t *testing.T, svc *service.Service) string {
	t.Helper()
	dto, err := svc.OpenSample("actuator-bracket", "pdf", false)
	if err != nil {
		t.Fatal(err)
	}
	data, _, _, err := svc.Drawing(dto.ID)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "actuator-bracket.pdf")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
