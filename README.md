# Fairdraw

Fairdraw is an open-source bench for **AS9102 Revision C** first-article inspection and engineering-drawing ballooning. One Go binary serves the web workspace, the HTTP API, the CLI, and a stdio MCP server.

The workbook follows Revision C field numbers for Form 1 (part number accountability), Form 2 (product accountability), and Form 3 (characteristic accountability). It is an accountability export, not the SAE/IAQG form artwork.

Licensed under [Apache-2.0](LICENSE). Runtime dependencies are Apache-2.0, MIT, BSD-3-Clause, or OFL. Nothing in the build requires GPL code or CGo.

## What it does

- Reads PDF, SVG, PNG, and JPEG drawings. PDF text is extracted in Go. The browser renders PDF pages with pdf.js, so the sheet stays sharp without a native PDF library.
- Finds dimensions, tolerances (`±0.005`, `+0.002/-0.000`, `Ø0.500`, `R0.125`, `4X`, `M6x1.0`), GD&T frames, surface finish, and numbered notes. Title-block defaults such as `.XXX ±0.005` fill untoleranced dimensions.
- Places numbered balloons with leaders, keeping them off the callout text and the title block.
- Computes inclusive pass/fail from the measured result. Reference dimensions stay `NA`. Attribute results such as `Verified` pass.
- Exports a ballooned PDF, an `.xlsx` workbook, and a JSON package, separately or as a zip.

Two sample drawings are built in: a 6061-T6 actuator bracket and a 17-4PH flanged bushing. Each ships with demonstration measurements and one intentional out-of-tolerance characteristic.

## Build

Go 1.22 or newer. The web UI is already compiled into `internal/ui/dist`, so a Go toolchain is enough to run the app.

```bash
go test ./...
go build -o bin/fairdraw ./cmd/fairdraw
./bin/fairdraw serve -addr 127.0.0.1:8787
```

Rebuild the UI after changing `web/`:

```bash
cd web && npm install && npm run build
```

Regenerate the sample PDF and SVG files:

```bash
./bin/fairdraw samples -out samples
```

## CLI

```text
fairdraw serve [-addr 127.0.0.1:8787]
fairdraw balloon -in drawing.pdf -out ballooned.pdf
fairdraw export -in drawing.pdf -out package.xlsx
fairdraw samples -out samples
fairdraw mcp
```

`export -out` accepts `.xlsx`, `.pdf`, `.json`, or `.zip`.

## MCP

`fairdraw mcp` speaks MCP protocol `2024-11-05` on stdin/stdout (Content-Length framing). Tools:

`list_samples`, `open_sample`, `load_drawing`, `auto_balloon`, `get_session`, `update_form1`, `update_form2`, `update_characteristic`, `add_balloon`, `move_balloon`, `delete_balloon`, `validate`, `export_package`.

`load_drawing` and `export_package` read and write paths on the machine running the server.

## Drawings the PDF reader accepts

The Go reader handles classic xref tables, FlateDecode, and WinAnsi text, which covers the drawings Fairdraw generates. Cross-reference streams and CID fonts are not rebuilt in Go. For those files the browser extracts text with pdf.js and posts the boxes back, and export stamps balloons onto the original PDF when the file can be updated.

Coordinates in the API are page inches, y-down, origin at the top left. Zones are A–D top to bottom and 1–4 left to right.

## Layout

```text
cmd/fairdraw          CLI entry point
internal/parse        callouts, tolerances, GD&T, zones
internal/balloon      balloon placement
internal/model        AS9102C forms, pass/fail, validation
internal/drawing      sheet model, SVG/PDF import, PDF/SVG render
internal/pdfio        pure-Go PDF reader, writer, and incremental stamp
internal/samples      actuator bracket and flanged bushing
internal/export       xlsx, ballooned PDF, JSON, zip
internal/service      inspection sessions
internal/api          HTTP API and embedded UI
internal/mcp          stdio MCP server
web/                  React workspace
```
