package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"texlet.local/app/internal/formulaid"
	"texlet.local/app/internal/latexit"
)

var errChooseFormula = errors.New("请选择一个本地 PDF、PNG、JPEG 或 TIFF 文件")
var errNoClipboard = errors.New("剪贴板中没有公式 PDF、PNG、JPEG 或 TIFF，请尝试打开文件")

func readFormulaFile(name string) ([]byte, error) {
	if !supportedExtension(filepath.Ext(name)) {
		return nil, errChooseFormula
	}
	info, err := os.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errChooseFormula
	}
	if info.Size() > latexit.MaxFile {
		return nil, latexit.ErrLimit
	}
	file, err := os.Open(name)
	if err != nil {
		return nil, errors.New("无法打开公式文件，请检查读取权限")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, latexit.MaxFile+1))
	if len(data) > latexit.MaxFile {
		return nil, latexit.ErrLimit
	}
	if err != nil {
		return nil, errors.New("读取公式文件失败")
	}
	return data, nil
}

// Only the system file chooser or native drag destination can supply paths.
// JS can request an explicit paste, but cannot read arbitrary files.
func (s *DesktopService) ImportFormula(ctx context.Context, clipboard bool) error {
	win := caller(ctx)
	if !s.editors.contains(win) {
		return errChooseFormula
	}
	var data []byte
	var err error
	if clipboard {
		data, err = pasteFormula()
	} else {
		path, e := s.app.Dialog.OpenFile().AttachToWindow(win).SetTitle("打开公式").SetMessage("恢复到当前窗口，可撤销，不自动编译").
			CanChooseFiles(true).CanChooseDirectories(false).AddFilter("公式图片", "*.pdf;*.png;*.jpg;*.jpeg;*.tif;*.tiff").PromptForSingleSelection()
		if e != nil || path == "" {
			return e
		}
		data, err = readFormulaFile(path)
	}
	if err != nil {
		return err
	}
	return s.openFormula(ctx, win, data)
}

var importSlots = make(chan struct{}, 2)

func (s *DesktopService) openFormula(ctx context.Context, win *application.WebviewWindow, data []byte) error {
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
	if !formulaid.Valid(f.FormulaID) {
		f.FormulaID = formulaid.New()
	}
	draft := &CompileRequest{FormulaID: f.FormulaID, Body: f.Body, Preamble: f.Preamble, Mode: f.Mode, Size: f.Size, Color: f.Color}
	if ctx.Err() == nil && s.editors.contains(win) {
		win.DispatchWailsEvent(&application.CustomEvent{Name: "workspace:import", Data: draft})
	}
	return ctx.Err()
}

func (s *DesktopService) droppedFormula(win *application.WebviewWindow, data []byte, name string, err error) {
	if err == nil && name != "" {
		data, err = readFormulaFile(name)
	}
	if err == nil {
		err = s.openFormula(context.Background(), win, data)
	}
	if err != nil && s.editors.contains(win) {
		win.DispatchWailsEvent(&application.CustomEvent{Name: "workspace:import-error", Data: err.Error()})
	}
}
