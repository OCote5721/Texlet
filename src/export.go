package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"texlet.local/app/internal/latexit"
	"texlet.local/app/internal/tex"
)

type exportKey struct {
	format exportFormat
	dpi    int
	opts   tex.PDFOptions
	gs     string
	embed  bool
}

type preparedExport struct {
	key  exportKey
	data []byte
}

func (v Settings) exportKey() (exportKey, error) {
	format, ok := formats[v.ExportFormat]
	if !ok {
		return exportKey{}, errors.New("请在「设置 → 导出」选择支持的格式")
	}
	if format.Value == "text" || format.Value == "mathml" {
		return exportKey{format: format, embed: format.Value == "mathml" && v.EmbedSource, opts: tex.PDFOptions{Scale: 100}}, nil
	}
	dpi := 0
	if format.Bitmap {
		dpi = v.PNGDPI
	}
	return exportKey{format: format, dpi: dpi,
		opts: tex.PDFOptions{
			Outlined: v.ExportFormat == "pdf-outlined", Scale: v.ExportScale,
			WhiteBackground: v.IncludeBackground || format.Value == "jpeg", Margins: v.Margins,
		},
		gs: v.GhostscriptPath, embed: v.EmbedSource,
	}, nil
}

// One unannotated outline per compile snapshot, shared across formats.
// An undo checkpoint retains its own cache. Failed conversions are retried.
type outlineCache struct {
	mu   sync.Mutex
	opts tex.PDFOptions
	gs   string
	data []byte
}

func (k exportKey) outlined(ctx context.Context, a compiledPage) ([]byte, error) {
	opts := k.opts
	opts.Outlined = true
	cache := a.outline
	if cache == nil {
		cache = &outlineCache{}
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if cache.opts == opts && cache.gs == k.gs && len(cache.data) > 0 {
		return cache.data, nil
	}
	data, err := (tex.Compiler{GhostscriptPath: k.gs}).ExportPDF(ctx, a.Artifact, opts)
	if err == nil {
		cache.opts, cache.gs, cache.data = opts, k.gs, data
	}
	return data, err
}

func (k exportKey) prepare(ctx context.Context, a compiledPage, markup string) (preparedExport, error) {
	c := tex.Compiler{GhostscriptPath: k.gs}
	var data []byte
	var err error
	switch k.format.Value {
	case "png", "jpeg", "tiff":
		data, err = c.ExportBitmap(ctx, a.Artifact, k.opts, k.dpi, k.format.Value)
	case "pdf-outlined":
		data, err = k.outlined(ctx, a)
	case "svg", "eps":
		var pdf []byte
		pdf, err = k.outlined(ctx, a)
		if err == nil {
			data, err = c.ExportVector(ctx, a.Artifact, k.opts, k.format.Value, pdf)
		}
		if err == nil && k.embed && k.format.Value == "eps" {
			data, err = latexit.AddEPSPreview(data, pdf)
		}
	case "mathml":
		data, err = tex.MathDocument(markup)
	case "text":
		return preparedExport{key: k, data: []byte(a.Source.Body)}, ctx.Err()
	case "pdf", "rtfd":
		data, err = c.ExportPDF(ctx, a.Artifact, k.opts)
	default:
		return preparedExport{}, errors.New("不支持的导出格式")
	}
	if err != nil {
		return preparedExport{}, err
	}
	if k.embed {
		f := latexit.Formula{FormulaID: a.formulaID, Body: a.Source.Body, Preamble: a.Source.Preamble, Size: a.SizePT, Mode: a.Source.Mode, Color: a.Source.Color}
		if f.Color == "" {
			f.Color = "#000000"
		}
		if a.Auto {
			f.Mode = "Auto"
		}
		if k.opts.WhiteBackground {
			f.Background = "#ffffff"
		}
		if a.BaselineBP != nil {
			f.Baseline = *a.BaselineBP*float64(k.opts.Scale)/100 + k.opts.Margins.Bottom
		}
		if k.format.Value == "svg" || k.format.Value == "mathml" || k.format.Value == "eps" {
			data, err = latexit.EmbedMarkup(data, f, k.format.Value)
		} else if k.format.Bitmap {
			data, err = latexit.EmbedBitmap(ctx, data, f)
		} else {
			data, err = latexit.Embed(ctx, data, f, k.opts.Outlined, product.Version)
		}
		if err != nil {
			return preparedExport{}, fmt.Errorf("无法嵌入源码，可在设置中关闭嵌入后重试 · %w", err)
		}
	}
	return preparedExport{key: k, data: data}, nil
}

var errNoPreview = errors.New("请先编译公式，再导出预览")
var errPreviewChanged = errors.New("预览已更新，请重试")

// A result ID identifies a successful compile even if the user submitted the
// same revision twice. Never rebuild from the currently edited draft.
func (s *DesktopService) previewData(ctx context.Context, id int) ([]byte, error) {
	key, err := s.Settings().exportKey()
	if err != nil {
		return nil, err
	}
	return s.previewForKey(ctx, id, key)
}

func (s *DesktopService) previewForKey(ctx context.Context, id int, key exportKey) ([]byte, error) {
	return s.prepareTransfer(ctx, id, key, "")
}

func (s *DesktopService) prepareTransfer(ctx context.Context, id int, key exportKey, markup string) ([]byte, error) {
	win := caller(ctx)
	j := &s.jobs
	j.mu.Lock()
	session := j.sessions[win]
	if session == nil || len(session.latest.PDF) == 0 {
		j.mu.Unlock()
		return nil, errNoPreview
	}
	page, retained := session.retained[id]
	if !retained && session.resultID != id {
		j.mu.Unlock()
		return nil, errPreviewChanged
	}
	if !retained {
		page = session.latest
	}
	cache := session.output
	if !retained && cache.key == key && len(cache.data) > 0 {
		j.mu.Unlock()
		return cache.data, nil
	}
	if session.cancelOutput != nil {
		j.mu.Unlock()
		return nil, errors.New("正在准备导出文件，请稍后重试")
	}
	ctx, cancel := context.WithCancel(ctx)
	session.cancelOutput = cancel
	j.running.Add(1)
	j.mu.Unlock()
	defer j.running.Done()
	defer cancel()
	out, err := key.prepare(ctx, page, markup)
	defaultKey, _ := s.Settings().exportKey()
	j.mu.Lock()
	defer j.mu.Unlock()
	session.cancelOutput = nil
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if _, kept := session.retained[id]; (!kept && session.resultID != id) || j.sessions[win] != session {
		return nil, errPreviewChanged
	}
	if err != nil {
		return nil, err
	}
	if session.resultID == id && key == defaultKey {
		session.output = out
	}
	return out.data, nil
}

// Overrides apply only to this action. Never change settings or the prepared drag.
func (v Settings) transferKey(action, override string) (exportKey, error) {
	if override != "" {
		if action != "copy" && action != "save" {
			return exportKey{}, errors.New("此操作不支持临时格式")
		}
		v.ExportFormat = override
	}
	return v.exportKey()
}

// Only the native dialog chooses a destination. Never accept a path from JS.
func (s *DesktopService) ExportPreview(ctx context.Context, id int, action, override, markup string) (string, error) {
	win := caller(ctx)
	var data []byte
	var page compiledPage
	var format exportFormat
	var err error
	var unchanged func() bool
	var message string
	if id < 0 {
		original, e := s.originalForTransfer(ctx, id, override)
		if e != nil {
			return "", e
		}
		if !s.Settings().EmbedSource {
			return "", errOriginalSource
		}
		format, data, page = original.format, original.data, original.record
		message = "保留导入原件及其中的可编辑源码"
		unchanged = func() bool { return s.Settings().EmbedSource }
	} else {
		key, e := s.Settings().transferKey(action, override)
		if e != nil {
			return "", e
		}
		if (key.format.Value == "mathml") != (markup != "") {
			return "", errPreviewChanged
		}
		data, err = s.prepareTransfer(ctx, id, key, markup)
		if err != nil {
			return "", err
		}
		page, err = s.jobs.page(win, id)
		if err != nil {
			return "", err
		}
		format = key.format
		message = "导出当前预览（不含可编辑源码）"
		if format.Value == "text" {
			message = "仅导出已编译的公式正文"
		} else if key.embed {
			message = "导出当前预览（含正文与完整导言区）"
		}
		unchanged = func() bool {
			current, e := s.Settings().transferKey(action, override)
			return e == nil && key == current
		}
	}
	if !unchanged() {
		return "", errPreviewChanged
	}
	switch action {
	case "save":
		path, err := s.app.Dialog.SaveFile().AttachToWindow(win).SetMessage(message).
			SetFilename("TeXlet"+format.Extension).AddFilter(format.Name, format.filter()).CanCreateDirectories(true).SetButtonText("导出").PromptForSingleSelection()
		if err != nil || path == "" {
			return "", err
		}
		if !unchanged() {
			return "", errPreviewChanged
		}
		if err = format.writeFile(path, data); err != nil {
			return "", fmt.Errorf("保存 %s 失败 · %w", format.Name, err)
		}
		s.recordHistory(page, true)
		return "已导出 " + format.Name, nil
	case "copy":
		if err := format.copyToPasteboard(data, ""); err != nil {
			return "", err
		}
		s.recordHistory(page, true)
		return "已复制 " + format.Name, nil
	case "drag":
		return "", format.drag(win, data, func() { s.recordHistory(page, true) })
	default:
		return "", errors.New("未知导出操作")
	}
}

func (format exportFormat) writeFile(path string, data []byte) error {
	ext := filepath.Ext(path)
	if ext != "" && !format.accepts(ext) {
		return fmt.Errorf("请使用 %s 扩展名", format.Extension)
	}
	if format.Value == "rtfd" {
		if ext == "" {
			path += format.Extension
		}
		return writeRTFD(path, data)
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".texlet-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	// The dialog did not confirm replacing the suffixed name. Publish without overwriting.
	if ext == "" {
		if err = os.Link(f.Name(), path+format.Extension); err != nil {
			return fmt.Errorf("请在导出窗口输入完整的 %s 文件名 · %w", format.Extension, err)
		}
		return nil
	}
	return os.Rename(f.Name(), path)
}
