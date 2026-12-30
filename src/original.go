package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	_ "image/jpeg"
	"image/png"
	"math"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	"texlet.local/app/internal/history"
	"texlet.local/app/internal/latexit"
	"texlet.local/app/internal/tex"
)

// The original bytes never enter tex.Artifact.PDF or the WebView. Only the
// bounded, reconstructed preview and metadata cross that boundary.
type originalPreview struct {
	format exportFormat
	data   []byte
	record compiledPage
}

type importResult struct {
	CompileRequest
	Preview *originalImage `json:"preview,omitempty"`
}
type originalImage struct {
	CompileResult
	MathML         string `json:"mathML,omitempty"`
	OriginalFormat string `json:"originalFormat"`
}

var errConvertOriginal = errors.New("当前为导入原件，请先编译再更换格式")
var errOriginalSource = errors.New("原件含可编辑源码。请先编译以移除源码，或在导出设置中开启嵌入")

func (s *DesktopService) originalForTransfer(ctx context.Context, id int, override string) (*originalPreview, error) {
	j := &s.jobs
	j.mu.Lock()
	defer j.mu.Unlock()
	session := j.sessions[caller(ctx)]
	if session == nil || session.imports[id] == nil {
		return nil, errPreviewChanged
	}
	original := session.imports[id]
	if override != "" && override != original.format.Value {
		return nil, errConvertOriginal
	}
	return original, nil
}

func (s *DesktopService) registerOriginal(win *application.WebviewWindow, o *originalPreview) (int, error) {
	j := &s.jobs
	j.mu.Lock()
	defer j.mu.Unlock()
	session := j.sessions[win]
	if session == nil {
		return 0, errPreviewChanged
	}
	if session.cancel != nil {
		return 0, errors.New("请等待当前编译完成后再导入")
	}
	// Four undo/redo checkpoints, current preview, and two incoming events.
	if len(session.imports) >= 7 {
		return 0, errors.New("正在处理导入，请稍后重试")
	}
	if session.imports == nil {
		session.imports = make(map[int]*originalPreview)
	}
	session.nextImport--
	session.imports[session.nextImport] = o
	return session.nextImport, nil
}

// Release exactly the snapshots dropped by this editor's undo/redo stacks.
// A delayed acknowledgement cannot discard a subsequent pending import.
func (s *DesktopService) ReleaseImports(ctx context.Context, ids []int) {
	j := &s.jobs
	j.mu.Lock()
	defer j.mu.Unlock()
	if session := j.sessions[caller(ctx)]; session != nil {
		for _, id := range ids[:min(len(ids), 7)] {
			delete(session.imports, id)
		}
	}
}

func renderOriginal(ctx context.Context, data []byte, page latexit.PageInfo, rtfd bool) (format string, pixels []byte, w, h float64) {
	// Malformed or unsupported image data must not prevent source recovery.
	defer func() {
		if recover() != nil {
			format = ""
			pixels = nil
		}
	}()
	if bytes.HasPrefix(data, []byte("%PDF-")) {
		w, h = page.Width, page.Height
		if !(w > 0 && h > 0 && w <= 14400 && h <= 14400) {
			return
		}
		scale := min(8.0, 8192/math.Max(w, h), math.Sqrt((4<<20)/(w*h)))
		width, height := max(1, int(math.Round(w*scale))), max(1, int(math.Round(h*scale)))
		format = "pdf"
		if page.Outlined {
			format = "pdf-outlined"
		}
		if rtfd {
			format = "rtfd"
		}
		pixels = renderImportedPDF(ctx, data, width, height)
		return
	}
	if rtfd {
		return
	}
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !formats[kind].Bitmap || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 16<<20 {
		return
	}
	img, actual, err := image.Decode(bytes.NewReader(data))
	if err != nil || actual != kind || img.Bounds().Dx() != cfg.Width || img.Bounds().Dy() != cfg.Height {
		return
	}
	w, h = bitmapPoints(data, kind, cfg.Width, cfg.Height)
	if cfg.Width*cfg.Height > 4<<20 {
		scale := math.Sqrt(float64(4<<20) / float64(cfg.Width*cfg.Height))
		small := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(cfg.Width)*scale)), max(1, int(float64(cfg.Height)*scale))))
		draw.ApproxBiLinear.Scale(small, small.Bounds(), img, img.Bounds(), draw.Src, nil)
		img = small
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil {
		return
	}
	return kind, buf.Bytes(), w, h
}

func (s *DesktopService) makeImport(ctx context.Context, win *application.WebviewWindow, f latexit.Formula, data []byte, page latexit.PageInfo, rtfd bool) (importResult, error) {
	result := importResult{CompileRequest: CompileRequest{FormulaID: f.FormulaID, Body: f.Body, Preamble: f.Preamble, Mode: f.Mode, Size: f.Size, Color: f.Color}}
	if len(data) == 0 || ctx.Err() != nil {
		return result, ctx.Err()
	}
	preview := &originalImage{}
	record := compiledPage{formulaID: f.FormulaID}
	doc := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if !rtfd && bytes.HasPrefix(doc, []byte("<")) {
		if markup := tex.MathPreview(doc); markup != "" {
			preview.OriginalFormat, preview.MathML = "mathml", markup
		} else if svg, w, h := tex.SVGPreview(doc); len(svg) > 0 {
			preview.OriginalFormat, preview.Width, preview.Height = "svg", w, h
			preview.Image = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(svg)
		}
	} else {
		input := data
		eps := !rtfd && bytes.HasPrefix(data, []byte("%!PS-Adobe-"))
		if eps {
			input, page = latexit.EPSPreview(ctx, data)
			if len(input) == 0 {
				return result, ctx.Err()
			}
		}
		kind, pixels, w, h := renderOriginal(ctx, input, page, rtfd)
		if eps {
			kind = "eps"
		}
		if len(pixels) > 0 {
			preview.OriginalFormat, preview.Width, preview.Height = kind, w, h
			preview.Image = "data:image/png;base64," + base64.StdEncoding.EncodeToString(pixels)
			record.thumbnail = history.Thumbnail(pixels)
		}
	}
	if preview.OriginalFormat == "" || ctx.Err() != nil {
		return result, ctx.Err()
	}
	record.Source = tex.Source{Body: f.Body, Preamble: f.Preamble, Mode: f.Mode, Color: f.Color}
	record.BaselineBP = &f.Baseline
	record.SizePT, record.Auto = f.Size, f.Mode == "Auto"
	o := &originalPreview{format: formats[preview.OriginalFormat], data: data, record: record}
	id, err := s.registerOriginal(win, o)
	if err != nil {
		return result, err
	}
	preview.ResultID = id
	result.Preview = preview
	return result, nil
}
