package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"texlet.local/app/internal/latexit"
)

// One-shot initial data belongs only to the newly created editor. It does not
// enter the compile queue, preview cache, settings or URL.
func (s *DesktopService) TakeImportedDraft(ctx context.Context) *CompileRequest {
	s.jobs.mu.Lock()
	defer s.jobs.mu.Unlock()
	session := s.jobs.sessions[caller(ctx)]
	if session == nil {
		return nil
	}
	draft := session.imported
	session.imported = nil
	return draft
}

var errChoosePDF = errors.New("请选择一个本地 PDF 文件")
var errNoClipboard = errors.New("剪贴板中没有公式 PDF，请尝试打开文件")

func readFormulaFile(name string) ([]byte, error) {
	if !strings.EqualFold(filepath.Ext(name), ".pdf") {
		return nil, errChoosePDF
	}
	info, err := os.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errChoosePDF
	}
	if info.Size() > latexit.MaxPDF {
		return nil, latexit.ErrLimit
	}
	file, err := os.Open(name)
	if err != nil {
		return nil, errors.New("无法打开公式文件，请检查读取权限")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, latexit.MaxPDF+1))
	if len(data) > latexit.MaxPDF {
		return nil, latexit.ErrLimit
	}
	if err != nil {
		return nil, errors.New("读取公式文件失败")
	}
	return data, nil
}

// Only the system file chooser or native drag destination can supply paths.
// JS can request an explicit paste, but cannot read arbitrary files.
func (s *DesktopService) ImportPDF(ctx context.Context, clipboard bool) error {
	win := caller(ctx)
	if !s.editors.contains(win) {
		return errChoosePDF
	}
	var data []byte
	var err error
	if clipboard {
		data, err = pastePDF()
	} else {
		path, e := s.app.Dialog.OpenFile().AttachToWindow(win).SetTitle("打开公式 PDF").SetMessage("恢复到新窗口，不自动编译").
			CanChooseFiles(true).CanChooseDirectories(false).AddFilter("PDF", "*.pdf").PromptForSingleSelection()
		if e != nil || path == "" {
			return e
		}
		data, err = readFormulaFile(path)
	}
	if err != nil {
		return err
	}
	return s.openPDF(ctx, win, data)
}

var importSlots = make(chan struct{}, 2)

func (s *DesktopService) openPDF(ctx context.Context, win *application.WebviewWindow, data []byte) error {
	select {
	case importSlots <- struct{}{}:
		defer func() { <-importSlots }()
	default:
		return errors.New("正在读取公式，请稍后重试")
	}
	f, err := latexit.Read(ctx, data)
	if err != nil {
		return err
	}
	draft := &CompileRequest{Body: f.Body, Preamble: f.Preamble, Mode: f.Mode, Size: f.Size, Color: f.Color}
	application.InvokeSync(func() {
		if ctx.Err() == nil && s.editors.contains(win) {
			s.openEditor(draft)
		}
	})
	return ctx.Err()
}

func (s *DesktopService) droppedPDF(win *application.WebviewWindow, data []byte, name string, err error) {
	if err == nil && name != "" {
		data, err = readFormulaFile(name)
	}
	if err == nil {
		err = s.openPDF(context.Background(), win, data)
	}
	if err != nil && s.editors.contains(win) {
		win.DispatchWailsEvent(&application.CustomEvent{Name: "workspace:import-error", Data: err.Error()})
	}
}
