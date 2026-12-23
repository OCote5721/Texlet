package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"texlet.local/app/internal/tex"
)

type exportKey struct {
	opts tex.PDFOptions
	gs   string
}

type preparedPDF struct {
	key  exportKey
	data []byte
}

func (v Settings) exportKey() (exportKey, error) {
	if v.ExportFormat != "pdf" && v.ExportFormat != "pdf-outlined" {
		return exportKey{}, errors.New("请在「设置 → 导出」选择普通或轮廓字体 PDF")
	}
	return exportKey{tex.PDFOptions{Outlined: v.ExportFormat == "pdf-outlined", Scale: v.ExportScale, WhiteBackground: v.IncludeBackground}, v.GhostscriptPath}, nil
}

func (k exportKey) prepare(ctx context.Context, a tex.Artifact) (preparedPDF, error) {
	c := tex.Compiler{GhostscriptPath: k.gs}
	data, err := c.ExportPDF(ctx, a, k.opts)
	return preparedPDF{key: k, data: data}, err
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
	data, err := s.previewPDF(ctx, id)
	if err != nil {
		return "", err
	}
	win := caller(ctx)
	switch action {
	case "save":
		path, err := s.app.Dialog.SaveFile().AttachToWindow(win).SetMessage("导出当前预览（不含可编辑源码）").
			SetFilename("TeXlet.pdf").AddFilter("PDF", "*.pdf").CanCreateDirectories(true).SetButtonText("导出").PromptForSingleSelection()
		if err != nil || path == "" {
			return "", err
		}
		if err = writePDF(path, data); err != nil {
			return "", fmt.Errorf("保存 PDF 失败 · %w", err)
		}
		return "已导出 PDF", nil
	case "copy":
		if err := copyPDF(data); err != nil {
			return "", err
		}
		return "已复制 PDF", nil
	case "drag":
		return "", dragPDF(win, data)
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
