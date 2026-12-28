package main

import (
	"encoding/json"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"runtime"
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
	nextID  int // Never reused, even after the last editor closes.
	number  int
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

func (r *editorWindows) allocate() (id, number int, size windowSize) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	r.number++
	return r.nextID, r.number, r.size
}

func (r *editorWindows) add(w *application.WebviewWindow) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.open = append(r.open, w)
}

// Non-Mac hosts need a live final window to apply their quit/hide policy.
func (r *editorWindows) closeLast(w *application.WebviewWindow, keepLast bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.Index(r.open, w)
	if i < 0 {
		return false
	}
	if keepLast && len(r.open) == 1 {
		return true
	}
	r.open = slices.Delete(r.open, i, i+1)
	if len(r.open) == 0 {
		r.number = 0
	}
	return false
}

func (s *DesktopService) showEditor() {
	windows := s.editors.snapshot()
	if len(windows) == 0 {
		application.InvokeAsync(func() {
			if len(s.editors.snapshot()) == 0 {
				s.createEditor()
			}
		})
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

func (s *DesktopService) createEditor() { s.createDraft(nil) }

func (s *DesktopService) createDraft(initial *CompileRequest) {
	id, number, size := s.editors.allocate()
	opts := s.editors.options
	// Only the Windows editor draws its caption. Settings keeps the system frame.
	opts.Frameless = runtime.GOOS == "windows"
	opts.EnableFileDrop = runtime.GOOS == "windows"
	opts.Name = fmt.Sprintf("editor-%d", id)
	opts.Title = fmt.Sprintf("%s-%d", product.Name, number)
	opts.URL = fmt.Sprintf("/?editor=%d&id=%d", number, id)
	opts.Width, opts.Height = size.Width, size.Height
	theme := s.Settings().Theme
	opts.BackgroundColour = initialBackgroundColour(theme)
	opts.Windows.Theme = windowsTheme(theme)
	win := s.app.Window.NewWithOptions(opts)
	s.jobs.openDraft(win, initial)
	s.registerFormulaDrop(win)
	s.editors.add(win)
	s.restoreFrame(win, size, ((number-1)%6)*22)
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
		if !s.editors.closeLast(win, runtime.GOOS != "darwin") {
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

// Keep a centred editor when possible. Compare both sides of every pinned
// window before moving once, even if the monitor is too narrow for a full fit.
func editorLeft(frame, work image.Rectangle, pinned []image.Rectangle, gap int) int {
	best := frame.Min.X
	if frame.Empty() || !frame.In(work) {
		return best
	}
	overlap := func(x int) int {
		candidate := frame.Add(image.Pt(x-frame.Min.X, 0))
		area := 0
		for _, p := range pinned {
			r := candidate.Intersect(p)
			area += r.Dx() * r.Dy()
		}
		return area
	}
	score := overlap(best)
	for _, p := range pinned {
		if score == 0 {
			break
		}
		if !p.Overlaps(work) {
			continue
		}
		for _, x := range []int{p.Max.X + gap, p.Min.X - gap - frame.Dx()} {
			x = max(work.Min.X, min(x, work.Max.X-frame.Dx()))
			if area := overlap(x); area < score {
				best, score = x, area
			}
		}
	}
	return best
}
