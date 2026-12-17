package service

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/snadrus/fairdraw/internal/drawing"
	"github.com/snadrus/fairdraw/internal/export"
	"github.com/snadrus/fairdraw/internal/model"
	"github.com/snadrus/fairdraw/internal/parse"
	"github.com/snadrus/fairdraw/internal/samples"
)

// ErrNotFound is returned when a session or characteristic does not exist.
var ErrNotFound = errors.New("not found")

// MaxUpload is the largest drawing accepted by the service.
const MaxUpload = 32 << 20

// DTO is the session the UI and MCP tools see.
type DTO struct {
	ID         string           `json:"id"`
	SampleID   string           `json:"sampleId,omitempty"`
	FileName   string           `json:"fileName"`
	MediaType  string           `json:"mediaType"`
	PageWidth  float64          `json:"pageWidth"`
	PageHeight float64          `json:"pageHeight"`
	Unit       string           `json:"unit"`
	HasVectors bool             `json:"hasVectors"`
	Form1      model.Form1      `json:"form1"`
	Form2      []model.Form2Row `json:"form2"`
	Form3      []model.Form3Row `json:"form3"`
	Validation []model.Issue    `json:"validation"`
	Counts     model.Counts     `json:"counts"`
}

// CharPatch edits one Form 3 row. Nil fields are left unchanged.
type CharPatch struct {
	Requirement       *string `json:"requirement"`
	Results           *string `json:"results"`
	Designator        *string `json:"designator"`
	Tooling           *string `json:"tooling"`
	Nonconformance    *string `json:"nonconformance"`
	Comments          *string `json:"comments"`
	ReferenceLocation *string `json:"referenceLocation"`
}

// TextIn is one OCR or PDF text box in page inches, y-down, origin top-left.
type TextIn struct {
	Text string  `json:"text"`
	X, Y float64 `json:"x"`
	W, H float64 `json:"w"`
}

type session struct {
	id       string
	sampleID string
	fileName string
	media    string
	file     []byte
	sheet    *drawing.Sheet
	general  parse.GeneralTol
	pack     model.Package
}

// Service stores inspection sessions in memory.
type Service struct {
	mu       sync.Mutex
	sessions map[string]*session
}

// New returns an empty service.
func New() *Service {
	return &Service{sessions: map[string]*session{}}
}

// OpenSample loads a bundled drawing. format is "pdf" or "svg".
// demo applies the bundled measured results, including one intentional failure.
func (sv *Service) OpenSample(id, format string, demo bool) (DTO, error) {
	sh, ok := samples.Sheet(id)
	if !ok {
		return DTO{}, fmt.Errorf("unknown sample %q", id)
	}
	f1, f2, results, ok := samples.Header(id)
	if !ok {
		return DTO{}, fmt.Errorf("unknown sample %q", id)
	}
	if format == "" {
		format = "pdf"
	}
	var file []byte
	var media, name string
	switch strings.ToLower(format) {
	case "svg":
		file = sh.RenderSVG()
		media = "image/svg+xml"
		name = id + ".svg"
	case "pdf":
		file = sh.RenderPDF(nil)
		media = "application/pdf"
		name = id + ".pdf"
	default:
		return DTO{}, fmt.Errorf("format must be pdf or svg")
	}
	rows, gen := characteristics(sh)
	sh.General = gen
	if demo {
		applyResults(rows, results)
	}
	s := &session{
		id: newID(), sampleID: id, fileName: name, media: media, file: file,
		sheet: sh, general: gen,
		pack: model.Package{Standard: "AS9102C", Form1: f1, Form2: f2, Form3: rows},
	}
	sv.mu.Lock()
	sv.sessions[s.id] = s
	dto := s.dto()
	sv.mu.Unlock()
	return dto, nil
}

// OpenUpload imports a PDF, SVG, PNG, or JPEG drawing and balloons it.
func (sv *Service) OpenUpload(name string, data []byte) (DTO, error) {
	if len(data) == 0 {
		return DTO{}, fmt.Errorf("empty file")
	}
	if len(data) > MaxUpload {
		return DTO{}, fmt.Errorf("file exceeds %d bytes", MaxUpload)
	}
	name = safeName(name)
	sh, media, err := loadDrawing(name, data)
	if err != nil {
		return DTO{}, err
	}
	rows, gen := characteristics(sh)
	sh.General = gen
	f1 := scrapeTitle(sh)
	f1.FAIType = "detail"
	f1.FAIScope = "full"
	f1.DocumentedNonconformance = "no"
	s := &session{
		id: newID(), fileName: name, media: media, file: append([]byte(nil), data...),
		sheet: sh, general: gen,
		pack: model.Package{Standard: "AS9102C", Form1: f1, Form2: []model.Form2Row{}, Form3: rows},
	}
	sv.mu.Lock()
	sv.sessions[s.id] = s
	dto := s.dto()
	sv.mu.Unlock()
	return dto, nil
}

// Get returns a session.
func (sv *Service) Get(id string) (DTO, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return DTO{}, err
	}
	return s.dto(), nil
}

// Drawing returns the original drawing bytes and media type.
func (sv *Service) Drawing(id string) ([]byte, string, string, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return nil, "", "", err
	}
	return append([]byte(nil), s.file...), s.media, s.fileName, nil
}

// UpdateForm1 replaces Form 1.
func (sv *Service) UpdateForm1(id string, f model.Form1) (DTO, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return DTO{}, err
	}
	f.FAIType = normLower(f.FAIType)
	f.FAIScope = normLower(f.FAIScope)
	f.DocumentedNonconformance = normLower(f.DocumentedNonconformance)
	if f.Index == nil {
		f.Index = []model.IndexRow{}
	}
	s.pack.Form1 = f
	return s.dto(), nil
}

// UpdateForm2 replaces Form 2.
func (sv *Service) UpdateForm2(id string, rows []model.Form2Row) (DTO, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return DTO{}, err
	}
	if rows == nil {
		rows = []model.Form2Row{}
	}
	for i := range rows {
		rows[i].CustomerApproval = normApproval(rows[i].CustomerApproval)
	}
	s.pack.Form2 = rows
	return s.dto(), nil
}

// UpdateChar edits one characteristic and recomputes pass/fail.
func (sv *Service) UpdateChar(id string, n int, u CharPatch) (DTO, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return DTO{}, err
	}
	idx := charIndex(s.pack.Form3, n)
	if idx < 0 {
		return DTO{}, ErrNotFound
	}
	row := &s.pack.Form3[idx]
	if u.Requirement != nil {
		applyRequirement(row, *u.Requirement, s.general)
	}
	if u.Results != nil {
		row.Results = *u.Results
	}
	if u.Designator != nil {
		row.Designator = normDesignator(*u.Designator)
	}
	if u.Tooling != nil {
		row.Tooling = *u.Tooling
	}
	if u.Nonconformance != nil {
		row.Nonconformance = *u.Nonconformance
	}
	if u.Comments != nil {
		row.Comments = *u.Comments
	}
	if u.ReferenceLocation != nil {
		row.ReferenceLocation = *u.ReferenceLocation
	}
	model.Evaluate(row)
	return s.dto(), nil
}

// AddBalloon inserts a characteristic at a clicked point. The new number is max+1.
func (sv *Service) AddBalloon(id string, x, y float64, requirement string) (DTO, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return DTO{}, err
	}
	n := 1
	for _, r := range s.pack.Form3 {
		if r.CharNo >= n {
			n = r.CharNo + 1
		}
	}
	if strings.TrimSpace(requirement) == "" {
		requirement = "MANUAL CHARACTERISTIC"
	}
	pageW, pageH, margin := s.page()
	row := model.Form3Row{
		CharNo:            n,
		ReferenceLocation: refLoc(parse.Zone(x, y, pageW, pageH, margin)),
		BalloonX:          x + 0.42,
		BalloonY:          y - 0.42,
		AnchorX:           x,
		AnchorY:           y,
		BalloonR:          0.16,
	}
	applyRequirement(&row, requirement, s.general)
	s.pack.Form3 = append(s.pack.Form3, row)
	return s.dto(), nil
}

// MoveBalloon moves a balloon circle. The leader anchor stays on the callout.
func (sv *Service) MoveBalloon(id string, n int, x, y float64) (DTO, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return DTO{}, err
	}
	idx := charIndex(s.pack.Form3, n)
	if idx < 0 {
		return DTO{}, ErrNotFound
	}
	s.pack.Form3[idx].BalloonX = x
	s.pack.Form3[idx].BalloonY = y
	return s.dto(), nil
}

// DeleteBalloon removes a characteristic without renumbering the others.
func (sv *Service) DeleteBalloon(id string, n int) (DTO, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return DTO{}, err
	}
	idx := charIndex(s.pack.Form3, n)
	if idx < 0 {
		return DTO{}, ErrNotFound
	}
	s.pack.Form3 = append(s.pack.Form3[:idx], s.pack.Form3[idx+1:]...)
	return s.dto(), nil
}

// Reballoon extracts characteristics again and keeps measured results
// matched by requirement text.
func (sv *Service) Reballoon(id string) (DTO, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return DTO{}, err
	}
	s.reballoon()
	return s.dto(), nil
}

// ReplaceTexts replaces extracted text (from the browser PDF reader) and reballoons.
func (sv *Service) ReplaceTexts(id string, items []TextIn) (DTO, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return DTO{}, err
	}
	if s.sheet == nil {
		w, h, _ := s.page()
		s.sheet = &drawing.Sheet{PageW: w, PageH: h, Margin: 0.5, Unit: "in"}
	}
	s.sheet.Texts = nil
	for _, it := range items {
		if strings.TrimSpace(it.Text) == "" {
			continue
		}
		size := it.H
		if size <= 0 {
			size = 0.09
		}
		s.sheet.Texts = append(s.sheet.Texts, drawing.Text{
			S: it.Text, X: it.X, Y: it.Y + 0.78*size, Size: size, Align: "start",
		})
	}
	s.reballoon()
	return s.dto(), nil
}

// ExportJSON returns the package document.
func (sv *Service) ExportJSON(id string) ([]byte, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return nil, err
	}
	return export.JSONDocument(s.pack, s.meta())
}

// ExportXLSX returns the workbook.
func (sv *Service) ExportXLSX(id string) ([]byte, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return nil, err
	}
	return export.Workbook(s.pack)
}

// ExportPDF returns the ballooned drawing.
func (sv *Service) ExportPDF(id string) ([]byte, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return nil, err
	}
	return s.balloonPDF()
}

// ExportZip returns the xlsx, pdf, and json package.
func (sv *Service) ExportZip(id string) ([]byte, error) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	s, err := sv.get(id)
	if err != nil {
		return nil, err
	}
	xlsx, err := export.Workbook(s.pack)
	if err != nil {
		return nil, err
	}
	pdf, err := s.balloonPDF()
	if err != nil {
		return nil, err
	}
	js, err := export.JSONDocument(s.pack, s.meta())
	if err != nil {
		return nil, err
	}
	return export.PackageZip(xlsx, pdf, js)
}

func (s *session) reballoon() {
	rows, gen := characteristics(s.sheet)
	s.general = gen
	if s.sheet != nil {
		s.sheet.General = gen
	}
	s.pack.Form3 = restoreEdits(rows, s.pack.Form3)
}

func (s *session) balloonPDF() ([]byte, error) {
	w, h, _ := s.page()
	return export.BalloonPDF(s.sheet, s.file, s.media, w, h, s.pack.Form3)
}

func (s *session) meta() export.Meta {
	w, h, _ := s.page()
	unit := "in"
	if s.sheet != nil && s.sheet.Unit != "" {
		unit = s.sheet.Unit
	}
	return export.Meta{
		FileName: s.fileName, MediaType: s.media,
		PageWidth: w, PageHeight: h, Unit: unit,
	}
}

func (s *session) page() (w, h, margin float64) {
	if s.sheet != nil {
		return s.sheet.PageW, s.sheet.PageH, s.sheet.Margin
	}
	return 17, 11, 0.5
}

func (s *session) dto() DTO {
	f2 := append([]model.Form2Row(nil), s.pack.Form2...)
	if f2 == nil {
		f2 = []model.Form2Row{}
	}
	f3 := append([]model.Form3Row(nil), s.pack.Form3...)
	if f3 == nil {
		f3 = []model.Form3Row{}
	}
	f1 := s.pack.Form1
	if f1.Index != nil {
		f1.Index = append([]model.IndexRow(nil), f1.Index...)
	} else {
		f1.Index = []model.IndexRow{}
	}
	issues := model.Validate(s.pack)
	if issues == nil {
		issues = []model.Issue{}
	}
	w, h, _ := s.page()
	unit := "in"
	if s.sheet != nil && s.sheet.Unit != "" {
		unit = s.sheet.Unit
	}
	return DTO{
		ID: s.id, SampleID: s.sampleID, FileName: s.fileName, MediaType: s.media,
		PageWidth: w, PageHeight: h, Unit: unit,
		HasVectors: s.sheet != nil && s.sheet.HasVectors(),
		Form1:      f1, Form2: f2, Form3: f3,
		Validation: issues, Counts: s.pack.Count(),
	}
}

func (sv *Service) get(id string) (*session, error) {
	s := sv.sessions[id]
	if s == nil {
		return nil, ErrNotFound
	}
	return s, nil
}

func charIndex(rows []model.Form3Row, n int) int {
	for i, r := range rows {
		if r.CharNo == n {
			return i
		}
	}
	return -1
}

func loadDrawing(name string, data []byte) (*drawing.Sheet, string, error) {
	kind := sniff(name, data)
	switch kind {
	case "pdf":
		sh, err := drawing.FromPDF(data)
		if err != nil {
			return nil, "", err
		}
		sh.Name = name
		return sh, "application/pdf", nil
	case "svg":
		sh, err := drawing.ParseSVG(data)
		if err != nil {
			return nil, "", err
		}
		sh.Name = name
		return sh, "image/svg+xml", nil
	case "png", "jpeg":
		w, h, err := drawing.PageSizeOfImage(data)
		if err != nil {
			return nil, "", err
		}
		media := "image/png"
		if kind == "jpeg" {
			media = "image/jpeg"
		}
		return &drawing.Sheet{
			Name: name, PageW: w, PageH: h, Margin: 0.5, Unit: "in", Raster: append([]byte(nil), data...),
		}, media, nil
	default:
		return nil, "", fmt.Errorf("unsupported drawing type")
	}
}

func sniff(name string, data []byte) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".pdf":
		return "pdf"
	case ".svg":
		return "svg"
	case ".png":
		return "png"
	case ".jpg", ".jpeg":
		return "jpeg"
	}
	trim := bytes.TrimSpace(data)
	if bytes.HasPrefix(trim, []byte("%PDF")) {
		return "pdf"
	}
	if bytes.HasPrefix(trim, []byte("<svg")) || bytes.HasPrefix(trim, []byte("<?xml")) {
		return "svg"
	}
	if bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G'}) {
		return "png"
	}
	if len(data) > 2 && data[0] == 0xFF && data[1] == 0xD8 {
		return "jpeg"
	}
	return ""
}

func safeName(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "." || name == string(filepath.Separator) || name == "" {
		return "drawing"
	}
	return name
}

func newID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "session"
	}
	return hex.EncodeToString(b[:])
}
