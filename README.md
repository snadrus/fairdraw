# Fairdraw

Fairdraw is a local-first bench for **AS9102 Revision C** first-article inspection and engineering-drawing ballooning. One Go binary serves the web workspace, the HTTP API, the command line, and a stdio MCP server.

It is built for a desk or an on-prem machine. The process binds to loopback unless you point `-addr` somewhere else, sessions stay in memory, and the binary is pure Go with `CGO_ENABLED=0`. Drawings and measured results stay on that machine.

The workbook follows Revision C field numbers for Form 1 (part number accountability), Form 2 (product accountability), and Form 3 (characteristic accountability). It is a field-aligned accountability export. SAE / IAQG form artwork is a separate document.

![Actuator bracket workspace: ballooned drawing beside Form 3, with the 0.382 thickness marked fail](docs/screenshots/actuator-bracket-workspace.png)

The bundled actuator bracket (`NL-AB-4410`, 6061-T6) opens with demonstration results. Characteristic 2, the 0.375 ±0.005 thickness, is measured at 0.382 in and is marked fail. The sample FAIR records that miss and sets Form 1 field 19 to yes. Sign-off names in the fixture are sample data.

![Flanged bushing: zoned drawing, section and end view, balloons, and Form 3](docs/screenshots/flanged-bushing.png)

The flanged bushing (`NL-FB-2280`, 17-4PH H900) is the second sample. Zones run A–D top to bottom and 1–4 left to right. Its intentional miss is the critical bore, measured at 0.502 in against Ø0.500 +0.001/−0.000.

![Form 1 part-number accountability beside the ballooned bracket](docs/screenshots/form1-accountability.png)

## Quickstart

Go 1.22 or newer. The web UI is already compiled into `internal/ui/dist`, so a Go toolchain is enough.

```bash
go test ./...
CGO_ENABLED=0 go build -o bin/fairdraw ./cmd/fairdraw
./bin/fairdraw serve -addr 127.0.0.1:8787
```

Open http://127.0.0.1:8787. The workspace loads **Actuator Bracket**. **Flanged Bushing** is the second button. **Upload drawing** accepts PDF, SVG, PNG, and JPEG.

```text
fairdraw serve [-addr 127.0.0.1:8787]
fairdraw balloon -in drawing.pdf -out ballooned.pdf
fairdraw export -in drawing.pdf -out package.zip
fairdraw samples -out samples
fairdraw mcp
```

`export -out` accepts `.xlsx`, `.pdf`, `.json`, or `.zip`. The zip contains `as9102-revc.xlsx`, `ballooned.pdf`, and `fair.json`.

`balloon` and `export` read a file and balloon the text they extract. The demonstration measurements, including the intentional failure, load when the UI or MCP opens `actuator-bracket` or `flanged-bushing` (MCP `demo` defaults to true).

Regenerate the bundled PDF and SVG drawings with `fairdraw samples -out samples`. Rebuild the UI after changing `web/`:

```bash
cd web && npm install && npm run build
```

## MCP

`fairdraw mcp` speaks MCP protocol `2024-11-05` on stdin/stdout, with Content-Length framing. A bare JSON line is accepted too.

Tools: `list_samples`, `open_sample`, `load_drawing`, `auto_balloon`, `get_session`, `update_form1`, `update_form2`, `update_characteristic`, `add_balloon`, `move_balloon`, `delete_balloon`, `validate`, `export_package`.

`open_sample` takes `id` of `actuator-bracket` or `flanged-bushing`. `load_drawing` and `export_package` read and write paths on the machine running the server. Those two filesystem tools are part of the MCP process.

## What the bench does

- Reads PDF, SVG, PNG, and JPEG. PDF text is extracted in Go. The browser renders PDF pages with pdf.js, so the sheet stays sharp.
- Finds dimensions and tolerances (`±0.005`, `+0.002/−0.000`, `Ø0.500`, `R0.125`, `4X`, `M6x1.0`), GD&T frames, surface finish, and numbered notes. A title-block default such as `.XXX ±0.005` fills an untoleranced dimension.
- Places numbered balloons and leaders, keeping them off the callout text and the title block. Drag a balloon to move it. New balloons take the next number.
- Computes inclusive pass/fail from the measured result. Reference dimensions stay `NA`. Attribute words such as `Verified` pass.
- Checks the Rev C accountability rules it implements: required Form 1 fields, two different people on fields 20 and 22, a partial FAI baseline, Form 2 material rows, unique characteristic numbers, and field 19 when a characteristic fails or an NCR is present.
- Exports the ballooned PDF, the workbook, and JSON.

Coordinates in the API are page inches, y-down, origin at the top left.

## Architecture

Pure Go, `CGO_ENABLED=0`. The PDF reader and writer are in-tree: classic cross-reference tables, FlateDecode (zlib), and WinAnsi. That is enough for the drawings Fairdraw generates and for incremental balloon stamps. Cross-reference streams and CID fonts are handed to pdf.js in the browser, which posts the text boxes back.

```text
cmd/fairdraw          CLI entry point
internal/parse        callouts, tolerances, GD&T, zones
internal/balloon      balloon placement
internal/model        AS9102 Rev C forms, pass/fail, validation
internal/drawing      sheet model, SVG/PDF import, PDF/SVG render
internal/pdfio        PDF reader, writer, and incremental stamp
internal/samples      actuator bracket and flanged bushing
internal/export       xlsx, ballooned PDF, JSON, zip
internal/service      inspection sessions
internal/api          HTTP API and embedded UI
internal/mcp          stdio MCP server
web/                  React workspace (source; built output is embedded)
```

The UI is React 18 and Vite. pdf.js draws the page; balloons are an SVG overlay in page inches. Opening zoom on a wide screen starts at 120 px/in so the balloon numerals are readable. Fit shows the whole sheet.

## License

[Apache-2.0](LICENSE). Copyright 2026. See [NOTICE](NOTICE) for the third-party pieces: excelize (BSD-3-Clause), pdf.js (Apache-2.0), React (MIT), and IBM Plex (OFL-1.1). Every linked library is Apache-2.0, MIT, BSD-3-Clause, or OFL.

## How it compares

Prices below are public signals checked in December 2026, not a bid. Commercial FAI seats are quote-led. A planning figure near **$5,000 per seat per year** matches the band buyers actually hear. Published reseller figures that month ran from $1,288 per year for a SOLIDWORKS Inspection Standard term to €4,130 per year for an Ideagen Quality Control Advanced concurrent subscription. Confirm the current quote before you budget.

| | License | Price signal | Where the drawing stays | Ballooning | AS9102 Forms 1–3 | Automation | Where it stands |
| --- | --- | --- | --- | --- | --- | --- | --- |
| **Fairdraw** | Apache-2.0 | Free | On the machine that runs the binary. Loopback by default | Vector PDF and SVG, plus a raster underlay for PNG/JPEG | Field-numbered Form 1–3 workbook (xlsx), ballooned PDF, JSON, zip | CLI, HTTP API, MCP | Working prototype. See the gaps under this table |
| **InspectionXpert / Ideagen Quality Control** | Proprietary | A European reseller listed €2,270 (Standard) and €4,130 (Advanced) per concurrent subscription per year, net. The vendor storefront is quote-led | Windows desktop. That reseller says the license is fetched online, with limited offline use by arrangement | PDF and TIFF. Advanced adds DWG/DXF | AS9102, EN9102, PPAP, and VDA templates; Excel, XML, and PDF export; a Net-Inspect handoff on some editions | Desktop application. Advanced adds CMM import | Shipping product |
| **DISCUS** | Proprietary | Quote. The vendor publishes bundle names; the 2D FAI Suite is the usual FAI start (perpetual floating, or a one-year node-locked desktop) | Desktop | 2D drawing ballooning. 3D FAI is a separate suite | AS9102 first-article reports, with results and planning modules in the larger bundles | Desktop modules, including CMM in the complete suite | Shipping product |
| **High QA** | Proprietary | Demo / contact. Seat price is on the quote | Desktop inspection tools, plus a broader quality platform sold around them | PDF, TIFF, and CAD ballooning in Inspection Manager | AS9102 and PPAP reporting | Desktop product; platform integrations are part of the quote | Shipping product. Confirm which modules stay on premises |
| **Net-Inspect** | Proprietary hosted service | Demo / contact | Uploaded to the hosted supplier portal | Package review and submission. Ballooning is usually finished in another tool first | Customer-facing AS9102 / FAI submission | Browser workflows for suppliers and customers | Shipping portal |
| **SOLIDWORKS Inspection** | Proprietary | A US reseller listed a 12-month term at $1,288 (Standard) and $2,198 (Professional). A SOLIDWORKS CAD license is separate | Desktop, on the workstation | PDF, TIFF, and SOLIDWORKS drawings. Professional adds 3D / MBD characteristic extraction | AS9102 and PPAP Excel templates, plus a ballooned PDF | Standalone app and a SOLIDWORKS add-in. Professional adds CMM input | Shipping product |
| **[drw_balloon](https://github.com/zazagiki/drw_balloon)** | GPL-3.0 | Free | Local Python desktop (PySide6, PDFium, RapidOCR) | Manual balloons on PDF and raster images, with OCR for scanned sheets | Annotated PDF / image export aimed at FAIR prep | Desktop UI | Small GPL application. Copyleft applies to a combined work |
| **[OpenFAI](https://github.com/OpenQuality/OpenFAI)** | No SPDX license on the repository (GitHub reports “Other”) | Free source, license unset | Python first-piece inspection system. The project description includes cloud vision models alongside PaddleOCR | OCR and drawing recognition for a general first-piece flow | Inspection plans, measurement collection, CPK, and reports. AS9102 Rev C forms are outside the published scope | Workflow application | Early project. Read the repo before you treat it as usable on a controlled drawing |

Fairdraw is the prototype in that list. The commercial rows are products people buy today, with CMM import, revision workflows, multi-user quality systems, and support. drw_balloon is the closest small open tool for putting balloons on a drawing, including scanned sheets, and it is GPL-3.0. OpenFAI is a first-piece inspection workflow with OCR, and its repository does not carry a standard open-source grant.

### Still ahead of this prototype

- Scanned-raster OCR. A PNG or JPEG opens as a sheet you balloon by hand. Text extraction is for PDF and SVG text, plus the text boxes pdf.js posts back.
- STEP AP242 PMI and any 3D ballooning. One 2D sheet per session.
- SAE / IAQG blank artwork. The workbook is field-numbered so a reviewer can map it to Forms 1–3.
- CMM or QIF import, SPC, multi-user accounts, and PKI signatures.
- A native CAD plugin.
- PDF files that use cross-reference streams or CID fonts. The Go reader covers classic xref tables, FlateDecode, and WinAnsi.
- Balloon layout on a very dense sheet can still crowd. Dragging and add/delete are the escape hatch.
- Sessions live in process memory. Restarting the server clears them.
- GD&T coverage is a practical subset (feature-control frames, datums, material condition), not a full Y14.5 engine.

## Drawings the PDF reader accepts

Generated drawings and other classic PDF files round-trip in Go. For a file the Go reader skips, the browser extracts text with pdf.js and export stamps balloons onto the original bytes when the file can be updated.
