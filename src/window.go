package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	minWidth  = 360
	minHeight = 400
)

type windowSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

func (v windowSize) valid() bool {
	return v.Width >= minWidth && v.Height >= minHeight && v.Width <= 8192 && v.Height <= 8192
}

func readWindowSize(dir string) windowSize {
	var size windowSize
	data, err := os.ReadFile(filepath.Join(dir, "window.json"))
	if err != nil || json.Unmarshal(data, &size) != nil || !size.valid() {
		return windowSize{384, 628}
	}
	return size
}

// Window references are copied under lock. Wails calls may enter the UI loop
// and must run without holding the registry lock.
type editorWindows struct {
	mu      sync.Mutex
	options application.WebviewWindowOptions
	size    windowSize
	next    int
	open    []*application.WebviewWindow
}

func (r *editorWindows) snapshot() []*application.WebviewWindow {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.open)
}

func (r *editorWindows) contains(window application.Window) bool {
	w, ok := window.(*application.WebviewWindow)
	return ok && slices.Contains(r.snapshot(), w)
}

func (r *editorWindows) allocate() (int, windowSize) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	return r.next, r.size
}

func (r *editorWindows) add(w *application.WebviewWindow) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.open = append(r.open, w)
}

// Keep the last window alive until the quit/hide policy is applied.
func (r *editorWindows) closeLast(w *application.WebviewWindow) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.Index(r.open, w)
	if i < 0 {
		return false
	}
	if len(r.open) == 1 {
		return true
	}
	r.open = slices.Delete(r.open, i, i+1)
	return false
}

func (s *DesktopService) showEditor() {
	windows := s.editors.snapshot()
	if len(windows) == 0 {
		return
	}
	win := windows[len(windows)-1]
	win.UnMinimise()
	win.Show()
	win.Focus()
}

func (s *DesktopService) NewEditor() {
	application.InvokeAsync(s.createEditor)
}

func (s *DesktopService) createEditor() {
	number, size := s.editors.allocate()
	opts := s.editors.options
	opts.Name = fmt.Sprintf("editor-%d", number)
	opts.Title = fmt.Sprintf("%s-%d", product.Name, number)
	opts.URL = fmt.Sprintf("/?editor=%d", number)
	opts.Width, opts.Height = size.Width, size.Height
	theme := s.Settings().Theme
	opts.BackgroundColour = initialBackgroundColour(theme)
	opts.Windows.Theme = windowsTheme(theme)
	win := s.app.Window.NewWithOptions(opts)
	s.jobs.open(win)
	s.editors.add(win)
	restoreFrame(win, size, ((number-1)%6)*22)
	win.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
		if win.IsMinimised() || win.IsMaximised() || win.IsFullscreen() {
			return
		}
		w, h := win.Size()
		if size := (windowSize{w, h}); size.valid() {
			s.editors.mu.Lock()
			s.editors.size = size
			s.editors.mu.Unlock()
		}
	})
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !s.editors.closeLast(win) {
			s.jobs.close(win)
			return
		}
		e.Cancel()
		application.InvokeAsync(func() {
			if product.Tray && s.Settings().HideOnClose {
				win.Hide()
			} else {
				s.app.Quit()
			}
		})
	})
}

func (s *DesktopService) rememberSize(initial windowSize) {
	s.app.OnShutdown(func() {
		s.editors.mu.Lock()
		last := s.editors.size
		s.editors.mu.Unlock()
		if last != initial {
			if err := writeJSON(s.profile, "window.json", last); err != nil {
				log.Printf("保存窗口尺寸失败: %v", err)
			}
		}
	})
}
