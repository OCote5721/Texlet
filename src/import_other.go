//go:build !darwin

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func pastePDF() ([]byte, error) { return nil, errChoosePDF }
func (s *DesktopService) registerPDFDrop(win *application.WebviewWindow) {
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		files := e.Context().DroppedFiles()
		if len(files) != 1 {
			go s.droppedPDF(win, nil, "", errChoosePDF)
			return
		}
		go s.droppedPDF(win, nil, files[0], nil)
	})
}
