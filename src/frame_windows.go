package main

import (
	"image"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

func isPinned(hwnd uintptr) bool {
	return hwnd != 0 && w32.GetWindowLong(hwnd, w32.GWL_EXSTYLE)&w32.WS_EX_TOPMOST != 0
}

// Inspect the actual native level rather than tracking a second copy in settings.
func (s *DesktopService) pinnedEditors() []image.Rectangle {
	var pinned []image.Rectangle
	for _, editor := range s.editors.snapshot() {
		hwnd := uintptr(editor.NativeWindow())
		if isPinned(hwnd) && w32.IsWindowVisible(hwnd) && !w32.IsWindowMinimised(hwnd) {
			pinned = append(pinned, nativeRect(w32.GetWindowRect(hwnd)))
		}
	}
	return pinned
}

func (s *DesktopService) trackPreferencesLevel() {
	syncLevel := func(*application.WindowEvent) {
		application.InvokeSync(func() {
			hwnd := uintptr(s.preferences.NativeWindow())
			if hwnd == 0 {
				return
			}
			raise := w32.GetForegroundWindow() == hwnd && len(s.pinnedEditors()) > 0
			if raise == isPinned(hwnd) {
				return
			}
			level := w32.HWND_NOTOPMOST
			if raise {
				level = w32.HWND_TOPMOST
			}
			// Demoting settings must not steal focus from the newly active window.
			w32.SetWindowPos(hwnd, level, 0, 0, 0, 0, w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOACTIVATE)
		})
	}
	s.preferences.OnWindowEvent(events.Windows.WindowActive, syncLevel)
	s.preferences.OnWindowEvent(events.Windows.WindowClickActive, syncLevel)
	s.preferences.OnWindowEvent(events.Windows.WindowInactive, syncLevel)
}

// Windows normally centres every new editor, directly behind a pinned one.
// Use physical pixels consistently, even when the desktop spans mixed DPI monitors.
func (s *DesktopService) restoreFrame(w *application.WebviewWindow, _ windowSize, _ int) {
	var once sync.Once
	w.OnWindowEvent(events.Windows.WebViewNavigationCompleted, func(*application.WindowEvent) {
		once.Do(func() {
			application.InvokeSync(func() {
				hwnd := uintptr(w.NativeWindow())
				if hwnd != 0 {
					s.placeEditor(hwnd)
				}
			})
		})
	})
}

func nativeRect(r *w32.RECT) image.Rectangle {
	return image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
}

func (s *DesktopService) placeEditor(hwnd uintptr) {
	pinned := s.pinnedEditors()
	if len(pinned) == 0 {
		return
	}
	frame := nativeRect(w32.GetWindowRect(hwnd))
	work := nativeRect(&w32.GetMonitorInfoForWindow(hwnd).RcWork)
	gap := int(w32.GetDpiForWindow(hwnd)) / 8
	x := editorLeft(frame, work, pinned, gap)
	if x != frame.Min.X {
		w32.SetWindowPos(hwnd, 0, x, frame.Min.Y, 0, 0, w32.SWP_NOSIZE|w32.SWP_NOZORDER|w32.SWP_NOACTIVATE)
	}
}
