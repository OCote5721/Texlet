//go:build !darwin

package main

import (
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
