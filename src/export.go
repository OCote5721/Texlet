package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"texlet.local/app/internal/latexit"
	"texlet.local/app/internal/tex"
)

type exportKey struct {
	opts  tex.PDFOptions
	gs    string
	embed bool
}

type preparedPDF struct {
	key  exportKey
	data []byte
}

func (v Settings) exportKey() (exportKey, error) {
	if v.ExportFormat != "pdf" && v.ExportFormat != "pdf-outlined" {
		return exportKey{}, errors.New("请在「设置 → 导出」选择普通或轮廓字体 PDF")
	}
	return exportKey{
		opts: tex.PDFOptions{
			Outlined: v.ExportFormat == "pdf-outlined", Scale: v.ExportScale,
			WhiteBackground: v.IncludeBackground, Margins: v.Margins,
		},
		gs: v.GhostscriptPath, embed: v.EmbedSource,
	}, nil
}

func (k exportKey) prepare(ctx context.Context, a compiledPage) (preparedPDF, error) {
	c := tex.Compiler{GhostscriptPath: k.gs}
	data, err := c.ExportPDF(ctx, a.Artifact, k.opts)
	if err != nil {
		return preparedPDF{}, err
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
		data, err = latexit.Embed(ctx, data, f, k.opts.Outlined, product.Version)
		if err != nil {
			return preparedPDF{}, fmt.Errorf("无法嵌入源码，可在设置中关闭嵌入后重试 · %w", err)
		}
	}
	return preparedPDF{key: k, data: data}, nil
}

var errNoPreview = errors.New("请先编译公式，再导出预览")
var errPreviewChanged = errors.New("预览已更新，请重试")

// A result ID identifies a successful compile even if the user submitted the
// same revision twice. Never rebuild from the currently edited draft.
func (s *DesktopService) previewPDF(ctx context.Context, id int) ([]byte, error) {
	key, err := s.Settings().exportKey()
	if err != nil {
		return nil, err
	}
	return s.previewForKey(ctx, id, key)
}

func (s *DesktopService) previewForKey(ctx context.Context, id int, key exportKey) ([]byte, error) {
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
		return nil, errors.New("正在准备 PDF，请稍后重试")
	}
	ctx, cancel := context.WithCancel(ctx)
	session.cancelOutput = cancel
	j.running.Add(1)
	j.mu.Unlock()
	defer j.running.Done()
	defer cancel()
	out, err := key.prepare(ctx, page)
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
	if session.resultID == id {
		session.output = out
	}
	return out.data, nil
}

// Only the native dialog chooses a destination. Never accept a path from JS.
func (s *DesktopService) ExportPreview(ctx context.Context, id int, action string) (string, error) {
	key, err := s.Settings().exportKey()
	if err != nil {
		return "", err
	}
	data, err := s.previewForKey(ctx, id, key)
	if err != nil {
		return "", err
	}
	if current, e := s.Settings().exportKey(); e != nil || key != current {
		return "", errPreviewChanged
	}
	win := caller(ctx)
	// Hold the immutable snapshot across dialogs and asynchronous drags.
	page, err := s.jobs.page(win, id)
	if err != nil {
		return "", err
	}
	switch action {
	case "save":
		message := "导出当前预览（不含可编辑源码）"
		if key.embed {
			message = "导出当前预览（含正文与完整导言区）"
		}
		path, err := s.app.Dialog.SaveFile().AttachToWindow(win).SetMessage(message).
			SetFilename("TeXlet.pdf").AddFilter("PDF", "*.pdf").CanCreateDirectories(true).SetButtonText("导出").PromptForSingleSelection()
		if err != nil || path == "" {
			return "", err
		}
		if current, e := s.Settings().exportKey(); e != nil || key != current {
			return "", errPreviewChanged
		}
		if err = writePDF(path, data); err != nil {
			return "", fmt.Errorf("保存 PDF 失败 · %w", err)
		}
		s.recordHistory(page, true)
		return "已导出 PDF", nil
	case "copy":
		if err := copyPDF(data); err != nil {
			return "", err
		}
		s.recordHistory(page, true)
		return "已复制 PDF", nil
	case "drag":
		return "", dragPDF(win, data, func() { s.recordHistory(page, true) })
	default:
		return "", errors.New("未知导出操作")
	}
}

func writePDF(path string, data []byte) error {
	ext := filepath.Ext(path)
	if ext != "" && !strings.EqualFold(ext, ".pdf") {
		return errors.New("请使用 .pdf 扩展名")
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
		if err = os.Link(f.Name(), path+".pdf"); err != nil {
			return fmt.Errorf("请在导出窗口输入完整的 .pdf 文件名 · %w", err)
		}
		return nil
	}
	return os.Rename(f.Name(), path)
}
