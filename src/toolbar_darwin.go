package main

/*
#include <CoreGraphics/CGGeometry.h>
#include <stdint.h>
CGRect teXletWorkArea(void*);
CGRect teXletPinnedFrame(void*);
void restoreTeXletFrame(void*, int, int, int, int, uintptr_t, int);
void teXletSetCompletion(void*, int);
void teXletHistoryKey(void*, int, char);
void applyTeXletTheme(void*, int);
void syncTeXletPreferencesLevel(void*, int);
*/
import "C"

import (
	"image"
	"runtime/cgo"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func nativeRect(r C.CGRect) image.Rectangle {
	return image.Rect(int(r.origin.x), int(r.origin.y), int(r.origin.x+r.size.width), int(r.origin.y+r.size.height))
}

func (s *DesktopService) pinnedEditors() []image.Rectangle {
	var pinned []image.Rectangle
	for _, editor := range s.editors.snapshot() {
		if r := nativeRect(C.teXletPinnedFrame(editor.NativeWindow())); !r.Empty() {
			pinned = append(pinned, r)
		}
	}
	return pinned
}

func (s *DesktopService) restoreFrame(w *application.WebviewWindow, size windowSize, offset int) {
	var once sync.Once
	w.OnWindowEvent(events.Mac.WebViewDidFinishNavigation, func(*application.WindowEvent) {
		once.Do(func() {
			application.InvokeSync(func() {
				ptr := w.NativeWindow()
				if ptr == nil {
					return
				}
				work := nativeRect(C.teXletWorkArea(ptr))
				width, height := min(work.Dx(), size.Width), min(work.Dy(), size.Height)
				x := work.Min.X + min(work.Dx()-width, (work.Dx()-width+1)/2+offset)
				y := work.Min.Y + max(0, (work.Dy()-height+1)/2-offset)
				frame := image.Rect(x, y, x+width, y+height)
				x = editorLeft(frame, work, s.pinnedEditors(), 12)
				callbacks := cgo.NewHandle(titleActions{history: s.OpenHistory, editor: w})
				prefs := s.Settings()
				C.restoreTeXletFrame(ptr, C.int(x), C.int(y), C.int(width), C.int(height), C.uintptr_t(callbacks), C.int(boolInt(prefs.AutoComplete)))
				setHistoryKey(w, prefs.shortcut("history"))
			})
		})
	})
}

func setHistoryKey(w *application.WebviewWindow, key string) {
	var letter C.char
	if key != "" {
		letter = C.char(strings.ToUpper(key)[len(key)-1])
	}
	modifier := 0
	if strings.HasPrefix(key, "shift+") {
		modifier = 1
	} else if strings.HasPrefix(key, "alt+") {
		modifier = 2
	}
	C.teXletHistoryKey(w.NativeWindow(), C.int(modifier), letter)
}

type titleActions struct {
	history func()
	editor  *application.WebviewWindow
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (s *DesktopService) syncCompletionDefault(enabled bool) {
	application.InvokeSync(func() {
		for _, win := range s.editors.snapshot() {
			C.teXletSetCompletion(win.NativeWindow(), C.int(boolInt(enabled)))
		}
	})
}

//export texletCompletionChanged
func texletCompletionChanged(h C.uintptr_t, enabled C.int) {
	w := cgo.Handle(h).Value().(titleActions).editor
	w.DispatchWailsEvent(&application.CustomEvent{Name: "workspace:completion", Data: enabled != 0})
}

//export texletOpenHistory
func texletOpenHistory(h C.uintptr_t) { go cgo.Handle(h).Value().(titleActions).history() }

//export texletReleaseTitleActions
func texletReleaseTitleActions(h C.uintptr_t) { cgo.Handle(h).Delete() }

func (*DesktopService) applyTheme(w *application.WebviewWindow, theme string) {
	appearance := map[string]int{"light": 1, "dark": 2}[theme]
	application.InvokeSync(func() {
		C.applyTeXletTheme(w.NativeWindow(), C.int(appearance))
	})
}

func (s *DesktopService) trackPreferencesLevel() {
	for _, window := range []*application.WebviewWindow{s.preferences, s.historyWindow} {
		syncLevel := func(*application.WindowEvent) {
			application.InvokeSync(func() { C.syncTeXletPreferencesLevel(window.NativeWindow(), C.int(len(s.pinnedEditors()))) })
		}
		window.OnWindowEvent(events.Mac.WindowDidBecomeKey, syncLevel)
		window.OnWindowEvent(events.Mac.WindowDidResignKey, syncLevel)
	}
}
