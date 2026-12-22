package main

/*
void restoreTeXletFrame(void*, int, int, int);
void applyTeXletTheme(void*, int);
*/
import "C"

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func restoreFrame(w *application.WebviewWindow, size windowSize, offset int) {
	var once sync.Once
	w.OnWindowEvent(events.Mac.WebViewDidFinishNavigation, func(*application.WindowEvent) {
		once.Do(func() {
			application.InvokeSync(func() { C.restoreTeXletFrame(w.NativeWindow(), C.int(size.Width), C.int(size.Height), C.int(offset)) })
		})
	})
}

func (*DesktopService) applyTheme(w *application.WebviewWindow, theme string) {
	appearance := map[string]int{"light": 1, "dark": 2}[theme]
	application.InvokeSync(func() {
		C.applyTeXletTheme(w.NativeWindow(), C.int(appearance))
	})
}
