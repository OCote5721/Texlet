package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"
	"texlet.local/app/internal/formulaid"
	"texlet.local/app/internal/latexit"
)

var errChooseFormula = errors.New("请选择一个支持的本地公式文件")
var errNoClipboard = errors.New("剪贴板中没有可恢复的公式，请尝试打开文件")

func readFormulaFile(name string) ([]byte, error) {
	if !supportedExtension(filepath.Ext(name)) {
		return nil, errChooseFormula
	}
	if formats["rtfd"].accepts(filepath.Ext(name)) {
		return readRTFD(name)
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
	return readOpened(file)
}

func readOpened(file *os.File) ([]byte, error) {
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
	var ext string
	var err error
	if clipboard {
		data, ext, err = pasteFormula()
	} else {
		path, e := s.app.Dialog.OpenFile().AttachToWindow(win).SetTitle("打开公式").SetMessage("恢复到当前窗口，可撤销，不自动编译").
			CanChooseFiles(true).CanChooseDirectories(false).AddFilter("公式文件", formulaFilter()).PromptForSingleSelection()
		if e != nil || path == "" {
			return e
		}
		ext = filepath.Ext(path)
		data, err = readFormulaFile(path)
	}
	if err != nil {
		return err
	}
	return s.openFormula(ctx, win, data, ext)
}

var importSlots = make(chan struct{}, 2)

func (s *DesktopService) openFormula(ctx context.Context, win *application.WebviewWindow, data []byte, ext string) error {
	select {
	case importSlots <- struct{}{}:
		defer func() { <-importSlots }()
	default:
		return errors.New("正在读取公式，请稍后重试")
	}
	var page latexit.PageInfo
	plain := formats["text"].accepts(ext)
	f, err := s.decodeFormula(ctx, data, plain, &page)
	if err != nil {
		return err
	}
	if !formulaid.Valid(f.FormulaID) {
		f.FormulaID = formulaid.New()
	}
	if plain {
		data = nil
	}
	draft, err := s.makeImport(ctx, win, f, data, page, formats["rtfd"].accepts(ext))
	if err != nil {
		return err
	}
	if ctx.Err() == nil && s.editors.contains(win) {
		win.DispatchWailsEvent(&application.CustomEvent{Name: "workspace:import", Data: draft})
	}
	return ctx.Err()
}

func (s *DesktopService) droppedFormula(win *application.WebviewWindow, data []byte, name, ext string, err error) {
	if err == nil && name != "" {
		ext = filepath.Ext(name)
		data, err = readFormulaFile(name)
	}
	if err == nil {
		err = s.openFormula(context.Background(), win, data, ext)
	}
	if err != nil && s.editors.contains(win) {
		win.DispatchWailsEvent(&application.CustomEvent{Name: "workspace:import-error", Data: err.Error()})
	}
}

func formulaFilter() string {
	var list []string
	for _, f := range formatList {
		if f.Value != "pdf-outlined" {
			list = append(list, f.filter())
		}
	}
	return strings.Join(list, ";")
}

func (s *DesktopService) decodeFormula(ctx context.Context, data []byte, plain bool, page *latexit.PageInfo) (latexit.Formula, error) {
	if !plain {
		return latexit.ReadWithPage(ctx, data, page)
	}
	if len(data) > 1<<20 {
		return latexit.Formula{}, latexit.ErrLimit
	}
	body := strings.TrimPrefix(string(data), "\ufeff")
	if !utf8.ValidString(body) || strings.ContainsRune(body, 0) || strings.TrimSpace(body) == "" {
		return latexit.Formula{}, errors.New("请使用非空的 UTF-8 公式正文")
	}
	v := s.Settings()
	return latexit.Formula{Body: body, Preamble: v.Preambles[v.DefaultPreambleIndex].Source, Mode: v.DefaultMode, Size: v.DefaultSize, Color: v.DefaultColor}, ctx.Err()
}
