//go:build !darwin

package main

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func pasteFormula() ([]byte, string, error) { return nil, "", errChooseFormula }
func (s *DesktopService) registerFormulaDrop(win *application.WebviewWindow) {
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		files := e.Context().DroppedFiles()
		if len(files) != 1 {
			go s.droppedFormula(win, nil, "", "", errChooseFormula)
			return
		}
		go s.droppedFormula(win, nil, files[0], "", nil)
	})
}

func (s *DesktopService) chooseFormulaFile(_ context.Context, win *application.WebviewWindow) (string, error) {
	return s.app.Dialog.OpenFile().AttachToWindow(win).SetTitle("打开公式").SetMessage("恢复到当前窗口，可撤销，不自动编译").
		CanChooseFiles(true).CanChooseDirectories(false).AddFilter("公式文件", formulaFilter()).PromptForSingleSelection()
}
