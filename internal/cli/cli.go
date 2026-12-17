package cli

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/snadrus/fairdraw/internal/api"
	"github.com/snadrus/fairdraw/internal/mcp"
	"github.com/snadrus/fairdraw/internal/samples"
	"github.com/snadrus/fairdraw/internal/service"
)

// Run executes one Fairdraw command. args are the arguments after the program name.
func Run(args []string) int {
	if len(args) == 0 {
		usage(os.Stderr)
		return 2
	}
	switch args[0] {
	case "serve":
		return cmdServe(args[1:])
	case "balloon":
		return cmdBalloon(args[1:])
	case "export":
		return cmdExport(args[1:])
	case "mcp":
		return cmdMCP(args[1:])
	case "samples":
		return cmdSamples(args[1:])
	case "-h", "--help", "help":
		usage(os.Stdout)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		usage(os.Stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `Fairdraw — AS9102 Rev C first-article inspection and drawing ballooning

Usage:
  fairdraw serve [-addr 127.0.0.1:8787]
  fairdraw balloon -in drawing.pdf -out ballooned.pdf
  fairdraw export -in drawing.pdf -out package.xlsx
  fairdraw mcp
  fairdraw samples -out dir

export -out accepts .xlsx, .pdf, .json, or .zip.
`)
}

func cmdServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8787", "listen address")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	svc := service.New()
	log.Printf("fairdraw listening on http://%s", *addr)
	if err := http.ListenAndServe(*addr, api.Handler(svc)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdBalloon(args []string) int {
	fs := flag.NewFlagSet("balloon", flag.ContinueOnError)
	in := fs.String("in", "", "drawing PDF, SVG, PNG, or JPEG")
	out := fs.String("out", "", "ballooned PDF to write")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "balloon requires -in and -out")
		return 2
	}
	svc := service.New()
	dto, err := openFile(svc, *in)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	pdf, err := svc.ExportPDF(dto.ID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.WriteFile(*out, pdf, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("wrote %s (%d characteristics, %d fail)\n", *out, dto.Counts.Total, dto.Counts.Fail)
	return 0
}

func cmdExport(args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	in := fs.String("in", "", "drawing PDF, SVG, PNG, or JPEG")
	out := fs.String("out", "", "output .xlsx, .pdf, .json, or .zip")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "export requires -in and -out")
		return 2
	}
	svc := service.New()
	dto, err := openFile(svc, *in)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var data []byte
	switch strings.ToLower(filepath.Ext(*out)) {
	case ".xlsx":
		data, err = svc.ExportXLSX(dto.ID)
	case ".pdf":
		data, err = svc.ExportPDF(dto.ID)
	case ".json":
		data, err = svc.ExportJSON(dto.ID)
	case ".zip":
		data, err = svc.ExportZip(dto.ID)
	default:
		fmt.Fprintln(os.Stderr, "output extension must be .xlsx, .pdf, .json, or .zip")
		return 2
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("wrote %s\n", *out)
	return 0
}

func cmdMCP(args []string) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	log.SetOutput(os.Stderr)
	if err := mcp.Serve(os.Stdin, os.Stdout, service.New()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func cmdSamples(args []string) int {
	fs := flag.NewFlagSet("samples", flag.ContinueOnError)
	out := fs.String("out", "samples", "directory for SVG and PDF drawings")
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	for _, info := range samples.List() {
		sh, ok := samples.Sheet(info.ID)
		if !ok {
			fmt.Fprintln(os.Stderr, "missing sample", info.ID)
			return 1
		}
		pdfPath := filepath.Join(*out, info.ID+".pdf")
		svgPath := filepath.Join(*out, info.ID+".svg")
		if err := os.WriteFile(pdfPath, sh.RenderPDF(nil), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := os.WriteFile(svgPath, sh.RenderSVG(), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println(pdfPath)
		fmt.Println(svgPath)
	}
	return 0
}

func openFile(svc *service.Service, path string) (service.DTO, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return service.DTO{}, err
	}
	return svc.OpenUpload(filepath.Base(path), data)
}
